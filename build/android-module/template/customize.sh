#!/system/bin/sh
# Magisk / KernelSU / APatch installer hook for Magpie AI Gateway.

SKIPUNZIP=0
DATA_DIR="/data/adb/magpie"

ui_print "- Magpie AI Gateway installer (original Web UI + Rust rootctl)"
ui_print "- Device arch: $ARCH (API $API)"

pick_arch_bin() {
  _name="$1"
  if [ -f "$MODPATH/bin/${_name}-arm64" ] || [ -f "$MODPATH/bin/${_name}-amd64" ]; then
    case "$ARCH" in
      arm64)
        [ -f "$MODPATH/bin/${_name}-arm64" ] || abort "! Missing ${_name}-arm64"
        mv "$MODPATH/bin/${_name}-arm64" "$MODPATH/bin/${_name}"
        rm -f "$MODPATH/bin/${_name}-amd64"
        ;;
      x64|x86_64)
        [ -f "$MODPATH/bin/${_name}-amd64" ] || abort "! Missing ${_name}-amd64"
        mv "$MODPATH/bin/${_name}-amd64" "$MODPATH/bin/${_name}"
        rm -f "$MODPATH/bin/${_name}-arm64"
        ;;
      *)
        abort "! Unsupported architecture: $ARCH (supported: arm64, x86_64)"
        ;;
    esac
  fi
  unset _name
}

if [ -f "$MODPATH/bin/.arch" ]; then
  PKG_ARCH=$(cat "$MODPATH/bin/.arch" 2>/dev/null | tr -d '\r\n ')
  case "$ARCH:$PKG_ARCH" in
    arm64:arm64|x64:amd64|x86_64:amd64) ;;
    *)
      abort "! Package arch ($PKG_ARCH) does not match device arch ($ARCH)"
      ;;
  esac
fi

pick_arch_bin magpie
pick_arch_bin magpie-ctl

[ -f "$MODPATH/bin/magpie" ] || abort "! Missing bin/magpie binary"
[ -f "$MODPATH/bin/magpie-ctl" ] || abort "! Missing bin/magpie-ctl Rust binary"

mkdir -p "$DATA_DIR" \
  "$DATA_DIR/home" \
  "$DATA_DIR/config" \
  "$DATA_DIR/cache" \
  "$DATA_DIR/data" \
  "$DATA_DIR/state" \
  "$DATA_DIR/tmp" \
  "$DATA_DIR/logs" \
  "$DATA_DIR/run"

chmod 0700 "$DATA_DIR" \
  "$DATA_DIR/home" \
  "$DATA_DIR/config" \
  "$DATA_DIR/cache" \
  "$DATA_DIR/data" \
  "$DATA_DIR/state" \
  "$DATA_DIR/tmp" \
  "$DATA_DIR/logs" \
  "$DATA_DIR/run"

if [ ! -f "$DATA_DIR/module.conf" ]; then
  cat > "$DATA_DIR/module.conf" <<'EOF'
GATEWAY_PORT=3425
UI_PORT=3430
GOMEMLIMIT=128MiB
GOGC=50
GOMAXPROCS=2
AUTO_START=1
DISABLE_FIREWALL=0
EOF
  chmod 0600 "$DATA_DIR/module.conf"
else
  ui_print "- Preserving existing $DATA_DIR/module.conf"
fi

set_perm_recursive "$MODPATH" 0 0 0755 0644
set_perm "$MODPATH/bin/magpie" 0 0 0755
set_perm "$MODPATH/bin/magpie-ctl" 0 0 0755
set_perm "$MODPATH/common/env.sh" 0 0 0755
set_perm "$MODPATH/service.sh" 0 0 0755
set_perm "$MODPATH/action.sh" 0 0 0755
set_perm "$MODPATH/uninstall.sh" 0 0 0755
set_perm "$MODPATH/system/bin/magpie" 0 0 0755
set_perm "$MODPATH/system/bin/magpie-ctl" 0 0 0755

if [ ! -s "$DATA_DIR/web.token" ]; then
  if "$MODPATH/bin/magpie-ctl" gen-token --file "$DATA_DIR/web.token" 2>/dev/null; then
    ui_print "- Generated UI access token at $DATA_DIR/web.token"
  else
    _tok=$(od -An -tx1 -N16 /dev/urandom 2>/dev/null | tr -dc '0-9a-f')
    if [ "${#_tok}" -eq 32 ]; then
      umask 077
      printf '%s\n' "$_tok" > "$DATA_DIR/web.token"
      umask 022
      chmod 0600 "$DATA_DIR/web.token"
      ui_print "- Generated UI access token at $DATA_DIR/web.token"
    else
      ui_print "- Token will be generated on first boot by magpie-ctl"
    fi
    unset _tok
  fi
else
  chmod 0600 "$DATA_DIR/web.token"
  ui_print "- Preserving existing $DATA_DIR/web.token"
fi

rm -f "$DATA_DIR/run/stopped"

ui_print "- Data directory: $DATA_DIR"
ui_print "- Original Magpie Web UI: http://127.0.0.1:3430"
ui_print "- Gateway API: http://127.0.0.1:3425"
ui_print "- CLI: su -c magpie-ctl status | hotspot on | logs"
