#!/system/bin/sh
# Action button handler: starts Magpie if stopped and opens the original Web UI.

MODDIR=${0%/*}
export MODDIR
CTL="$MODDIR/bin/magpie-ctl"
[ -x "$CTL" ] || exit 1

"$CTL" start || exit 1
"$CTL" status || true
"$CTL" open
