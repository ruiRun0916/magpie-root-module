# Magpie AI Gateway — Android Root 模块 / Android Root Module

将 Magpie 编译为适用于 **Magisk v24–v28+、KernelSU / KernelSU Next 和 APatch** 的可刷入 root 模块（`id=magpie_gateway`），在安卓手机上运行轻量级系统级 AI 网关，支持通过手机热点共享给已连接设备，并提供简洁无装饰的本地管理界面。

## 功能

- **系统级网关**：开机自启（`service.sh` 守护进程 + 日志轮转 + 指数退避重启），默认本机 API 地址 `http://127.0.0.1:3425`。
- **原版 API 兼容**：支持 Magpie 原有 API 端点（如 `/v1/chat/completions`、`/v1/responses`、`/v1/messages`）与网关密钥。
- **热点共享开关**：
  - 默认关闭：仅监听 `127.0.0.1:3425`。
  - 开启后：绑定非本机地址并自动创建默认 `sk-magpie-...` 密钥。
  - **仅限热点设备**（可选）：通过应用层 `PeerFilter` 与 root `iptables`/`ip6tables` `MAGPIE_IN` 链双重限制，仅允许热点/USB 共享子网并屏蔽普通 Wi-Fi 和蜂窝网络（`rmnet+`/`ccmni+` 等）。
- **账号与服务商管理**：支持 Codex OAuth / Device Code、GitHub Copilot Device Code、Gemini CLI OAuth、ChatGPT API OAuth、Claude Setup Token、JSON 导入，以及所有内置预设和自定义 API 服务商。
- **简洁管理界面**：无渐变、无发光、无多余装饰，自动跟随系统浅色/深色模式，支持中/英切换。同时支持 KernelSU / APatch 内置 WebUI（`window.ksu.exec` 桥接）和浏览器访问（Token 登录或通过模块操作按钮一键打开）。
- **资源控制**：默认 `GOMEMLIMIT=128MiB`、`GOGC=50`、`GOMAXPROCS=2`，且尝试设置 `oom_score_adj=-500`。

## 构建

```sh
# 默认构建 arm64 模块包
make android-module

# 构建 x86_64 / universal 模块包
make android-module ANDROID_ARCH=amd64
make android-module ANDROID_ARCH=universal
```

输出文件：`dist/magpie-root-module-<version>-<arch>.zip`。

## 刷入与使用

1. 在 Magisk / KernelSU / APatch 中选择「从本地安装」刷入生成的 zip 包并重启手机。
2. **打开管理界面**：
   - **KernelSU / APatch**：在模块列表点击「WebUI」。
   - **Magisk**：在模块列表点击「操作 (Action)」按钮，会自动确保服务启动并打开已鉴权的 `http://127.0.0.1:3430`。
   - 或手动访问 `http://127.0.0.1:3430` 并输入 `/data/adb/magpie/web.token` 中的访问令牌。
3. 在「账号」页登录订阅或添加 API 服务商；在「密钥」页新建/复制调用密钥；在「网关」页按需开启「热点共享」并复制 API 地址。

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

## 数据与配置路径

- 模块文件：`/data/adb/modules/magpie_gateway/`
- 持久化数据（更新模块时保留）：`/data/adb/magpie/`
  - `module.conf`：启动参数（`GATEWAY_PORT`、`UI_PORT`、`GOMEMLIMIT`、`GOGC`、`GOMAXPROCS`、`AUTO_START`、`DISABLE_FIREWALL`）
  - `web.token`：管理界面访问令牌（权限 `0600`）
  - `config/android-gateway.json`：Android 专用配置（如 `hotspotOnly`，权限 `0600`）
  - `logs/gateway.log`：运行日志（超过 2 MiB 自动轮转）
- 卸载模块时默认保留 `/data/adb/magpie/`；如需同时清理，卸载前创建 `/data/adb/magpie/.purge_on_uninstall`。

## 安全说明

- 管理界面默认仅监听 `127.0.0.1:3430`，且所有 `/api/android/*` 接口（除 `/api/android/health`）均需 Bearer 令牌或同源 HttpOnly Cookie 校验。
- CORS 仅对携带 Bearer 令牌且来源为 `https://mui.kernelsu.org`、`https://mui.apatch.dev`、`http://localhost` 或 `http://127.0.0.1` 的请求返回允许头。
- 开启热点共享时务必保持使用网关密钥，避免未授权设备调用。

## English Summary

`make android-module` cross-compiles Magpie (`CGO_ENABLED=0 GOOS=android -tags "nogui packedassets grpcnotrace"`) and packages a flashable root module (`dist/magpie-root-module-<version>-<arch>.zip`) compatible with Magisk v24–v28+, KernelSU / KernelSU Next, and APatch.

- Default local API: `http://127.0.0.1:3425` (UI: `http://127.0.0.1:3430`, token in `/data/adb/magpie/web.token`).
- Root CLI: `su -c "magpie-ctl status|start|stop|restart|hotspot [on|off|status]|logs [N]|open|firewall clear"`.
- Hotspot sharing toggles LAN binding with an auto-generated API key, optional `hotspotOnly` enforcement via both `gateway.PeerFilter` and the root `MAGPIE_IN` `iptables`/`ip6tables` chain (blocking cellular interfaces such as `rmnet+`/`ccmni+`).
- Persistent state lives under `/data/adb/magpie/` (preserved across module upgrades and uninstalls unless `.purge_on_uninstall` exists).
- The WebUI (`internal/androidgw/assets/`, copied into `webroot/`) uses plain system-utility styling (light/dark, zh/en) and works both in KernelSU/APatch WebUI (`window.ksu.exec`) and in a regular mobile browser.
