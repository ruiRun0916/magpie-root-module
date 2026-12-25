#!/bin/sh
set -eu

# Build a flashable Magisk / KernelSU / APatch root module zip for Magpie AI Gateway.
# Usage: sh build/android-module/build.sh [arm64|amd64|universal]

ARCH="${1:-arm64}"
case "$ARCH" in
  arm64|amd64|universal) ;;
  *)
    echo "usage: $0 [arm64|amd64|universal]" >&2
    exit 1
    ;;
esac

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
cd "$ROOT_DIR"

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null | tr -cd 'A-Za-z0-9._+-' || printf 'dev')}"
[ -n "$VERSION" ] || VERSION="dev"

LEAN="${LEAN:-grpcnotrace}"
ANDROIDLD="${ANDROIDLD:--checklinkname=0}"
LDFLAGS="-s -w -X main.version=$VERSION $ANDROIDLD"

# Derive a monotonic positive integer versionCode for root managers.
if [ -n "${VERSION_CODE:-}" ]; then
  VC="$VERSION_CODE"
else
  VC_RAW=$(printf '%s' "$VERSION" | sed -E 's/^v//' | cut -d- -f1)
  case "$VC_RAW" in
    [0-9]*.[0-9]*.[0-9]*)
      _maj=$(printf '%s' "$VC_RAW" | cut -d. -f1 | tr -cd '0-9')
      _min=$(printf '%s' "$VC_RAW" | cut -d. -f2 | tr -cd '0-9')
      _pat=$(printf '%s' "$VC_RAW" | cut -d. -f3 | tr -cd '0-9')
      VC=$((_maj * 10000 + _min * 100 + _pat))
      ;;
    *)
      VC=$(git rev-list --count HEAD 2>/dev/null | tr -cd '0-9' || printf '1')
      ;;
  esac
  [ -n "$VC" ] && [ "$VC" -gt 0 ] 2>/dev/null || VC=1
fi

# Ensure packedassets files exist before cross-compiling with -tags packedassets.
if [ ! -f internal/gui/assets.zip ] || [ ! -f internal/gateway/chatpage/chat-demo.packed.zip ]; then
  echo "  packing assets..."
  go run ./build/assetpack internal/gui/assets internal/gui/assets.zip
  go run ./build/datapack
  go run ./build/chatpack internal/gateway/chatpage/chat-demo-v0.1.1.zip internal/gateway/chatpage/chat-demo.packed.zip
fi

OUT_DIR="$ROOT_DIR/dist"
mkdir -p "$OUT_DIR"
STAGE=$(mktemp -d "${TMPDIR:-/tmp}/magpie-android-module.XXXXXX")
trap 'rm -rf "$STAGE"' EXIT

cp -R "$SCRIPT_DIR/template/." "$STAGE/"
mkdir -p "$STAGE/bin" "$STAGE/webroot"
cp -R "$ROOT_DIR/internal/androidgw/assets/." "$STAGE/webroot/"

sed -e "s/@VERSION@/$VERSION/g" -e "s/@VERSION_CODE@/$VC/g" \
  "$STAGE/module.prop.in" > "$STAGE/module.prop"
rm -f "$STAGE/module.prop.in"

build_arch() {
  _a="$1"
  _out="$2"
  echo "  android/$_a (nogui packedassets $LEAN)"
  CGO_ENABLED=0 GOOS=android GOARCH="$_a" \
    go build -tags "nogui packedassets $LEAN" -trimpath -ldflags="$LDFLAGS" -o "$_out" .
  chmod 0755 "$_out"
}

if [ "$ARCH" = "universal" ]; then
  build_arch arm64 "$STAGE/bin/magpie-arm64"
  build_arch amd64 "$STAGE/bin/magpie-amd64"
else
  build_arch "$ARCH" "$STAGE/bin/magpie"
  printf '%s\n' "$ARCH" > "$STAGE/bin/.arch"
fi

# Normalize script permissions before zipping.
find "$STAGE" -type d -exec chmod 0755 {} +
find "$STAGE" -type f -exec chmod 0644 {} +
chmod 0755 \
  "$STAGE/META-INF/com/google/android/update-binary" \
  "$STAGE/common/env.sh" \
  "$STAGE/customize.sh" \
  "$STAGE/service.sh" \
  "$STAGE/action.sh" \
  "$STAGE/uninstall.sh" \
  "$STAGE/bin/magpie-ctl" \
  "$STAGE/system/bin/magpie" \
  "$STAGE/system/bin/magpie-ctl"
[ -f "$STAGE/bin/magpie" ] && chmod 0755 "$STAGE/bin/magpie"
[ -f "$STAGE/bin/magpie-arm64" ] && chmod 0755 "$STAGE/bin/magpie-arm64"
[ -f "$STAGE/bin/magpie-amd64" ] && chmod 0755 "$STAGE/bin/magpie-amd64"

ZIP_PATH="$OUT_DIR/magpie-root-module-${VERSION}-${ARCH}.zip"
rm -f "$ZIP_PATH"
(
  cd "$STAGE"
  zip -r9 -q "$ZIP_PATH" .
)

echo "  built: $ZIP_PATH"
ls -lh "$ZIP_PATH"
