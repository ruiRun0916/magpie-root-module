#!/system/bin/sh
# Uninstall cleanup for Magpie AI Gateway root module.

MODDIR=${0%/*}
export MODDIR

if [ -r "$MODDIR/common/env.sh" ]; then
  . "$MODDIR/common/env.sh"
else
  DATA_DIR="/data/adb/magpie"
fi

if [ -x "$MODDIR/bin/magpie-ctl" ]; then
  "$MODDIR/bin/magpie-ctl" stop >/dev/null 2>&1 || true
fi

# Fallback firewall cleanup even if binary is missing.
for _bin in iptables ip6tables; do
  command -v "$_bin" >/dev/null 2>&1 || continue
  "$_bin" -w 5 -S INPUT 2>/dev/null | while IFS= read -r _line; do
    case "$_line" in
      "-A INPUT "*-j\ MAGPIE_IN*)
        _del=$(printf '%s' "$_line" | sed 's/^-A /-D /')
        # shellcheck disable=SC2086
        "$_bin" -w 5 $_del >/dev/null 2>&1 || true
        ;;
    esac
  done
  "$_bin" -w 5 -F MAGPIE_IN >/dev/null 2>&1 || true
  "$_bin" -w 5 -X MAGPIE_IN >/dev/null 2>&1 || true
done
unset _bin _line _del

rm -rf "$DATA_DIR/run"

if [ -f "$DATA_DIR/.purge_on_uninstall" ]; then
  rm -rf "$DATA_DIR"
fi
exit 0
