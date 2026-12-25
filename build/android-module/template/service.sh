#!/system/bin/sh
# Thin launcher delegating boot supervision to the Rust magpie-ctl binary.

export PATH="/system/bin:/system/xbin:/vendor/bin:/data/adb/magisk:/data/adb/ksu/bin:/data/adb/ap/bin:${PATH:-}"
MODDIR=${0%/*}
export MODDIR
[ -x "$MODDIR/bin/magpie-ctl" ] || exit 1
exec "$MODDIR/bin/magpie-ctl" supervise
