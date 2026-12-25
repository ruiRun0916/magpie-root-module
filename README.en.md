# Magpie Android Root Module

[简体中文](README.md) · **English** · [Docs](docs/android-root-module.md)

[![License](https://img.shields.io/badge/license-MIT-111111)](LICENSE) ![Magisk](https://img.shields.io/badge/Magisk-v24--v28%2B-00af9c) ![KernelSU](https://img.shields.io/badge/KernelSU%20%2F%20Next-supported-2563eb) ![APatch](https://img.shields.io/badge/APatch-supported-52525b) ![Arch](https://img.shields.io/badge/Android-arm64%20%2F%20x86__64-18181b)

A flashable Android root module (`id=magpie_gateway`) ported from [yetone/magpie](https://github.com/yetone/magpie) that runs Magpie as a lightweight system-level AI gateway. Sign in to your AI subscriptions or add API providers once, then call Magpie's OpenAI / Anthropic / Gemini-compatible endpoints and keys from any app on the phone — with a toggle switch to share the gateway with devices connected to the phone's hotspot.

## Features

- **System-level supervisor**: Boot autostart via `service.sh`, automatic log rotation (>2 MiB), exponential backoff restarts (2s → 5s → 10s → 30s), default `GOMEMLIMIT=128MiB`, `GOGC=50`, `GOMAXPROCS=2`, and best-effort `oom_score_adj=-500`.
- **Original API compatibility**: Default loopback endpoint `http://127.0.0.1:3425`, serving `/v1/chat/completions`, `/v1/responses`, `/v1/messages`, and Gemini-compatible routes with Magpie gateway keys.
- **Hotspot sharing toggle**:
  - Off by default: binds `127.0.0.1:3425` only.
  - On: binds LAN interfaces and automatically generates a default `sk-magpie-...` key.
  - **Hotspot clients only** (optional): enforces both `gateway.PeerFilter` and the root `iptables`/`ip6tables` `MAGPIE_IN` chain, allowing hotspot/USB tether subnets (including single-radio `wlan0` `192.168.43.0/24`) while blocking regular Wi-Fi and cellular interfaces (`rmnet+`, `ccmni+`, etc.).
- **Accounts and providers**: ChatGPT / Codex (OAuth & Device Code), GitHub Copilot (Device Code), Gemini CLI (OAuth), ChatGPT API (OAuth), Claude Setup Token, JSON account import, plus built-in presets and custom API providers (CRUD, enable/disable, probe).
- **Plain mobile WebUI**: System-utility styling without gradients, glows, heavy shadows, or decorative effects. Follows system light/dark mode, switches between Chinese and English, and organizes controls into four tabs (Gateway / Accounts / Keys / Models). Supports both KernelSU/APatch built-in WebUI (`window.ksu.exec`) and regular mobile browsers.
- **Android 14+ compatibility**: Automatically adds `/apex/com.android.conscrypt/cacerts` (alongside legacy system/user CA dirs) to `SSL_CERT_DIR`, and falls back to `/system/bin/am start --user 0` when `termux-open-url` is absent.

## Requirements

- Rooted Android device running **Magisk v24–v28+**, **KernelSU / KernelSU Next**, or **APatch**
- Architecture: `arm64` (default) or `x86_64`

## Installation & Usage

1. Build or obtain `magpie-root-module-<version>-arm64.zip`.
2. Flash the zip in Magisk / KernelSU / APatch and reboot.
3. **Open the management UI**:
   - **KernelSU / APatch**: tap **WebUI** on the module card.
   - **Magisk**: tap **Action** to ensure the daemon is running and open the authenticated `http://127.0.0.1:3430` page in the browser.
   - Or open `http://127.0.0.1:3430` manually and enter the 32-hex token stored in `/data/adb/magpie/web.token`.
4. Add accounts or API providers in **Accounts**, create/copy keys in **Keys**, and toggle **Hotspot sharing** in **Gateway** as needed.

## Client API Endpoints

**On-device apps** (no key required on loopback unless "Require key on localhost" is enabled):

| Protocol | Base URL | Auth Header |
| --- | --- | --- |
| OpenAI | `http://127.0.0.1:3425/v1` | `Authorization: Bearer <key>` |
| Anthropic | `http://127.0.0.1:3425` | `x-api-key: <key>` |
| Gemini | `http://127.0.0.1:3425` | `x-goog-api-key: <key>` |

**Hotspot devices**: Enable **Hotspot sharing**, then copy the displayed hotspot URL (for example `http://192.168.43.1:3425/v1`) and a gateway key from the **Gateway** or **Keys** tab.

## CLI Control (root)

```sh
su -c "magpie-ctl status"
su -c "magpie-ctl start"
su -c "magpie-ctl stop"
su -c "magpie-ctl restart"
su -c "magpie-ctl hotspot on"
su -c "magpie-ctl hotspot off"
su -c "magpie-ctl hotspot status"
su -c "magpie-ctl logs 100"
su -c "magpie-ctl open"
su -c "magpie-ctl firewall clear"
```

## Build from Source

Requires Go and `zip`:

```sh
# Default arm64 module zip
make android-module

# x86_64 or universal dual-arch module zip
make android-module ANDROID_ARCH=amd64
make android-module ANDROID_ARCH=universal
```

Output: `dist/magpie-root-module-<version>-<arch>.zip`.

Cross-compiles with `CGO_ENABLED=0 GOOS=android -tags "nogui packedassets grpcnotrace" -trimpath -ldflags="-s -w -X main.version=<ver> -checklinkname=0"`, copying `internal/androidgw/assets/` into the module's `webroot/`.

## Paths & Persistence

- Module directory: `/data/adb/modules/magpie_gateway/`
- Persistent data (preserved across upgrades): `/data/adb/magpie/`
  - `module.conf`: runtime settings (`GATEWAY_PORT`, `UI_PORT`, `GOMEMLIMIT`, `GOGC`, `GOMAXPROCS`, `AUTO_START`, `DISABLE_FIREWALL`)
  - `web.token`: WebUI access token (`0600`; falls back to `/dev/urandom` in recovery or first boot if needed)
  - `config/android-gateway.json`: Android-specific settings such as `hotspotOnly` (`0600`)
  - `logs/gateway.log`: gateway log (rotated above 2 MiB)
- Uninstall keeps `/data/adb/magpie/` by default; create `/data/adb/magpie/.purge_on_uninstall` beforehand to remove it on uninstall.

## Security

- The WebUI binds `127.0.0.1:3430` by default; every `/api/android/*` endpoint except `/api/android/health` requires a Bearer token or same-origin HttpOnly cookie (`SameSite=Lax`).
- CORS headers are echoed only for Bearer-authenticated requests from `https://mui.kernelsu.org`, `https://mui.apatch.dev`, `http://localhost`, or `http://127.0.0.1`.
- Corrupt or unreadable `android-gateway.json` fails closed to `hotspotOnly: true`.
- Cellular interfaces (`rmnet*`, `ccmni*`, etc.) are always excluded from sharing endpoints and blocked by both `PeerFilter` and `MAGPIE_IN`.
- Always use a gateway key when hotspot sharing is enabled.

## Credits & License

Ported from [yetone/magpie](https://github.com/yetone/magpie) under the [MIT License](LICENSE).
