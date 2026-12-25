# Changelog

## v0.3.0 (2026-12-25)

- **快捷复制面板（`<>` 按钮）**：新增超轻量单文件 `webroot/index.html`（无第三方依赖、秒开、浅/深色跟随系统），支持一键复制：
  - API Base URL（OpenAI `/v1` / Anthropic / Gemini 切换，本机 + 热点/局域网地址）
  - 网关 API Key（全部启用/停用密钥、显示/隐藏、一键新建）
  - 可用模型名称（实时搜索 + 一键复制）
  - 热点共享开关与「仅限热点设备」开关
- **原版界面按钮（`▶` 按钮）**：点击直接启动服务并在浏览器打开原版 Magpie Web 界面（`http://127.0.0.1:3430`）。
- **稳定性强化（Rust Watchdog）**：
  - `stopped` 标记改为绑定当前 `boot_id`，**每次重启手机后自动清除旧停止状态并拉起网关**（仅在模块被管理器禁用时停止）。
  - Rust `magpie-ctl supervise` 新增 10 秒心跳看门狗：定期重刷 `oom_score_adj=-500`，若 UI 或网关端口连续 60 秒无响应自动重启。
  - `service.sh` 与 `action.sh` 显式注入完整 Android 及 Root 管理器 `PATH`。
- **双更新支持**：
  - **模块自身更新**：`module.prop` 接入 `updateJson`，Magisk / KernelSU / APatch 模块卡片原生弹出更新按钮；同时快捷面板内置「检查更新 / 一键更新」（通过 Go 原生 HTTPS 下载并用 `ksud`/`apd`/`magisk` 安装）。
  - **原版 Magpie 上游更新**：快捷面板显示 `yetone/magpie-releases` 最新版本；仓库新增每日定时 `.github/workflows/sync-upstream.yml` 检查上游更新。

## v0.2.0

- 恢复 100% 原版 Magpie 浏览器 Web 界面（`magpie web --gateway`）。
- 新增零依赖静态链接 Rust `magpie-ctl` 守护进程、防火墙与控制端。

## v0.1.0

- 首个可刷入 Android Root 模块发布版本。
