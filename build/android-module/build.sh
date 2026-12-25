#!/bin/sh
set -eu

# Build a flashable Magisk / KernelSU / APatch root module zip for Magpie AI Gateway.
# Serves the unmodified original Magpie browser Web UI with a static Rust root supervisor/CLI.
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
mkdir -p "$STAGE/bin"

sed -e "s/@VERSION@/$VERSION/g" -e "s/@VERSION_CODE@/$VC/g" \
  "$STAGE/module.prop.in" > "$STAGE/module.prop"
rm -f "$STAGE/module.prop.in"

build_go_arch() {
  _a="$1"
  _out="$2"
  echo "  android/$_a go engine (nogui packedassets $LEAN)"
  CGO_ENABLED=0 GOOS=android GOARCH="$_a" \
    go build -tags "nogui packedassets $LEAN" -trimpath -ldflags="$LDFLAGS" -o "$_out" .
  chmod 0755 "$_out"
}

build_rust_arch() {
  _a="$1"
  _out="$2"
  case "$_a" in
    arm64) _triple="aarch64-unknown-linux-musl" ;;
    amd64) _triple="x86_64-unknown-linux-musl" ;;
    *) echo "unsupported rust arch: $_a" >&2; exit 1 ;;
  esac
  echo "  android/$_a rust magpie-ctl ($_triple)"
  (
    cd "$ROOT_DIR/rust/magpie-rootctl"
    cargo build --release --target "$_triple"
  )
  cp "$ROOT_DIR/rust/magpie-rootctl/target/$_triple/release/magpie-ctl" "$_out"
  chmod 0755 "$_out"
}

if [ "$ARCH" = "universal" ]; then
  build_go_arch arm64 "$STAGE/bin/magpie-arm64"
  build_go_arch amd64 "$STAGE/bin/magpie-amd64"
  build_rust_arch arm64 "$STAGE/bin/magpie-ctl-arm64"
  build_rust_arch amd64 "$STAGE/bin/magpie-ctl-amd64"
else
  build_go_arch "$ARCH" "$STAGE/bin/magpie"
  build_rust_arch "$ARCH" "$STAGE/bin/magpie-ctl"
  printf '%s\n' "$ARCH" > "$STAGE/bin/.arch"
fi

find "$STAGE" -type d -exec chmod 0755 {} +
find "$STAGE" -type f -exec chmod 0644 {} +
chmod 0755 \
  "$STAGE/META-INF/com/google/android/update-binary" \
  "$STAGE/common/env.sh" \
  "$STAGE/customize.sh" \
  "$STAGE/service.sh" \
  "$STAGE/action.sh" \
  "$STAGE/uninstall.sh" \
  "$STAGE/system/bin/magpie" \
  "$STAGE/system/bin/magpie-ctl"
for _b in magpie magpie-arm64 magpie-amd64 magpie-ctl magpie-ctl-arm64 magpie-ctl-amd64; do
  [ -f "$STAGE/bin/$_b" ] && chmod 0755 "$STAGE/bin/$_b"
done

ZIP_PATH="$OUT_DIR/magpie-root-module-${VERSION}-${ARCH}.zip"
rm -f "$ZIP_PATH"
(
  cd "$STAGE"
  zip -r9 -q "$ZIP_PATH" .
)

echo "  built: $ZIP_PATH"
ls -lh "$ZIP_PATH"
