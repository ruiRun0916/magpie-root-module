# Magpie Android Root Module

**简体中文** · [English](README.en.md) · [详细文档](docs/android-root-module.md)

[![License](https://img.shields.io/badge/license-MIT-111111)](LICENSE) ![Magisk](https://img.shields.io/badge/Magisk-v24--v28%2B-00af9c) ![KernelSU](https://img.shields.io/badge/KernelSU%20%2F%20Next-supported-2563eb) ![APatch](https://img.shields.io/badge/APatch-supported-52525b) ![Arch](https://img.shields.io/badge/Android-arm64%20%2F%20x86__64-18181b)

基于 [yetone/magpie](https://github.com/yetone/magpie) 移植的可刷入 Android Root 模块（`id=magpie_gateway`），在手机上以轻量级系统服务运行 AI 网关。登录订阅账号或添加 API 服务商后，手机本机任意应用都可以直接调用 Magpie 提供的 OpenAI / Anthropic / Gemini 兼容接口与密钥；同时提供独立开关，可将网关安全共享给连接到手机热点的设备。

## 核心特性

- **系统级后台守护**：`service.sh` 开机自启、超过 2 MiB 自动日志轮转、指数退避重启（2s → 5s → 10s → 30s），默认限制 `GOMEMLIMIT=128MiB`、`GOGC=50`、`GOMAXPROCS=2`，并尝试设置 `oom_score_adj=-500`。
- **原版 API 兼容**：默认本机地址 `http://127.0.0.1:3425`，支持 `/v1/chat/completions`、`/v1/responses`、`/v1/messages` 及 Gemini 格式与网关密钥。
- **热点共享开关**：
  - 默认关闭：仅监听 `127.0.0.1:3425`。
  - 开启后：绑定局域网地址并自动创建默认 `sk-magpie-...` 密钥。
  - **仅限热点设备**（可选）：通过应用层 `gateway.PeerFilter` 与 root `iptables`/`ip6tables` `MAGPIE_IN` 链双重限制，放行热点/USB 共享子网（兼容单射频 `wlan0` `192.168.43.0/24`），并屏蔽普通 Wi-Fi 和蜂窝网络（`rmnet+`/`ccmni+` 等）。
- **账号与服务商管理**：支持 ChatGPT / Codex（OAuth & Device Code）、GitHub Copilot（Device Code）、Gemini CLI（OAuth）、ChatGPT API（OAuth）、Claude Setup Token、JSON 账号导入，以及全部内置预设与自定义 API 服务商（增删改、启停、测试）。
- **简洁移动端 WebUI**：纯系统设置风格，无渐变、发光、阴影堆砌或装饰元素；自动跟随系统浅色/深色模式，支持中/英切换，包含 4 个底部标签页（网关 / 账号 / 密钥 / 模型）。同时支持 KernelSU / APatch 内置 WebUI（`window.ksu.exec` 桥接）和手机浏览器访问。
- **Android 14+ 兼容**：启动时自动将 `/apex/com.android.conscrypt/cacerts`（含传统系统/用户证书目录）加入 `SSL_CERT_DIR`，无 Termux 时回退至 `/system/bin/am start --user 0` 打开浏览器。

## 环境要求

- 已获取 Root 权限的 Android 设备：**Magisk v24–v28+**、**KernelSU / KernelSU Next** 或 **APatch**
- 架构支持：`arm64`（默认）与 `x86_64`

## 安装与使用

1. 从源码构建或获取 `magpie-root-module-<version>-arm64.zip`。
2. 在 Magisk / KernelSU / APatch 中选择「从本地安装」，刷入 zip 包并重启手机。
3. **打开管理界面**：
   - **KernelSU / APatch**：在模块列表中点击「WebUI」。
   - **Magisk**：在模块列表中点击「操作（Action）」，会自动启动服务并用默认浏览器打开已鉴权的 `http://127.0.0.1:3430`。
   - 或手动访问 `http://127.0.0.1:3430`，输入 `/data/adb/magpie/web.token` 中的 32 位访问令牌登录。
4. 在「账号」页登录订阅或添加 API 服务商；在「密钥」页新建/复制调用密钥；在「网关」页按需打开「热点共享」并复制 API 地址。

## 客户端 API 接入

**本机应用调用**（关闭「本机调用需要密钥」时本机可免密钥调用）：

| 协议 | Base URL | 鉴权头 |
| --- | --- | --- |
| OpenAI | `http://127.0.0.1:3425/v1` | `Authorization: Bearer <key>` |
| Anthropic | `http://127.0.0.1:3425` | `x-api-key: <key>` |
| Gemini | `http://127.0.0.1:3425` | `x-goog-api-key: <key>` |

**热点设备调用**：开启「热点共享」后，在 WebUI「网关」页复制热点地址（例如 `http://192.168.43.1:3425/v1`）与默认共享密钥或新建的专用密钥即可调用。

## 命令行管理（需 root）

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

## 从源码构建

需要 Go 工具链与 `zip` 命令：

```sh
# 默认构建 arm64 模块包
make android-module

# 构建 x86_64 或 universal 双架构模块包
make android-module ANDROID_ARCH=amd64
make android-module ANDROID_ARCH=universal
```

输出路径：`dist/magpie-root-module-<version>-<arch>.zip`。

构建参数使用 `CGO_ENABLED=0 GOOS=android -tags "nogui packedassets grpcnotrace" -trimpath -ldflags="-s -w -X main.version=<ver> -checklinkname=0"`，模块 `webroot/` 直接拷贝自 `internal/androidgw/assets/`。

## 数据与目录说明

- 模块目录：`/data/adb/modules/magpie_gateway/`
- 持久化数据目录（升级模块时保留）：`/data/adb/magpie/`
  - `module.conf`：启动配置（`GATEWAY_PORT`、`UI_PORT`、`GOMEMLIMIT`、`GOGC`、`GOMAXPROCS`、`AUTO_START`、`DISABLE_FIREWALL`）
  - `web.token`：管理界面访问令牌（权限 `0600`；若刷入阶段无法执行二进制，会回退至 `/dev/urandom` 生成或首次启动时生成）
  - `config/android-gateway.json`：Android 网关专用配置（如 `hotspotOnly`，权限 `0600`）
  - `logs/gateway.log`：运行日志（超过 2 MiB 自动轮转）
- 卸载模块时默认保留 `/data/adb/magpie/`；如需彻底清除，卸载前创建 `/data/adb/magpie/.purge_on_uninstall`。

## 安全机制

- 管理界面默认仅监听 `127.0.0.1:3430`；除 `/api/android/health` 外所有 `/api/android/*` 接口均校验 Bearer 令牌或同源 HttpOnly Cookie（`SameSite=Lax`）。
- CORS 仅对携带 Bearer 令牌且来源为 `https://mui.kernelsu.org`、`https://mui.apatch.dev`、`http://localhost` 或 `http://127.0.0.1` 的请求返回允许头。
- `android-gateway.json` 解析异常时自动 fail-closed 为 `hotspotOnly: true`。
- 蜂窝数据接口（`rmnet*`、`ccmni*` 等）始终排除在共享地址列表外，并在 `PeerFilter` 与 `MAGPIE_IN` 防火墙链中阻断。
- 热点共享必须配合启用网关密钥使用。

## 致谢与许可

本项目基于 [yetone/magpie](https://github.com/yetone/magpie) 移植开发，沿用 [MIT License](LICENSE)。
