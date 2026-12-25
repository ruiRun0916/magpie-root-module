# Magpie Android Root Module

**简体中文** · [English](README.en.md) · [详细文档](docs/android-root-module.md)

[![License](https://img.shields.io/badge/license-MIT-111111)](LICENSE) ![Magisk](https://img.shields.io/badge/Magisk-v24--v28%2B-00af9c) ![KernelSU](https://img.shields.io/badge/KernelSU%20%2F%20Next-supported-2563eb) ![APatch](https://img.shields.io/badge/APatch-supported-52525b) ![Rust](https://img.shields.io/badge/rootctl-Rust%20musl-dea584) ![Arch](https://img.shields.io/badge/Android-arm64%20%2F%20x86__64-18181b)

基于 [yetone/magpie](https://github.com/yetone/magpie) 的可刷入 Android Root 模块（`id=magpie_gateway`）：

- **100% 保留原版 Magpie 浏览器 Web 界面**（直接运行 `magpie web --addr 127.0.0.1:3430 --no-open --gateway`，不重构/不删减任何前端页面与 API）。
- **Rust 重写 Root 守护与控制面（`rust/magpie-rootctl/` → `bin/magpie-ctl`）**：零外部依赖、静态链接 `musl`（`arm64` 仅 ~450 KB），负责开机自启托管、日志轮转、`oom_score_adj`、令牌生成、热点共享开关、`iptables`/`ip6tables` `MAGPIE_IN` 防火墙与 `/proc/net/arp` 热点设备检测。

## 核心特性

- **原版界面与完整功能**：OAuth / 订阅账号登录、预设与自定义服务商、路由组、密钥管理、模型列表、调用统计、插件与隐私脱敏全部与原版 Magpie 浏览器界面一致。
- **轻量快捷复制面板（`<>` WebUI）**：单文件零依赖（~16 KB），一键复制 **API 地址**（OpenAI `/v1`、Anthropic、Gemini，本机与热点/局域网）、**API Key**（支持显示/隐藏/复制/新建）、**可搜索模型名**，内置**热点共享开关**与**双源更新检查**。
- **高稳定 Rust 守护（`magpie-ctl supervise`）**：
  - 等待 `sys.boot_completed=1` 后自启；基于 `/proc/sys/kernel/random/boot_id` 自动清理跨重启残留停止标记。
  - **10 秒看门狗**：持续探测原版 UI（`/manifest.json`）与网关 TCP 端口，卡死连续失败 6 次（60s）自动重启；崩溃指数退避重启（2s → 5s → 10s → 30s）。
  - 超过 2 MiB 自动轮转日志，默认 `GOMEMLIMIT=128MiB` / `GOGC=50` / `GOMAXPROCS=2`，持续维护守护与子进程 `oom_score_adj=-500`。
- **双源更新**：
  - **模块更新（`ruiRun0916/magpie-root-module`）**：`module.prop` 内置 `updateJson`，Magisk/KernelSU/APatch 管理器可直接显示更新按钮；面板内亦支持一键检查并下载刷入（`magpie-ctl self-update`）。
  - **原版上游更新（`yetone/magpie-releases`）**：面板内实时查询最新原版版本并提供跳转链接；仓库通过 `.github/workflows/sync-upstream.yml` 每日自动检查上游新版本。
- **热点共享与防火墙**：
  - 默认关闭：仅监听 `127.0.0.1:3425`。
  - 开启后：调用 `magpie lan on` 自动生成 `sk-magpie-...` 密钥并热重绑，同时由 Rust `magpie-ctl` 下发 `iptables`/`ip6tables` `MAGPIE_IN` 链。
  - **仅限热点设备**（`--hotspot-only`）：仅放行热点/USB 共享接口（含单射频 `wlan0` `192.168.43.0/24`），屏蔽普通 Wi-Fi 和蜂窝网络（`rmnet+`/`ccmni+` 等），并在 Go 网关侧叠加 `PeerFilter` 双重防护。
- **Android 14+ 兼容**：自动设置包含 `/apex/com.android.conscrypt/cacerts` 的 `SSL_CERT_DIR`，无 Termux 时回退至 `/system/bin/am start --user 0` 打开浏览器。

## 环境要求

- 已获取 Root 权限的 Android 设备：**Magisk v24–v28+**、**KernelSU / KernelSU Next** 或 **APatch**
- 架构支持：`arm64`（默认）与 `x86_64`

## 安装与使用

1. 从 [Releases](https://github.com/ruiRun0916/magpie-root-module/releases) 下载 `magpie-root-module-<version>-arm64.zip`（或自行构建）。
2. 在 Magisk / KernelSU / APatch 中选择「从本地安装」刷入并重启。
3. **模块卡片两个按钮**：
   - **左侧 `▶`（Action）**：自动确保服务启动并在浏览器中直接打开 **原版 Magpie 浏览器界面**（`http://127.0.0.1:3430/?k=<token>`）。
   - **右侧 `<>`（WebUI）**：打开轻量快捷复制面板，快速复制 API 地址、API Key、模型名，开关热点共享与检查双源更新。
   - 也可以随时在浏览器手动访问 `http://127.0.0.1:3430`，输入 `/data/adb/magpie/web.token` 中的 32 位访问令牌。

## 客户端 API 接入

| 协议 | 本机 Base URL | 鉴权头 |
| --- | --- | --- |
| OpenAI | `http://127.0.0.1:3425/v1` | `Authorization: Bearer <key>` |
| Anthropic | `http://127.0.0.1:3425` | `x-api-key: <key>` |
| Gemini | `http://127.0.0.1:3425` | `x-goog-api-key: <key>` |

开启热点共享后，在热点设备上将 `127.0.0.1` 替换为手机热点地址（如 `192.168.43.1`），并带上原版界面中创建或自动生成的网关密钥即可调用。

## 命令行管理（Rust `magpie-ctl`，需 root）

```sh
su -c "magpie-ctl status"                              # 查看运行状态与热点客户端数
su -c "magpie-ctl status --json"                       # JSON 格式输出
su -c "magpie-ctl start | stop | restart"              # 启停或重启服务
su -c "magpie-ctl hotspot on --hotspot-only"           # 开启热点共享（仅限热点/USB 共享设备）
su -c "magpie-ctl hotspot on --lan-all"                # 开启共享（允许 Wi-Fi 与热点）
su -c "magpie-ctl hotspot off"                         # 关闭共享
su -c "magpie-ctl hotspot status"                      # 查看共享/防火墙/客户端详情
su -c "magpie-ctl clients"                             # 列出 /proc/net/arp 热点设备
su -c "magpie-ctl logs 100"                            # 查看最近 100 行日志
su -c "magpie-ctl open"                                # 浏览器打开原版 Web UI
su -c "magpie-ctl firewall sync | clear"               # 同步或清理 MAGPIE_IN 防火墙链
```

## 从源码构建

需要 Go 工具链、Rust（`rustup target add aarch64-unknown-linux-musl`）与 `zip`：

```sh
# 默认构建 arm64 模块包（Go 引擎 + 静态 Rust magpie-ctl）
make android-module

# 构建 x86_64 或 universal 双架构模块包
make android-module ANDROID_ARCH=amd64
make android-module ANDROID_ARCH=universal
```

输出路径：`dist/magpie-root-module-<version>-<arch>.zip`。

单独测试 Rust 控制端：

```sh
cargo test --manifest-path rust/magpie-rootctl/Cargo.toml
```

## 目录与持久化

- 模块目录：`/data/adb/modules/magpie_gateway/`
  - `bin/magpie`：原版 Go 网关与 Web UI 引擎
  - `bin/magpie-ctl`：静态链接 Rust 守护与控制程序
  - `webroot/index.html`：KernelSU/APatch 轻量跳转入口（直达原版 `http://127.0.0.1:3430`）
- 持久化数据（升级默认保留）：`/data/adb/magpie/`
  - `module.conf`、`web.token`（`0600`）、`config/magpie/android-gateway.json`（`0600`）、`logs/gateway.log`
  - 卸载默认保留数据；如需一并清除，卸载前创建 `/data/adb/magpie/.purge_on_uninstall`。

## 致谢与许可

基于 [yetone/magpie](https://github.com/yetone/magpie) 开发，沿用 [MIT License](LICENSE)。
