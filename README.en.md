# Magpie Android Root Module

[简体中文](README.md) · **English** · [Docs](docs/android-root-module.md)

[![License](https://img.shields.io/badge/license-MIT-111111)](LICENSE) ![Magisk](https://img.shields.io/badge/Magisk-v24--v28%2B-00af9c) ![KernelSU](https://img.shields.io/badge/KernelSU%20%2F%20Next-supported-2563eb) ![APatch](https://img.shields.io/badge/APatch-supported-52525b) ![Rust](https://img.shields.io/badge/rootctl-Rust%20musl-dea584) ![Arch](https://img.shields.io/badge/Android-arm64%20%2F%20x86__64-18181b)

A flashable Android root module (`id=magpie_gateway`) built on [yetone/magpie](https://github.com/yetone/magpie):

- **Unmodified original Magpie browser Web UI**: runs `magpie web --addr 127.0.0.1:3430 --no-open --gateway` directly, keeping every page and API intact.
- **Rust root supervisor & CLI (`rust/magpie-rootctl/` → `bin/magpie-ctl`)**: zero-dependency, statically linked `musl` binary (~450 KB on `arm64`) handling boot supervision, log rotation, `oom_score_adj`, token generation, hotspot sharing toggles, `iptables`/`ip6tables` `MAGPIE_IN` firewall rules, and `/proc/net/arp` client discovery.

## Features

- **Full original Web UI & gateway**: OAuth/subscription sign-ins, presets & custom API providers, routing groups, keys, models, usage stats, plugins, and privacy masking all work natively.
- **Rust supervisor (`magpie-ctl supervise`)**: waits for `sys.boot_completed=1`, rotates logs above 2 MiB, restarts with exponential backoff (2s → 5s → 10s → 30s), applies `GOMEMLIMIT=128MiB` / `GOGC=50` / `GOMAXPROCS=2`, and sets `oom_score_adj=-500` best-effort.
- **Hotspot sharing & firewall**:
  - Off by default (`127.0.0.1:3425` only).
  - On: invokes `magpie lan on` (creating a default `sk-magpie-...` key and rebinding live) and reconciles the root `iptables`/`ip6tables` `MAGPIE_IN` chain.
  - **Hotspot-only (`--hotspot-only`)**: allows hotspot/USB tether interfaces (including single-radio `wlan0` `192.168.43.0/24`), blocks regular Wi-Fi and cellular interfaces (`rmnet+`, `ccmni+`, etc.), and enforces `PeerFilter` inside the Go gateway as defense-in-depth.
- **Android 14+ ready**: sets `SSL_CERT_DIR` including `/apex/com.android.conscrypt/cacerts` and falls back to `/system/bin/am start --user 0` when `termux-open-url` is absent.

## Installation & Usage

1. Download `magpie-root-module-<version>-arm64.zip` from [Releases](https://github.com/ruiRun0916/magpie-root-module/releases) (or build from source).
2. Flash it in Magisk (v24–v28+), KernelSU / KernelSU Next, or APatch and reboot.
3. **Open the original Magpie Web UI**:
   - **KernelSU / APatch**: tap **WebUI** on the module card (redirects straight to `http://127.0.0.1:3430/?k=<token>`).
   - **Magisk**: tap **Action** to ensure the daemon is running and open the authenticated original Web UI in your browser.
   - Or open `http://127.0.0.1:3430` manually and enter the token in `/data/adb/magpie/web.token`.

## CLI Control (Rust `magpie-ctl`, root)

```sh
su -c "magpie-ctl status"                              # status and hotspot client count
su -c "magpie-ctl status --json"                       # JSON output
su -c "magpie-ctl start | stop | restart"              # lifecycle control
su -c "magpie-ctl hotspot on --hotspot-only"           # share with hotspot/USB tether only
su -c "magpie-ctl hotspot on --lan-all"                # share with Wi-Fi and hotspot
su -c "magpie-ctl hotspot off"                         # disable sharing
su -c "magpie-ctl hotspot status"                      # sharing, firewall, and clients
su -c "magpie-ctl clients"                             # /proc/net/arp hotspot clients
su -c "magpie-ctl logs 100"                            # tail last 100 log lines
su -c "magpie-ctl open"                                # open original Web UI in browser
su -c "magpie-ctl firewall sync | clear"               # sync or clear MAGPIE_IN chain
```

## Build from Source

Requires Go, Rust (`rustup target add aarch64-unknown-linux-musl`), and `zip`:

```sh
make android-module                        # arm64 (default)
make android-module ANDROID_ARCH=amd64     # x86_64
make android-module ANDROID_ARCH=universal # dual-arch
```

Run Rust unit tests:

```sh
cargo test --manifest-path rust/magpie-rootctl/Cargo.toml
```

## License

Built on [yetone/magpie](https://github.com/yetone/magpie) under the [MIT License](LICENSE).
