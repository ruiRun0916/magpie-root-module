#!/system/bin/sh
# Boot service and supervisor loop for Magpie AI Gateway.

MODDIR=${0%/*}
export MODDIR

SKIP_BOOT_WAIT=0
if [ "${1:-}" = "--now" ]; then
  SKIP_BOOT_WAIT=1
fi

if [ "$SKIP_BOOT_WAIT" -eq 0 ] && command -v getprop >/dev/null 2>&1; then
  _tries=0
  while [ "$(getprop sys.boot_completed 2>/dev/null)" != "1" ]; do
    sleep 2
    _tries=$((_tries + 1))
    [ "$_tries" -ge 150 ] && break
  done
  unset _tries
fi

[ -r "$MODDIR/common/env.sh" ] || exit 1
. "$MODDIR/common/env.sh"

[ -f "$MODDIR/disable" ] && exit 0
if [ "$SKIP_BOOT_WAIT" -eq 0 ]; then
  [ "$AUTO_START" = "1" ] || exit 0
  [ -f "$STOP_FILE" ] && exit 0
fi

mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$XDG_CACHE_HOME" "$XDG_DATA_HOME" "$XDG_STATE_HOME" "$TMPDIR" "$DATA_DIR/logs" "$DATA_DIR/run"
chmod 0700 "$DATA_DIR" "$HOME" "$XDG_CONFIG_HOME" "$XDG_CACHE_HOME" "$XDG_DATA_HOME" "$XDG_STATE_HOME" "$TMPDIR" "$DATA_DIR/logs" "$DATA_DIR/run" 2>/dev/null || true

# Prevent duplicate supervisors.
if [ -r "$SUP_PID_FILE" ]; then
  IFS= read -r _old_sup < "$SUP_PID_FILE" || true
  if [ -n "$_old_sup" ] && kill -0 "$_old_sup" 2>/dev/null; then
    if [ -r "/proc/$_old_sup/cmdline" ] && tr '\000' ' ' < "/proc/$_old_sup/cmdline" | grep -q "service.sh"; then
      exit 0
    fi
  fi
  unset _old_sup
fi

printf '%s\n' "$$" > "$SUP_PID_FILE"

CHILD_PID=""
SHUTTING_DOWN=0

cleanup() {
  SHUTTING_DOWN=1
  if [ -n "$CHILD_PID" ] && kill -0 "$CHILD_PID" 2>/dev/null; then
    kill -TERM "$CHILD_PID" 2>/dev/null || true
    _w=0
    while kill -0 "$CHILD_PID" 2>/dev/null && [ "$_w" -lt 10 ]; do
      sleep 1
      _w=$((_w + 1))
    done
    kill -KILL "$CHILD_PID" 2>/dev/null || true
  fi
  rm -f "$PID_FILE" "$SUP_PID_FILE"
  exit 0
}

trap cleanup TERM INT HUP

rotate_log() {
  [ -f "$MAGPIE_ANDROID_LOG" ] || return 0
  _sz=$(wc -c < "$MAGPIE_ANDROID_LOG" 2>/dev/null | tr -d ' ')
  case "$_sz" in
    ''|*[!0-9]*) return 0 ;;
  esac
  if [ "$_sz" -gt 2097152 ]; then
    mv -f "$MAGPIE_ANDROID_LOG" "$MAGPIE_ANDROID_LOG.old" 2>/dev/null || true
  fi
}

BACKOFF=2
while [ "$SHUTTING_DOWN" -eq 0 ]; do
  if [ -f "$MODDIR/disable" ] || [ -f "$STOP_FILE" ]; then
    break
  fi
  if [ ! -s "$TOKEN_FILE" ]; then
    "$MAGPIE_BIN" android-gateway ctl gen-token --file "$TOKEN_FILE" >/dev/null 2>&1 || true
    if [ -r "$TOKEN_FILE" ]; then
      IFS= read -r _tok < "$TOKEN_FILE" || true
      MAGPIE_WEB_KEY=$(printf '%s' "$_tok" | tr -d '\r\n\t ')
      export MAGPIE_WEB_KEY
      unset _tok
    fi
  fi

  rotate_log
  _start_ts=$(date +%s 2>/dev/null || printf '0')

  if [ "$DISABLE_FIREWALL" = "1" ]; then
    "$MAGPIE_BIN" android-gateway --ui-addr "$UI_ADDR" --no-firewall >> "$MAGPIE_ANDROID_LOG" 2>&1 &
  else
    "$MAGPIE_BIN" android-gateway --ui-addr "$UI_ADDR" >> "$MAGPIE_ANDROID_LOG" 2>&1 &
  fi
  CHILD_PID=$!
  printf '%s\n' "$CHILD_PID" > "$PID_FILE"

  # Lower OOM kill priority best-effort.
  if [ -w "/proc/$CHILD_PID/oom_score_adj" ]; then
    echo -500 > "/proc/$CHILD_PID/oom_score_adj" 2>/dev/null || true
  fi

  wait "$CHILD_PID" || true
  CHILD_PID=""
  rm -f "$PID_FILE"

  [ "$SHUTTING_DOWN" -eq 1 ] && break
  if [ -f "$MODDIR/disable" ] || [ -f "$STOP_FILE" ]; then
    break
  fi

  _end_ts=$(date +%s 2>/dev/null || printf '0')
  if [ "$_start_ts" -gt 0 ] && [ "$_end_ts" -ge "$_start_ts" ] && [ $((_end_ts - _start_ts)) -ge 60 ]; then
    BACKOFF=2
  fi
  printf '%s magpie-service: daemon exited; restarting in %ss\n' "$(date '+%Y-%m-%d %H:%M:%S' 2>/dev/null || printf 'now')" "$BACKOFF" >> "$MAGPIE_ANDROID_LOG" 2>&1
  sleep "$BACKOFF"
  case "$BACKOFF" in
    2) BACKOFF=5 ;;
    5) BACKOFF=10 ;;
    *) BACKOFF=30 ;;
  esac
done

rm -f "$PID_FILE" "$SUP_PID_FILE"
exit 0
