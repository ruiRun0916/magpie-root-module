# Magpie Android Root 模块（原版 Web UI + Rust 控制面）

本模块（`id=magpie_gateway`）兼容 **Magisk v24–v28+、KernelSU / KernelSU Next 与 APatch**：

- **原版浏览器 Web 界面**：直接由 `magpie web --addr 127.0.0.1:3430 --no-open --gateway` 提供，不改动 `internal/gui/assets/`。
- **Rust 守护与控制工具（`rust/magpie-rootctl/` → `bin/magpie-ctl`）**：零依赖静态链接 `musl`（`arm64` 约 450 KB），负责开机托管、日志轮转、`oom_score_adj`、令牌生成、热点共享开关、root `iptables`/`ip6tables` `MAGPIE_IN` 防火墙及 `/proc/net/arp` 客户端检测。

## 构建

```sh
rustup target add aarch64-unknown-linux-musl
make android-module                        # 默认 arm64
make android-module ANDROID_ARCH=amd64     # x86_64
make android-module ANDROID_ARCH=universal # 双架构
```

Rust 单元测试：

```sh
cargo test --manifest-path rust/magpie-rootctl/Cargo.toml
```

## 常用命令（需 root）

```sh
su -c "magpie-ctl status"
su -c "magpie-ctl start | stop | restart"
su -c "magpie-ctl hotspot on --hotspot-only"
su -c "magpie-ctl hotspot on --lan-all"
su -c "magpie-ctl hotspot off"
su -c "magpie-ctl hotspot status"
su -c "magpie-ctl clients"
su -c "magpie-ctl logs 100"
su -c "magpie-ctl open"
su -c "magpie-ctl firewall sync | clear"
```

## 目录说明

- `/data/adb/modules/magpie_gateway/bin/magpie`：原版 Go 网关与 Web UI 引擎
- `/data/adb/modules/magpie_gateway/bin/magpie-ctl`：静态 Rust 守护与控制端
- `/data/adb/modules/magpie_gateway/webroot/index.html`：KernelSU/APatch 跳转入口（直达原版 `http://127.0.0.1:3430/?k=<token>`）
- `/data/adb/magpie/`：持久化配置、令牌（`web.token`，`0600`）、`config/magpie/android-gateway.json`（`0600`）与日志（`logs/gateway.log`）
- 卸载模块默认保留 `/data/adb/magpie/`；如需彻底清除，卸载前创建 `/data/adb/magpie/.purge_on_uninstall`。
