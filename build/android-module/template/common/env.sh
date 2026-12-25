#!/system/bin/sh
# Shared environment defaults for Magpie AI Gateway root module.

: "${MODDIR:=/data/adb/modules/magpie_gateway}"
: "${DATA_DIR:=/data/adb/magpie}"

GATEWAY_PORT=3425
UI_PORT=3430
GOMEMLIMIT=128MiB
GOGC=50
GOMAXPROCS=2
AUTO_START=1
DISABLE_FIREWALL=0

if [ -r "$DATA_DIR/module.conf" ]; then
  while IFS='=' read -r _k _v || [ -n "$_k" ]; do
    case "$_k" in
      ''|'#'*) continue ;;
    esac
    _v=$(printf '%s' "$_v" | tr -d '\r')
    case "$_v" in
      \"*\") _v=${_v#\"}; _v=${_v%\"} ;;
      \'*\') _v=${_v#\'}; _v=${_v%\'} ;;
    esac
    case "$_k" in
      GATEWAY_PORT) GATEWAY_PORT="$_v" ;;
      UI_PORT) UI_PORT="$_v" ;;
      GOMEMLIMIT) GOMEMLIMIT="$_v" ;;
      GOGC) GOGC="$_v" ;;
      GOMAXPROCS) GOMAXPROCS="$_v" ;;
      AUTO_START) AUTO_START="$_v" ;;
      DISABLE_FIREWALL) DISABLE_FIREWALL="$_v" ;;
    esac
  done < "$DATA_DIR/module.conf"
  unset _k _v
fi

HOME="$DATA_DIR/home"
XDG_CONFIG_HOME="$DATA_DIR/config"
XDG_CACHE_HOME="$DATA_DIR/cache"
XDG_DATA_HOME="$DATA_DIR/data"
XDG_STATE_HOME="$DATA_DIR/state"
TMPDIR="$DATA_DIR/tmp"
MAGPIE_ANDROID_LOG="$DATA_DIR/logs/gateway.log"
TOKEN_FILE="$DATA_DIR/web.token"
PID_FILE="$DATA_DIR/run/gateway.pid"
SUP_PID_FILE="$DATA_DIR/run/supervisor.pid"
STOP_FILE="$DATA_DIR/run/stopped"
MAGPIE_BIN="$MODDIR/bin/magpie"
UI_ADDR="127.0.0.1:$UI_PORT"

if [ -z "${SSL_CERT_DIR:-}" ]; then
  _cert_dirs=""
  for _d in /apex/com.android.conscrypt/cacerts /system/etc/security/cacerts /data/misc/keychain/certs-added; do
    if [ -d "$_d" ]; then
      if [ -n "$_cert_dirs" ]; then
        _cert_dirs="$_cert_dirs:$_d"
      else
        _cert_dirs="$_d"
      fi
    fi
  done
  if [ -n "$_cert_dirs" ]; then
    SSL_CERT_DIR="$_cert_dirs"
    export SSL_CERT_DIR
  fi
  unset _d _cert_dirs
fi

if [ -z "${MAGPIE_WEB_KEY:-}" ] && [ -r "$TOKEN_FILE" ]; then
  IFS= read -r _tok < "$TOKEN_FILE" || true
  _tok=$(printf '%s' "$_tok" | tr -d '\r\n\t ')
  if [ -n "$_tok" ]; then
    MAGPIE_WEB_KEY="$_tok"
    export MAGPIE_WEB_KEY
  fi
  unset _tok
fi

export MODDIR DATA_DIR HOME XDG_CONFIG_HOME XDG_CACHE_HOME XDG_DATA_HOME XDG_STATE_HOME
export TMPDIR MAGPIE_ANDROID_LOG TOKEN_FILE PID_FILE SUP_PID_FILE STOP_FILE
export MAGPIE_BIN UI_ADDR GATEWAY_PORT UI_PORT GOMEMLIMIT GOGC GOMAXPROCS AUTO_START DISABLE_FIREWALL
