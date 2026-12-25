#!/system/bin/sh
# Action button handler (play button): starts Magpie if stopped and opens the original Web UI.

export PATH="/system/bin:/system/xbin:/vendor/bin:/data/adb/magisk:/data/adb/ksu/bin:/data/adb/ap/bin:${PATH:-}"
MODDIR=${0%/*}
export MODDIR
CTL="$MODDIR/bin/magpie-ctl"
[ -x "$CTL" ] || exit 1

"$CTL" start || exit 1
"$CTL" status || true
"$CTL" open
