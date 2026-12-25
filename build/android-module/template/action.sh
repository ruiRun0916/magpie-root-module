#!/system/bin/sh
# Action button handler for Magisk / KernelSU / APatch managers.

MODDIR=${0%/*}
export MODDIR
[ -r "$MODDIR/common/env.sh" ] || exit 1
. "$MODDIR/common/env.sh"

CTL="$MODDIR/bin/magpie-ctl"

if ! "$MAGPIE_BIN" android-gateway ctl health --ui-addr "$UI_ADDR" >/dev/null 2>&1; then
  echo "Starting Magpie AI Gateway..."
  "$CTL" start || exit 1
fi

STATUS_OUT=$("$CTL" api GET /api/android/status 2>/dev/null || true)
LOCAL_URL="http://127.0.0.1:$GATEWAY_PORT"
HOTSPOT_STATE="unknown"
if [ -n "$STATUS_OUT" ]; then
  _u=$(printf '%s' "$STATUS_OUT" | sed -n 's/.*"localURL":"\([^"]*\)".*/\1/p')
  [ -n "$_u" ] && LOCAL_URL="$_u"
  case "$STATUS_OUT" in
    *'"lan":true'*) HOTSPOT_STATE="on" ;;
    *'"lan":false'*) HOTSPOT_STATE="off" ;;
  esac
  unset _u
fi

echo "Magpie AI Gateway is running."
echo "Local API:       $LOCAL_URL"
echo "WebUI:           http://$UI_ADDR"
echo "Hotspot sharing: $HOTSPOT_STATE"
echo "Opening WebUI in browser..."
"$CTL" open
