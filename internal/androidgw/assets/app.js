(function () {
  "use strict";

  const CTL_BIN = "/data/adb/modules/magpie_gateway/bin/magpie-ctl";
  const hasKSU = typeof window.ksu === "object" && window.ksu !== null && typeof window.ksu.exec === "function";

  const I18N = {
    zh: {
      refresh: "刷新",
      close: "关闭",
      copy: "复制",
      copied: "已复制",
      copyFail: "复制失败，请手动选择",
      tabGateway: "网关",
      tabAccounts: "账号",
      tabKeys: "密钥",
      tabModels: "模型",
      running: "运行中",
      paused: "已暂停",
      stopped: "未运行",
      startSvc: "启动服务",
      stopSvc: "停止服务",
      restartSvc: "重启服务",
      pid: "PID",
      memory: "内存",
      uptime: "运行时长",
      hotspotTitle: "热点共享",
      hotspotSub: "允许连接手机热点的设备调用此网关（需密钥）",
      hotspotOnlyTitle: "仅限热点设备",
      hotspotOnlySub: "屏蔽普通 Wi-Fi 和蜂窝网络，仅允许热点/USB共享",
      firewallActive: "防火墙已启用",
      firewallOff: "防火墙未启用",
      firewallUnavailable: "无 iptables 权限（仅使用应用层过滤）",
      hotspotClients: "已连接热点设备",
      noClients: "暂无检测到热点设备",
      apiAddrs: "API 地址",
      localAddr: "本机",
      hotspotAddr: "热点",
      usbAddr: "USB 共享",
      wifiAddr: "Wi-Fi",
      tailscaleAddr: "Tailscale",
      otherAddr: "网络",
      noHotspotAddr: "当前未检测到可用热点或局域网地址",
      defaultKey: "默认共享密钥",
      noKeyYet: "开启热点共享时会自动创建密钥，也可在密钥页新建",
      settingsLabel: "基本设置",
      portLabel: "监听端口",
      savePort: "保存",
      localKeyTitle: "本机调用需要密钥",
      localKeySub: "开启后 127.0.0.1 调用也必须提供密钥",
      pauseTitle: "暂停网关",
      pauseSub: "临时关闭 API 监听，管理界面保持可用",
      addSubBtn: "登录订阅账号",
      addProvBtn: "添加 API 服务商",
      providersLabel: "已配置服务商与账号",
      noProviders: "尚未添加任何 AI 账号或 API 服务商",
      enabled: "已启用",
      disabled: "已停用",
      enable: "启用",
      disable: "停用",
      test: "测试",
      delete: "删除",
      testing: "测试中…",
      testOk: "连接正常",
      testFail: "连接失败",
      confirmDelete: "确定删除 {name}？",
      subSheetTitle: "登录订阅账号",
      importJSON: "导入账号 JSON",
      openBrowser: "打开浏览器授权",
      copyLink: "复制链接",
      copyCode: "复制代码",
      waitingAuth: "等待浏览器完成授权…",
      pasteCallback: "如浏览器跳转失败，请粘贴完整回调地址或授权码",
      submitCallback: "提交",
      cancelSignIn: "取消登录",
      signInDone: "登录成功",
      claudeTokenHint: "输入 `claude setup-token` 获取的 OAuth 令牌",
      tokenPlaceholder: "sk-ant-oat01-...",
      save: "保存",
      importAgentLabel: "账号类型",
      importPlaceholder: "粘贴账号 JSON 内容",
      importBtn: "导入",
      provSheetTitle: "添加 API 服务商",
      searchPreset: "搜索服务商预设…",
      customTab: "自定义",
      presetTab: "预设",
      provName: "名称",
      provKey: "API Key",
      provProto: "协议",
      provBaseURL: "Base URL",
      provModels: "模型列表（可选，逗号分隔）",
      keysLabel: "网关密钥",
      addKey: "新建密钥",
      keyNamePlaceholder: "备注名称，如 笔记本 / 平板",
      keyCustomPlaceholder: "自定义密钥（可选，留空自动生成）",
      noKeys: "暂无网关密钥",
      reveal: "显示",
      hide: "隐藏",
      rotate: "重置",
      confirmRotate: "确定重置该密钥？旧密钥会立即失效。",
      confirmRemoveKey: "确定删除该密钥？",
      clientRef: "客户端接入参考",
      modelsSub: "可用模型",
      callsSub: "最近请求",
      logsSub: "运行日志",
      searchModel: "搜索模型…",
      noModels: "暂无可用模型，请先添加 AI 账号或服务商",
      noCalls: "暂无请求记录",
      noLogs: "暂无日志",
      copyId: "复制 ID",
      saved: "已保存",
      deleted: "已删除",
      switched: "已更新",
      loadFail: "加载失败",
      svcStarted: "服务已启动",
      svcStopped: "服务已停止",
      svcRestarted: "服务已重启",
      actionFail: "操作失败",
      allModels: "全部",
      accountsCount: "{n} 个账号",
      modelsCount: "{n} 个模型",
      keysCount: "{n} 个密钥",
      activeTag: "当前",
      lapsedTag: "需重登",
      switchActive: "切换",
      forget: "移除",
      authWaitingUrl: "正在获取授权链接…",
      copiedKey: "密钥已复制",
      createdKey: "已创建并复制密钥",
      rotatedKey: "已重置并复制密钥"
    },
    en: {
      refresh: "Refresh",
      close: "Close",
      copy: "Copy",
      copied: "Copied",
      copyFail: "Copy failed; select manually",
      tabGateway: "Gateway",
      tabAccounts: "Accounts",
      tabKeys: "Keys",
      tabModels: "Models",
      running: "Running",
      paused: "Paused",
      stopped: "Stopped",
      startSvc: "Start",
      stopSvc: "Stop",
      restartSvc: "Restart",
      pid: "PID",
      memory: "RAM",
      uptime: "Uptime",
      hotspotTitle: "Hotspot sharing",
      hotspotSub: "Allow devices on this phone's hotspot to use the gateway (key required)",
      hotspotOnlyTitle: "Hotspot clients only",
      hotspotOnlySub: "Block normal Wi-Fi and cellular; allow hotspot/USB tether only",
      firewallActive: "Firewall active",
      firewallOff: "Firewall inactive",
      firewallUnavailable: "No iptables (app-level filter only)",
      hotspotClients: "Connected hotspot clients",
      noClients: "No hotspot clients detected",
      apiAddrs: "API endpoints",
      localAddr: "Local",
      hotspotAddr: "Hotspot",
      usbAddr: "USB tether",
      wifiAddr: "Wi-Fi",
      tailscaleAddr: "Tailscale",
      otherAddr: "Network",
      noHotspotAddr: "No hotspot or LAN address detected",
      defaultKey: "Default gateway key",
      noKeyYet: "Created automatically when sharing is enabled, or add one in Keys",
      settingsLabel: "Settings",
      portLabel: "Port",
      savePort: "Save",
      localKeyTitle: "Require key on localhost",
      localKeySub: "Require a key even from 127.0.0.1",
      pauseTitle: "Pause gateway",
      pauseSub: "Stop the API listener while keeping this UI reachable",
      addSubBtn: "Sign in account",
      addProvBtn: "Add API provider",
      providersLabel: "Configured providers & accounts",
      noProviders: "No AI accounts or API providers added yet",
      enabled: "On",
      disabled: "Off",
      enable: "Enable",
      disable: "Disable",
      test: "Test",
      delete: "Delete",
      testing: "Testing…",
      testOk: "OK",
      testFail: "Failed",
      confirmDelete: "Delete {name}?",
      subSheetTitle: "Sign in subscription account",
      importJSON: "Import account JSON",
      openBrowser: "Open browser",
      copyLink: "Copy link",
      copyCode: "Copy code",
      waitingAuth: "Waiting for authorization…",
      pasteCallback: "If redirect fails, paste the callback URL or code",
      submitCallback: "Submit",
      cancelSignIn: "Cancel",
      signInDone: "Signed in",
      claudeTokenHint: "Paste the OAuth token from `claude setup-token`",
      tokenPlaceholder: "sk-ant-oat01-...",
      save: "Save",
      importAgentLabel: "Account type",
      importPlaceholder: "Paste account JSON content",
      importBtn: "Import",
      provSheetTitle: "Add API provider",
      searchPreset: "Search presets…",
      customTab: "Custom",
      presetTab: "Presets",
      provName: "Name",
      provKey: "API key",
      provProto: "Protocol",
      provBaseURL: "Base URL",
      provModels: "Models (optional, comma-separated)",
      keysLabel: "Gateway keys",
      addKey: "New key",
      keyNamePlaceholder: "Label, e.g. Laptop / Tablet",
      keyCustomPlaceholder: "Custom secret (optional)",
      noKeys: "No gateway keys yet",
      reveal: "Show",
      hide: "Hide",
      rotate: "Rotate",
      confirmRotate: "Rotate this key? The old secret stops working immediately.",
      confirmRemoveKey: "Delete this key?",
      clientRef: "Client setup",
      modelsSub: "Models",
      callsSub: "Requests",
      logsSub: "Logs",
      searchModel: "Filter models…",
      noModels: "No models yet. Add an AI account or provider first.",
      noCalls: "No recent requests",
      noLogs: "No logs yet",
      copyId: "Copy ID",
      saved: "Saved",
      deleted: "Deleted",
      switched: "Updated",
      loadFail: "Load failed",
      svcStarted: "Service started",
      svcStopped: "Service stopped",
      svcRestarted: "Service restarted",
      actionFail: "Action failed",
      allModels: "All",
      accountsCount: "{n} accounts",
      modelsCount: "{n} models",
      keysCount: "{n} keys",
      activeTag: "Active",
      lapsedTag: "Relogin",
      switchActive: "Use",
      forget: "Remove",
      authWaitingUrl: "Preparing auth link…",
      copiedKey: "Key copied",
      createdKey: "Key created & copied",
      rotatedKey: "Key rotated & copied"
    }
  };

  let lang = localStorage.getItem("magpie.android.lang") || "zh";
  let activeTab = "gateway";
  let apiFlavor = "openai";
  let modelsSubTab = "models";
  let modelQuery = "";
  let toastTimer = null;
  let ksuInfo = null; // { running, uiAddr, token }
  let revealedKeys = {}; // id -> secret
  let pollTimer = null;
  let activeSignInId = "";
  let modelTestResults = {}; // modelId -> { busy, ok, latencyMs, reply, error }

  const state = {
    status: null,
    accounts: null,
    keys: null,
    models: null,
    calls: null,
    logs: null
  };

  function tr(key, vars) {
    let s = (I18N[lang] && I18N[lang][key]) || I18N.zh[key] || key;
    if (vars) {
      for (const k of Object.keys(vars)) {
        s = s.replaceAll("{" + k + "}", String(vars[k]));
      }
    }
    return s;
  }

  function applyStaticI18n() {
    document.documentElement.lang = lang === "zh" ? "zh-CN" : "en";
    document.getElementById("langToggle").textContent = lang === "zh" ? "EN" : "中文";
    document.querySelectorAll("[data-i18n]").forEach((node) => {
      node.textContent = tr(node.dataset.i18n);
    });
  }

  function el(tag, cls, text) {
    const node = document.createElement(tag);
    if (cls) node.className = cls;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function showToast(msg) {
    const box = document.getElementById("toast");
    box.textContent = msg;
    box.hidden = false;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { box.hidden = true; }, 2400);
  }

  async function copyText(text, okMsg) {
    const msg = okMsg || tr("copied");
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(text);
        showToast(msg);
        return true;
      }
    } catch (_) {}
    try {
      const ta = document.createElement("textarea");
      ta.value = text;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.left = "-9999px";
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand("copy");
      ta.remove();
      if (ok) {
        showToast(msg);
        return true;
      }
    } catch (_) {}
    showToast(tr("copyFail"));
    return false;
  }

  function toBase64(str) {
    const bytes = new TextEncoder().encode(str);
    let bin = "";
    for (let i = 0; i < bytes.length; i++) {
      bin += String.fromCharCode(bytes[i]);
    }
    return btoa(bin);
  }

  function shQuote(str) {
    return "'" + String(str).replace(/'/g, "'\\''") + "'";
  }

  function ksuExec(cmd) {
    return new Promise((resolve, reject) => {
      const cbName = "__magpie_ksu_" + Math.random().toString(36).slice(2);
      window[cbName] = function (errno, stdout, stderr) {
        delete window[cbName];
        resolve({ errno: Number(errno) || 0, stdout: stdout || "", stderr: stderr || "" });
      };
      try {
        window.ksu.exec(cmd, "{}", cbName);
      } catch (err) {
        delete window[cbName];
        reject(err);
      }
    });
  }

  async function ensureKSUInfo(force) {
    if (!hasKSU) return null;
    if (ksuInfo && !force) return ksuInfo;
    const res = await ksuExec(CTL_BIN + " web-info");
    if (res.errno !== 0 || !res.stdout.trim()) {
      ksuInfo = { running: false, uiAddr: "127.0.0.1:3430", token: "" };
      return ksuInfo;
    }
    try {
      ksuInfo = JSON.parse(res.stdout.trim());
    } catch (_) {
      ksuInfo = { running: false, uiAddr: "127.0.0.1:3430", token: "" };
    }
    return ksuInfo;
  }

  async function api(method, path, body) {
    const upper = method.toUpperCase();
    const payload = body !== undefined && body !== null ? JSON.stringify(body) : "";
    if (hasKSU) {
      const info = await ensureKSUInfo(false);
      if (info && info.token) {
        const base = "http://" + (info.uiAddr || "127.0.0.1:3430");
        try {
          const resp = await fetch(base + path, {
            method: upper,
            headers: {
              Authorization: "Bearer " + info.token,
              "Content-Type": "application/json"
            },
            body: upper === "GET" ? undefined : payload
          });
          const data = await resp.json().catch(() => ({}));
          if (!resp.ok) {
            const httpErr = new Error(data.error || ("HTTP " + resp.status));
            httpErr.isHTTP = true;
            throw httpErr;
          }
          return data;
        } catch (err) {
          // If WebView blocks loopback fetch, fall back to root bridge CLI.
          if (!err || !err.isHTTP) {
            const b64 = payload ? toBase64(payload) : "";
            const cmd = CTL_BIN + " api " + shQuote(upper) + " " + shQuote(path) + (b64 ? " " + shQuote(b64) : "");
            const res = await ksuExec(cmd);
            if (res.errno !== 0) {
              throw new Error((res.stderr || res.stdout || tr("actionFail")).trim());
            }
            const data = JSON.parse(res.stdout.trim() || "{}");
            if (data && data.error) throw new Error(data.error);
            return data;
          }
          throw err;
        }
      }
      throw new Error(tr("stopped"));
    }

    const resp = await fetch(path, {
      method: upper,
      headers: upper === "GET" ? {} : { "Content-Type": "application/json" },
      body: upper === "GET" ? undefined : payload
    });
    if (resp.status === 401) {
      location.reload();
      throw new Error("unauthorized");
    }
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      throw new Error(data.error || ("HTTP " + resp.status));
    }
    return data;
  }

  async function openExternalURL(url) {
    if (!url) return;
    if (hasKSU) {
      const res = await ksuExec(CTL_BIN + " open-url " + shQuote(toBase64(url)));
      if (res.errno !== 0) showToast(tr("actionFail"));
      return;
    }
    window.open(url, "_blank", "noopener");
  }

  async function serviceControl(action) {
    if (!hasKSU) return;
    const res = await ksuExec(CTL_BIN + " " + shQuote(action));
    if (res.errno !== 0) {
      showToast((res.stderr || res.stdout || tr("actionFail")).trim());
      return;
    }
    ksuInfo = null;
    if (action === "start") showToast(tr("svcStarted"));
    if (action === "stop") showToast(tr("svcStopped"));
    if (action === "restart") showToast(tr("svcRestarted"));
    await refreshAll();
  }

  function formatBytes(n) {
    if (!n || n <= 0) return "-";
    return (n / (1024 * 1024)).toFixed(1) + " MB";
  }

  function formatUptime(sec) {
    if (!sec || sec < 0) return "-";
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = Math.floor(sec % 60);
    if (h > 0) return h + "h " + m + "m";
    if (m > 0) return m + "m " + s + "s";
    return s + "s";
  }

  function flavorBase(url, flavor) {
    const clean = String(url || "").replace(/\/+$/, "");
    if (flavor === "openai") return clean + "/v1";
    return clean;
  }

  function endpointKindLabel(kind) {
    switch (kind) {
      case "hotspot": return tr("hotspotAddr");
      case "usb_tether": return tr("usbAddr");
      case "wifi": return tr("wifiAddr");
      case "tailscale": return tr("tailscaleAddr");
      default: return tr("otherAddr");
    }
  }

  function makeSwitch(checked, disabled, onChange) {
    const wrap = el("label", "switch");
    const input = document.createElement("input");
    input.type = "checkbox";
    input.checked = !!checked;
    input.disabled = !!disabled;
    input.addEventListener("change", () => onChange(input.checked, input));
    wrap.append(input, el("span", "slider"));
    return wrap;
  }

  function makeCodeRow(label, value, copyMsg) {
    const row = el("div", "row");
    const main = el("div", "row-main");
    main.append(el("div", "row-sub", label));
    const box = el("div", "code-box");
    const code = el("code", "", value);
    const btn = el("button", "btn-sm", tr("copy"));
    btn.type = "button";
    btn.addEventListener("click", () => copyText(value, copyMsg));
    box.append(code, btn);
    main.append(box);
    row.append(main);
    return row;
  }

  function updateTopStatus() {
    const dot = document.getElementById("topDot");
    dot.className = "status-dot";
    const st = state.status;
    if (!st) return;
    if (st.running) dot.classList.add("ok");
    else if (st.paused) dot.classList.add("warn");
    else dot.classList.add("err");
  }

  function renderGatewayTab() {
    const root = document.getElementById("tab-gateway");
    root.replaceChildren();
    const st = state.status;

    if (!st) {
      const card = el("div", "card card-pad");
      card.append(el("div", "row-title", hasKSU && ksuInfo && !ksuInfo.running ? tr("stopped") : tr("loadFail")));
      if (hasKSU) {
        const grp = el("div", "btn-group");
        grp.style.marginTop = "12px";
        const startBtn = el("button", "btn-primary", tr("startSvc"));
        startBtn.type = "button";
        startBtn.addEventListener("click", () => serviceControl("start"));
        grp.append(startBtn);
        card.append(grp);
      }
      root.append(card);
      return;
    }

    // 1. Service status card
    const svcCard = el("div", "card");
    const svcHead = el("div", "row wrap");
    const svcMain = el("div", "row-main");
    const statusText = st.running ? tr("running") : (st.paused ? tr("paused") : tr("stopped"));
    const titleWrap = el("div", "row-title");
    titleWrap.style.display = "flex";
    titleWrap.style.alignItems = "center";
    titleWrap.style.gap = "8px";
    const dot = el("span", "status-dot " + (st.running ? "ok" : (st.paused ? "warn" : "err")));
    titleWrap.append(dot, el("span", "", statusText));
    svcMain.append(titleWrap);
    svcMain.append(el("div", "row-sub mono", st.listenAddr || ("127.0.0.1:" + st.port)));
    svcHead.append(svcMain);
    if (hasKSU) {
      const grp = el("div", "row-actions");
      const restartBtn = el("button", "btn-sm", tr("restartSvc"));
      restartBtn.type = "button";
      restartBtn.addEventListener("click", () => serviceControl("restart"));
      const stopBtn = el("button", "btn-sm btn-danger", tr("stopSvc"));
      stopBtn.type = "button";
      stopBtn.addEventListener("click", () => serviceControl("stop"));
      grp.append(restartBtn, stopBtn);
      svcHead.append(grp);
    }
    svcCard.append(svcHead);

    const metrics = el("div", "metrics");
    const m1 = el("div", "metric");
    m1.append(el("div", "metric-val", st.pid || "-"), el("div", "metric-lbl", tr("pid")));
    const m2 = el("div", "metric");
    m2.append(el("div", "metric-val", formatBytes(st.rssBytes)), el("div", "metric-lbl", tr("memory")));
    const m3 = el("div", "metric");
    m3.append(el("div", "metric-val", formatUptime(st.uptimeSeconds)), el("div", "metric-lbl", tr("uptime")));
    metrics.append(m1, m2, m3);
    svcCard.append(metrics);
    root.append(svcCard);

    // 2. Hotspot sharing card
    root.append(el("div", "section-label", tr("hotspotTitle")));
    const hsCard = el("div", "card");
    const hsRow = el("div", "row");
    const hsMain = el("div", "row-main");
    hsMain.append(el("div", "row-title", tr("hotspotTitle")), el("div", "row-sub", tr("hotspotSub")));
    hsRow.append(hsMain, makeSwitch(st.lan, false, async (checked, input) => {
      input.disabled = true;
      try {
        state.status = await api("POST", "/api/android/hotspot", { on: checked });
        updateTopStatus();
        renderGatewayTab();
        showToast(tr("switched"));
      } catch (e) {
        input.checked = !checked;
        showToast(e.message || tr("actionFail"));
      } finally {
        input.disabled = false;
      }
    }));
    hsCard.append(hsRow);

    const onlyRow = el("div", "row");
    const onlyMain = el("div", "row-main");
    onlyMain.append(el("div", "row-title", tr("hotspotOnlyTitle")), el("div", "row-sub", tr("hotspotOnlySub")));
    onlyRow.append(onlyMain, makeSwitch(st.hotspotOnly, false, async (checked, input) => {
      input.disabled = true;
      try {
        state.status = await api("POST", "/api/android/hotspot", { hotspotOnly: checked });
        renderGatewayTab();
        showToast(tr("switched"));
      } catch (e) {
        input.checked = !checked;
        showToast(e.message || tr("actionFail"));
      } finally {
        input.disabled = false;
      }
    }));
    hsCard.append(onlyRow);

    const fwRow = el("div", "row");
    const fwMain = el("div", "row-main");
    const fw = st.firewall || {};
    let fwLabel = tr("firewallUnavailable");
    let fwTagCls = "tag";
    if (fw.available) {
      if (fw.active) {
        fwLabel = tr("firewallActive") + " (" + (fw.mode || "on") + ")";
        fwTagCls = "tag ok";
      } else {
        fwLabel = tr("firewallOff");
      }
    }
    fwMain.append(el("span", fwTagCls, fwLabel));
    if (fw.error) fwMain.append(el("div", "row-sub", fw.error));
    const clients = Array.isArray(st.hotspotClients) ? st.hotspotClients : [];
    const cliLine = el("div", "row-sub");
    cliLine.textContent = clients.length > 0
      ? tr("hotspotClients") + ": " + clients.map((c) => c.ip + " (" + c.interface + ")").join(", ")
      : tr("noClients");
    fwMain.append(cliLine);
    fwRow.append(fwMain);
    hsCard.append(fwRow);
    root.append(hsCard);

    // 3. API endpoints card
    root.append(el("div", "section-label", tr("apiAddrs")));
    const epCard = el("div", "card");
    const segWrap = el("div", "card-pad");
    const seg = el("div", "seg");
    [
      ["openai", "OpenAI"],
      ["anthropic", "Anthropic"],
      ["gemini", "Gemini"]
    ].forEach(([val, lbl]) => {
      const b = el("button", apiFlavor === val ? "active" : "", lbl);
      b.type = "button";
      b.addEventListener("click", () => {
        apiFlavor = val;
        renderGatewayTab();
      });
      seg.append(b);
    });
    segWrap.append(seg);
    epCard.append(segWrap);

    epCard.append(makeCodeRow(tr("localAddr"), flavorBase(st.localURL, apiFlavor)));
    if (st.lan) {
      const eps = Array.isArray(st.endpoints) ? st.endpoints : [];
      if (eps.length === 0) {
        epCard.append(el("div", "empty", tr("noHotspotAddr")));
      } else {
        eps.forEach((ep) => {
          epCard.append(makeCodeRow(endpointKindLabel(ep.kind) + " · " + ep.interface, flavorBase(ep.url, apiFlavor)));
        });
      }
    }

    const keyRow = el("div", "row");
    const keyMain = el("div", "row-main");
    keyMain.append(el("div", "row-sub", tr("defaultKey")));
    if (st.hasGatewayKey) {
      const box = el("div", "code-box");
      box.append(el("code", "", st.defaultKeyMasked));
      const copyBtn = el("button", "btn-sm", tr("copy"));
      copyBtn.type = "button";
      copyBtn.addEventListener("click", async () => {
        try {
          const data = await api("GET", "/api/android/keys");
          const keys = data.keys || [];
          const pick = keys.find((k) => !k.off && k.lan) || keys.find((k) => !k.off);
          if (!pick) return;
          const res = await api("POST", "/api/android/keys/copy", { key: pick.id });
          if (res.secret) await copyText(res.secret, tr("copiedKey"));
        } catch (e) {
          showToast(e.message || tr("actionFail"));
        }
      });
      box.append(copyBtn);
      keyMain.append(box);
    } else {
      keyMain.append(el("div", "row-sub", tr("noKeyYet")));
    }
    keyRow.append(keyMain);
    epCard.append(keyRow);
    root.append(epCard);

    // 4. Compact settings card
    root.append(el("div", "section-label", tr("settingsLabel")));
    const setCard = el("div", "card");

    const portRow = el("div", "row wrap");
    const portMain = el("div", "row-main");
    portMain.append(el("div", "row-title", tr("portLabel")));
    const portCtrl = el("div", "port-row");
    const portInput = document.createElement("input");
    portInput.type = "number";
    portInput.min = "1024";
    portInput.max = "65535";
    portInput.value = String(st.port || 3425);
    const savePortBtn = el("button", "", tr("savePort"));
    savePortBtn.type = "button";
    savePortBtn.addEventListener("click", async () => {
      const p = Number(portInput.value);
      if (!Number.isInteger(p) || p < 1024 || p > 65535) {
        showToast("1024-65535");
        return;
      }
      savePortBtn.disabled = true;
      try {
        state.status = await api("POST", "/api/android/hotspot", { port: p });
        renderGatewayTab();
        showToast(tr("saved"));
      } catch (e) {
        showToast(e.message || tr("actionFail"));
      } finally {
        savePortBtn.disabled = false;
      }
    });
    portCtrl.append(portInput, savePortBtn);
    portRow.append(portMain, portCtrl);
    setCard.append(portRow);

    const lkRow = el("div", "row");
    const lkMain = el("div", "row-main");
    lkMain.append(el("div", "row-title", tr("localKeyTitle")), el("div", "row-sub", tr("localKeySub")));
    lkRow.append(lkMain, makeSwitch(st.localKey, false, async (checked, input) => {
      input.disabled = true;
      try {
        state.status = await api("POST", "/api/android/hotspot", { localKey: checked });
        showToast(tr("switched"));
      } catch (e) {
        input.checked = !checked;
        showToast(e.message || tr("actionFail"));
      } finally {
        input.disabled = false;
      }
    }));
    setCard.append(lkRow);

    const pauseRow = el("div", "row");
    const pauseMain = el("div", "row-main");
    pauseMain.append(el("div", "row-title", tr("pauseTitle")), el("div", "row-sub", tr("pauseSub")));
    pauseRow.append(pauseMain, makeSwitch(st.paused, false, async (checked, input) => {
      input.disabled = true;
      try {
        state.status = await api("POST", "/api/android/gateway/pause", { paused: checked });
        updateTopStatus();
        renderGatewayTab();
        showToast(tr("switched"));
      } catch (e) {
        input.checked = !checked;
        showToast(e.message || tr("actionFail"));
      } finally {
        input.disabled = false;
      }
    }));
    setCard.append(pauseRow);

    root.append(setCard);
  }

  function renderAccountsTab() {
    const root = document.getElementById("tab-accounts");
    root.replaceChildren();

    const btnBar = el("div", "btn-group");
    const addSub = el("button", "btn-primary", "+ " + tr("addSubBtn"));
    addSub.style.flex = "1";
    addSub.type = "button";
    addSub.addEventListener("click", openSignInModal);
    const addProv = el("button", "", "+ " + tr("addProvBtn"));
    addProv.style.flex = "1";
    addProv.type = "button";
    addProv.addEventListener("click", openProviderModal);
    btnBar.append(addSub, addProv);
    root.append(btnBar);

    root.append(el("div", "section-label", tr("providersLabel")));
    const listCard = el("div", "card");
    const data = state.accounts;
    const provs = (data && data.providers) || [];
    if (provs.length === 0) {
      listCard.append(el("div", "empty", tr("noProviders")));
      root.append(listCard);
      return;
    }

    provs.forEach((p) => {
      const row = el("div", "row wrap");
      const main = el("div", "row-main");
      const title = el("div", "row-title");
      title.append(el("span", "", p.name + " "));
      title.append(el("span", "tag " + (p.off ? "" : "ok"), p.off ? tr("disabled") : tr("enabled")));
      main.append(title);

      const meta = [];
      if (p.kind === "subscription") meta.push(p.agent || "oauth");
      if (p.keyMasked) meta.push(p.keyMasked);
      meta.push(tr("modelsCount", { n: p.modelsCount || 0 }));
      main.append(el("div", "row-sub mono", meta.join(" · ")));

      const acts = el("div", "row-actions");
      const toggleBtn = el("button", "btn-sm", p.off ? tr("enable") : tr("disable"));
      toggleBtn.type = "button";
      toggleBtn.addEventListener("click", async () => {
        try {
          await api("POST", "/api/android/provider/toggle", { id: p.id, disabled: !p.off });
          await loadAccounts();
          showToast(tr("switched"));
        } catch (e) {
          showToast(e.message || tr("actionFail"));
        }
      });
      const testBtn = el("button", "btn-sm", tr("test"));
      testBtn.type = "button";
      testBtn.addEventListener("click", async () => {
        testBtn.disabled = true;
        testBtn.textContent = tr("testing");
        try {
          const res = await api("POST", "/api/android/provider/test", { id: p.id });
          const rs = res.results || [];
          const ok = rs.some((x) => x.ok);
          const firstErr = rs.find((x) => !x.ok && x.error);
          showToast(ok ? tr("testOk") : (tr("testFail") + (firstErr ? ": " + firstErr.error : "")));
        } catch (e) {
          showToast(e.message || tr("testFail"));
        } finally {
          testBtn.disabled = false;
          testBtn.textContent = tr("test");
        }
      });
      const delBtn = el("button", "btn-sm btn-danger", tr("delete"));
      delBtn.type = "button";
      delBtn.addEventListener("click", async () => {
        if (!confirm(tr("confirmDelete", { name: p.name }))) return;
        try {
          await api("POST", "/api/android/provider/delete", { id: p.id });
          await loadAccounts();
          showToast(tr("deleted"));
        } catch (e) {
          showToast(e.message || tr("actionFail"));
        }
      });
      acts.append(toggleBtn, testBtn, delBtn);
      row.append(main, acts);
      listCard.append(row);

      if (Array.isArray(p.accounts) && p.accounts.length > 0) {
        p.accounts.forEach((acc) => {
          const ar = el("div", "row");
          ar.style.paddingLeft = "26px";
          const am = el("div", "row-main");
          const at = el("div", "row-title");
          at.append(el("span", "mono", acc.user + " "));
          if (acc.plan) at.append(el("span", "tag", acc.plan));
          if (acc.active) at.append(el("span", "tag ok", tr("activeTag")));
          if (acc.lapsed) at.append(el("span", "tag err", tr("lapsedTag")));
          am.append(at);
          if (acc.lapsed) am.append(el("div", "row-sub", acc.lapsed));
          const aa = el("div", "row-actions");
          if (p.agent) {
            const onBtn = el("button", "btn-sm", acc.on ? tr("disable") : tr("enable"));
            onBtn.type = "button";
            onBtn.addEventListener("click", async () => {
              try {
                await api("POST", "/api/android/account/action", {
                  action: acc.on ? "off" : "on",
                  agent: p.agent,
                  user: acc.user
                });
                await loadAccounts();
              } catch (e) {
                showToast(e.message || tr("actionFail"));
              }
            });
            const rmBtn = el("button", "btn-sm btn-danger", tr("forget"));
            rmBtn.type = "button";
            rmBtn.addEventListener("click", async () => {
              if (!confirm(tr("confirmDelete", { name: acc.user }))) return;
              try {
                await api("POST", "/api/android/account/action", {
                  action: "forget",
                  agent: p.agent,
                  user: acc.user
                });
                await loadAccounts();
              } catch (e) {
                showToast(e.message || tr("actionFail"));
              }
            });
            aa.append(onBtn, rmBtn);
          }
          ar.append(am, aa);
          listCard.append(ar);
        });
      }
    });
    root.append(listCard);
  }

  function renderKeysTab() {
    const root = document.getElementById("tab-keys");
    root.replaceChildren();

    const addCard = el("div", "card card-pad");
    const nameField = el("div", "field");
    nameField.append(el("label", "", tr("addKey")));
    const nameInput = document.createElement("input");
    nameInput.type = "text";
    nameInput.placeholder = tr("keyNamePlaceholder");
    nameField.append(nameInput);

    const secretField = el("div", "field");
    const secretInput = document.createElement("input");
    secretInput.type = "text";
    secretInput.placeholder = tr("keyCustomPlaceholder");
    secretField.append(secretInput);

    const addBtn = el("button", "btn-primary btn-block", tr("addKey"));
    addBtn.type = "button";
    addBtn.addEventListener("click", async () => {
      const name = nameInput.value.trim();
      if (!name) {
        nameInput.focus();
        return;
      }
      addBtn.disabled = true;
      try {
        const res = await api("POST", "/api/android/keys/add", {
          name,
          secret: secretInput.value.trim()
        });
        state.keys = res;
        nameInput.value = "";
        secretInput.value = "";
        if (res.secret) {
          const added = (res.keys || []).find((k) => k.name === name);
          if (added) revealedKeys[added.id] = res.secret;
          await copyText(res.secret, tr("createdKey"));
        }
        renderKeysTab();
        loadStatus();
      } catch (e) {
        showToast(e.message || tr("actionFail"));
      } finally {
        addBtn.disabled = false;
      }
    });
    addCard.append(nameField, secretField, addBtn);
    root.append(addCard);

    root.append(el("div", "section-label", tr("keysLabel")));
    const listCard = el("div", "card");
    const keys = (state.keys && state.keys.keys) || [];
    if (keys.length === 0) {
      listCard.append(el("div", "empty", tr("noKeys")));
    } else {
      keys.forEach((k) => {
        const row = el("div", "row key-row");
        const main = el("div", "row-main");
        const title = el("div", "row-title");
        title.append(el("span", "", k.name + " "));
        if (k.lan) title.append(el("span", "tag", "LAN"));
        title.append(el("span", "tag " + (k.off ? "" : "ok"), k.off ? tr("disabled") : tr("enabled")));
        main.append(title);
        const shownVal = revealedKeys[k.id] || k.masked || "";
        main.append(el("div", "row-sub mono", shownVal));

        const acts = el("div", "row-actions");
        const copyBtn = el("button", "btn-sm", tr("copy"));
        copyBtn.type = "button";
        copyBtn.addEventListener("click", async () => {
          try {
            const res = await api("POST", "/api/android/keys/copy", { key: k.id });
            if (res.secret) {
              revealedKeys[k.id] = res.secret;
              await copyText(res.secret, tr("copiedKey"));
            }
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          }
        });
        const revBtn = el("button", "btn-sm", revealedKeys[k.id] ? tr("hide") : tr("reveal"));
        revBtn.type = "button";
        revBtn.addEventListener("click", async () => {
          if (revealedKeys[k.id]) {
            delete revealedKeys[k.id];
            renderKeysTab();
            return;
          }
          try {
            const res = await api("POST", "/api/android/keys/copy", { key: k.id });
            if (res.secret) {
              revealedKeys[k.id] = res.secret;
              renderKeysTab();
            }
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          }
        });
        const togBtn = el("button", "btn-sm", k.off ? tr("enable") : tr("disable"));
        togBtn.type = "button";
        togBtn.addEventListener("click", async () => {
          try {
            state.keys = await api("POST", "/api/android/keys/" + (k.off ? "on" : "off"), { key: k.id });
            renderKeysTab();
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          }
        });
        const rotBtn = el("button", "btn-sm", tr("rotate"));
        rotBtn.type = "button";
        rotBtn.addEventListener("click", async () => {
          if (!confirm(tr("confirmRotate"))) return;
          try {
            const res = await api("POST", "/api/android/keys/rotate", { key: k.id });
            state.keys = res;
            if (res.secret) {
              revealedKeys[k.id] = res.secret;
              await copyText(res.secret, tr("rotatedKey"));
            }
            renderKeysTab();
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          }
        });
        const rmBtn = el("button", "btn-sm btn-danger", tr("delete"));
        rmBtn.type = "button";
        rmBtn.addEventListener("click", async () => {
          if (!confirm(tr("confirmRemoveKey"))) return;
          try {
            state.keys = await api("POST", "/api/android/keys/remove", { key: k.id });
            delete revealedKeys[k.id];
            renderKeysTab();
            loadStatus();
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          }
        });
        acts.append(copyBtn, revBtn, togBtn, rotBtn, rmBtn);
        row.append(main, acts);
        listCard.append(row);
      });
    }
    root.append(listCard);

    // Client setup reference table
    const port = (state.status && state.status.port) || 3425;
    const baseHost = (state.status && state.status.lan && state.status.endpoints && state.status.endpoints[0])
      ? state.status.endpoints[0].url
      : ("http://127.0.0.1:" + port);
    root.append(el("div", "section-label", tr("clientRef")));
    const refCard = el("div", "card");
    const table = el("table", "ref-table");
    const rows = [
      ["OpenAI", baseHost + "/v1", "Authorization: Bearer <key>"],
      ["Anthropic", baseHost, "x-api-key: <key>"],
      ["Gemini", baseHost, "x-goog-api-key: <key>"]
    ];
    rows.forEach(([proto, url, hdr]) => {
      const trEl = document.createElement("tr");
      trEl.append(el("th", "", proto));
      const td = document.createElement("td");
      td.append(el("div", "mono", url), el("div", "row-sub mono", hdr));
      trEl.append(td);
      table.append(trEl);
    });
    refCard.append(table);
    root.append(refCard);
  }

  function renderModelsTab() {
    const root = document.getElementById("tab-models");
    root.replaceChildren();

    const seg = el("div", "seg");
    [
      ["models", tr("modelsSub")],
      ["calls", tr("callsSub")],
      ["logs", tr("logsSub")]
    ].forEach(([val, lbl]) => {
      const b = el("button", modelsSubTab === val ? "active" : "", lbl);
      b.type = "button";
      b.addEventListener("click", async () => {
        modelsSubTab = val;
        if (val === "models") await loadModels();
        if (val === "calls") await loadCalls();
        if (val === "logs") await loadLogs();
        renderModelsTab();
      });
      seg.append(b);
    });
    root.append(seg);

    if (modelsSubTab === "models") {
      const search = document.createElement("input");
      search.type = "search";
      search.placeholder = tr("searchModel");
      search.value = modelQuery;
      search.addEventListener("input", () => {
        modelQuery = search.value;
        renderModelsList(listCard);
      });
      root.append(search);
      const listCard = el("div", "card");
      renderModelsList(listCard);
      root.append(listCard);
      return;
    }

    if (modelsSubTab === "calls") {
      const card = el("div", "card");
      const calls = (state.calls && state.calls.calls) || [];
      if (calls.length === 0) {
        card.append(el("div", "empty", tr("noCalls")));
      } else {
        calls.forEach((c) => {
          const row = el("div", "row wrap");
          const main = el("div", "row-main");
          const title = el("div", "row-title mono", c.model || "-");
          const ok = c.status >= 200 && c.status < 300;
          const meta = [
            c.time ? c.time.slice(11, 19) : "",
            c.provider || "",
            c.durationMs + "ms",
            (c.inputTokens || 0) + "/" + (c.outputTokens || 0) + " tok"
          ].filter(Boolean).join(" · ");
          main.append(title, el("div", "row-sub", meta));
          if (c.error) main.append(el("div", "row-sub", c.error));
          row.append(main, el("span", "tag " + (ok ? "ok" : "err"), String(c.status || "-")));
          card.append(row);
        });
      }
      root.append(card);
      return;
    }

    const logCard = el("div", "card");
    const lines = (state.logs && state.logs.lines) || [];
    if (lines.length === 0) {
      logCard.append(el("div", "empty", tr("noLogs")));
    } else {
      logCard.append(el("pre", "log-pre", lines.join("\n")));
    }
    root.append(logCard);
  }

  function renderModelsList(card) {
    card.replaceChildren();
    const all = (state.models && state.models.models) || [];
    const q = modelQuery.trim().toLowerCase();
    const filtered = q
      ? all.filter((m) => (m.id + " " + (m.name || "") + " " + (m.providerName || "")).toLowerCase().includes(q))
      : all;
    if (filtered.length === 0) {
      card.append(el("div", "empty", tr("noModels")));
      return;
    }
    filtered.slice(0, 150).forEach((m) => {
      const row = el("div", "row wrap");
      const main = el("div", "row-main");
      main.append(el("div", "row-title mono", m.id));
      main.append(el("div", "row-sub", m.providerName || m.provider || ""));
      const res = modelTestResults[m.id];
      if (res && !res.busy) {
        const line = el("div", "row-sub", res.ok
          ? (tr("testOk") + " · " + res.latencyMs + "ms" + (res.reply ? " · " + res.reply : ""))
          : (tr("testFail") + " · " + (res.error || res.status || "")));
        line.style.color = res.ok ? "var(--ok)" : "var(--err)";
        main.append(line);
      }
      const acts = el("div", "row-actions");
      const copyBtn = el("button", "btn-sm", tr("copyId"));
      copyBtn.type = "button";
      copyBtn.addEventListener("click", () => copyText(m.id));
      const testBtn = el("button", "btn-sm", res && res.busy ? tr("testing") : tr("test"));
      testBtn.type = "button";
      testBtn.disabled = !!(res && res.busy);
      testBtn.addEventListener("click", async () => {
        modelTestResults[m.id] = { busy: true };
        renderModelsList(card);
        try {
          const out = await api("POST", "/api/android/models/test", { model: m.id });
          modelTestResults[m.id] = out;
        } catch (e) {
          modelTestResults[m.id] = { ok: false, error: e.message || tr("testFail") };
        }
        renderModelsList(card);
      });
      acts.append(copyBtn, testBtn);
      row.append(main, acts);
      card.append(row);
    });
  }

  function openModal(title, builder) {
    stopPolling();
    document.getElementById("modalTitle").textContent = title;
    const body = document.getElementById("modalBody");
    body.replaceChildren();
    builder(body);
    document.getElementById("modalBackdrop").hidden = false;
  }

  function closeModal() {
    stopPolling();
    activeSignInId = "";
    document.getElementById("modalBackdrop").hidden = true;
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer);
      pollTimer = null;
    }
  }

  function openSignInModal() {
    openModal(tr("subSheetTitle"), (body) => {
      const subs = (state.accounts && state.accounts.subscriptions) || [];
      const list = el("div", "sub-list");
      const flowBox = el("div");

      subs.forEach((sub) => {
        const b = el("button", "btn-block", sub.name);
        b.type = "button";
        b.style.textAlign = "left";
        b.addEventListener("click", async () => {
          stopPolling();
          flowBox.replaceChildren();
          if (sub.method === "token") {
            const box = el("div", "oauth-box");
            box.append(el("div", "row-sub", tr("claudeTokenHint")));
            const f = el("div", "field");
            f.style.marginTop = "8px";
            const input = document.createElement("input");
            input.type = "password";
            input.placeholder = tr("tokenPlaceholder");
            f.append(input);
            const saveBtn = el("button", "btn-primary btn-block", tr("save"));
            saveBtn.type = "button";
            saveBtn.addEventListener("click", async () => {
              const token = input.value.trim();
              if (!token) return;
              saveBtn.disabled = true;
              try {
                await api("POST", "/api/android/signin/claude-token", { token });
                showToast(tr("signInDone"));
                await loadAccounts();
                closeModal();
              } catch (e) {
                showToast(e.message || tr("actionFail"));
              } finally {
                saveBtn.disabled = false;
              }
            });
            box.append(f, saveBtn);
            flowBox.append(box);
            return;
          }

          const box = el("div", "oauth-box");
          box.append(el("div", "row-sub", tr("authWaitingUrl")));
          flowBox.append(box);
          try {
            const st = await api("POST", "/api/android/signin/start", {
              agent: sub.agent,
              site: sub.site || "",
              linkOnly: true
            });
            activeSignInId = st.id;
            renderSignInFlow(box, st);
            pollTimer = setInterval(async () => {
              if (!activeSignInId) return;
              try {
                const cur = await api("GET", "/api/android/signin/" + encodeURIComponent(activeSignInId));
                renderSignInFlow(box, cur);
                if (cur.state === "done") {
                  stopPolling();
                  activeSignInId = "";
                  showToast(tr("signInDone") + (cur.user ? ": " + cur.user : ""));
                  await loadAccounts();
                  closeModal();
                } else if (cur.state === "failed" || cur.state === "canceled") {
                  stopPolling();
                  activeSignInId = "";
                }
              } catch (_) {}
            }, 2000);
          } catch (e) {
            box.replaceChildren(el("div", "row-sub", e.message || tr("actionFail")));
          }
        });
        list.append(b);
      });

      const importBtn = el("button", "btn-block", tr("importJSON"));
      importBtn.type = "button";
      importBtn.style.textAlign = "left";
      importBtn.addEventListener("click", () => {
        stopPolling();
        flowBox.replaceChildren();
        const box = el("div", "oauth-box");
        const af = el("div", "field");
        af.append(el("label", "", tr("importAgentLabel")));
        const sel = document.createElement("select");
        [["codex", "ChatGPT / Codex"], ["claude", "Claude"], ["gemini", "Gemini CLI"]].forEach(([v, l]) => {
          const opt = document.createElement("option");
          opt.value = v;
          opt.textContent = l;
          sel.append(opt);
        });
        af.append(sel);
        const jf = el("div", "field");
        const ta = document.createElement("textarea");
        ta.placeholder = tr("importPlaceholder");
        jf.append(ta);
        const go = el("button", "btn-primary btn-block", tr("importBtn"));
        go.type = "button";
        go.addEventListener("click", async () => {
          const raw = ta.value.trim();
          if (!raw) return;
          go.disabled = true;
          try {
            await api("POST", "/api/android/signin/import", {
              agent: sel.value,
              files: [raw]
            });
            showToast(tr("saved"));
            await loadAccounts();
            closeModal();
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          } finally {
            go.disabled = false;
          }
        });
        box.append(af, jf, go);
        flowBox.append(box);
      });
      list.append(importBtn);

      body.append(list, flowBox);
    });
  }

  function renderSignInFlow(box, st) {
    box.replaceChildren();
    if (st.state === "failed") {
      box.append(el("div", "row-title", tr("testFail")), el("div", "row-sub", st.error || ""));
      return;
    }
    if (st.state === "canceled") {
      box.append(el("div", "row-sub", tr("cancelSignIn")));
      return;
    }
    if (st.instructions) {
      box.append(el("div", "row-sub", st.instructions));
    }
    if (st.code) {
      box.append(el("div", "device-code", st.code));
      const cbtn = el("button", "btn-block", tr("copyCode"));
      cbtn.type = "button";
      cbtn.style.marginBottom = "8px";
      cbtn.addEventListener("click", () => copyText(st.code));
      box.append(cbtn);
    }
    if (st.url) {
      const grp = el("div", "btn-group");
      grp.style.marginBottom = "8px";
      const openBtn = el("button", "btn-primary", tr("openBrowser"));
      openBtn.type = "button";
      openBtn.style.flex = "1";
      openBtn.addEventListener("click", () => openExternalURL(st.url));
      const copyBtn = el("button", "", tr("copyLink"));
      copyBtn.type = "button";
      copyBtn.addEventListener("click", () => copyText(st.url));
      grp.append(openBtn, copyBtn);
      box.append(grp);
    }
    box.append(el("div", "row-sub", tr("waitingAuth")));
    if (st.pasteCallback || st.pasteCode) {
      const f = el("div", "field");
      f.style.marginTop = "10px";
      f.append(el("label", "", tr("pasteCallback")));
      const inp = document.createElement("input");
      inp.type = "text";
      inp.placeholder = "http://localhost:.../callback?code=...";
      f.append(inp);
      const subBtn = el("button", "btn-primary btn-block", tr("submitCallback"));
      subBtn.type = "button";
      subBtn.style.marginTop = "6px";
      subBtn.addEventListener("click", async () => {
        const val = inp.value.trim();
        if (!val) return;
        try {
          await api("POST", "/api/android/signin/" + encodeURIComponent(st.id) + "/callback", { url: val });
          showToast(tr("switched"));
        } catch (e) {
          showToast(e.message || tr("actionFail"));
        }
      });
      box.append(f, subBtn);
    }
    const cancelBtn = el("button", "btn-danger btn-block", tr("cancelSignIn"));
    cancelBtn.type = "button";
    cancelBtn.style.marginTop = "8px";
    cancelBtn.addEventListener("click", async () => {
      try {
        await api("POST", "/api/android/signin/" + encodeURIComponent(st.id) + "/cancel", {});
      } catch (_) {}
      stopPolling();
      activeSignInId = "";
      closeModal();
    });
    box.append(cancelBtn);
  }

  function openProviderModal() {
    openModal(tr("provSheetTitle"), (body) => {
      let mode = "preset";
      let selectedPreset = null;
      let query = "";

      const seg = el("div", "seg");
      seg.style.marginBottom = "12px";
      const content = el("div");

      function draw() {
        seg.replaceChildren();
        [["preset", tr("presetTab")], ["custom", tr("customTab")]].forEach(([m, lbl]) => {
          const b = el("button", mode === m ? "active" : "", lbl);
          b.type = "button";
          b.addEventListener("click", () => {
            mode = m;
            selectedPreset = null;
            draw();
          });
          seg.append(b);
        });
        content.replaceChildren();

        if (mode === "preset" && !selectedPreset) {
          const search = document.createElement("input");
          search.type = "search";
          search.placeholder = tr("searchPreset");
          search.value = query;
          search.style.marginBottom = "8px";
          const list = el("div", "preset-grid");
          function fillPresets() {
            list.replaceChildren();
            const all = (state.accounts && state.accounts.presets) || [];
            const q = query.trim().toLowerCase();
            const filtered = q
              ? all.filter((p) => (p.name + " " + p.id).toLowerCase().includes(q))
              : all;
            filtered.slice(0, 60).forEach((p) => {
              const item = el("button", "preset-item");
              item.type = "button";
              item.append(el("span", "", p.name), el("span", "row-sub mono", p.id));
              item.addEventListener("click", () => {
                selectedPreset = p;
                draw();
              });
              list.append(item);
            });
          }
          search.addEventListener("input", () => {
            query = search.value;
            fillPresets();
          });
          fillPresets();
          content.append(search, list);
          return;
        }

        const form = el("div");
        if (selectedPreset) {
          form.append(el("div", "row-title", selectedPreset.name));
          const sub = el("div", "row-sub mono", selectedPreset.chat || selectedPreset.anthropic || selectedPreset.responses || selectedPreset.id);
          sub.style.marginBottom = "12px";
          form.append(sub);
        }

        const nameF = el("div", "field");
        nameF.append(el("label", "", tr("provName")));
        const nameI = document.createElement("input");
        nameI.type = "text";
        nameI.value = selectedPreset ? selectedPreset.name : "";
        nameF.append(nameI);

        const protoF = el("div", "field");
        const protoS = document.createElement("select");
        if (!selectedPreset) {
          protoF.append(el("label", "", tr("provProto")));
          [["chat", "OpenAI Chat (/v1)"], ["responses", "OpenAI Responses (/v1)"], ["anthropic", "Anthropic Messages"], ["gemini", "Gemini (v1beta)"]].forEach(([v, l]) => {
            const o = document.createElement("option");
            o.value = v;
            o.textContent = l;
            protoS.append(o);
          });
          protoF.append(protoS);
        }

        const urlF = el("div", "field");
        const urlI = document.createElement("input");
        urlI.type = "text";
        urlI.placeholder = "https://api.example.com/v1";
        if (!selectedPreset) {
          urlF.append(el("label", "", tr("provBaseURL")), urlI);
        }

        const keyF = el("div", "field");
        keyF.append(el("label", "", tr("provKey")));
        const keyI = document.createElement("input");
        keyI.type = "password";
        keyI.placeholder = "sk-...";
        keyF.append(keyI);

        const modF = el("div", "field");
        modF.append(el("label", "", tr("provModels")));
        const modI = document.createElement("input");
        modI.type = "text";
        modI.placeholder = "gpt-4o, deepseek-chat";
        modF.append(modI);

        const saveBtn = el("button", "btn-primary btn-block", tr("save"));
        saveBtn.type = "button";
        saveBtn.addEventListener("click", async () => {
          saveBtn.disabled = true;
          try {
            const models = modI.value.split(",").map((x) => x.trim()).filter(Boolean);
            const payload = selectedPreset
              ? { preset: selectedPreset.id, name: nameI.value.trim(), key: keyI.value.trim(), models: models.length ? models : undefined }
              : { name: nameI.value.trim(), protocol: protoS.value, baseURL: urlI.value.trim(), key: keyI.value.trim(), models: models.length ? models : undefined };
            await api("POST", "/api/android/provider/save", payload);
            showToast(tr("saved"));
            await loadAccounts();
            await loadModels();
            await loadStatus();
            closeModal();
          } catch (e) {
            showToast(e.message || tr("actionFail"));
          } finally {
            saveBtn.disabled = false;
          }
        });

        form.append(nameF);
        if (!selectedPreset) form.append(protoF, urlF);
        form.append(keyF, modF, saveBtn);
        content.append(form);
      }

      body.append(seg, content);
      draw();
    });
  }

  async function loadStatus() {
    try {
      state.status = await api("GET", "/api/android/status");
    } catch (_) {
      state.status = null;
    }
    updateTopStatus();
    if (activeTab === "gateway") renderGatewayTab();
  }

  async function loadAccounts() {
    try {
      state.accounts = await api("GET", "/api/android/accounts");
    } catch (_) {}
    if (activeTab === "accounts") renderAccountsTab();
  }

  async function loadKeys() {
    try {
      state.keys = await api("GET", "/api/android/keys");
    } catch (_) {}
    if (activeTab === "keys") renderKeysTab();
  }

  async function loadModels() {
    try {
      state.models = await api("GET", "/api/android/models");
    } catch (_) {}
    if (activeTab === "models" && modelsSubTab === "models") renderModelsTab();
  }

  async function loadCalls() {
    try {
      state.calls = await api("GET", "/api/android/calls");
    } catch (_) {}
    if (activeTab === "models" && modelsSubTab === "calls") renderModelsTab();
  }

  async function loadLogs() {
    try {
      state.logs = await api("GET", "/api/android/logs");
    } catch (_) {}
    if (activeTab === "models" && modelsSubTab === "logs") renderModelsTab();
  }

  async function refreshAll() {
    if (hasKSU) await ensureKSUInfo(true);
    await loadStatus();
    if (activeTab === "accounts") await loadAccounts();
    if (activeTab === "keys") await loadKeys();
    if (activeTab === "models") {
      if (modelsSubTab === "models") await loadModels();
      if (modelsSubTab === "calls") await loadCalls();
      if (modelsSubTab === "logs") await loadLogs();
    }
  }

  function switchTab(tab) {
    activeTab = tab;
    document.querySelectorAll(".tab-btn").forEach((b) => {
      const on = b.dataset.tab === tab;
      b.classList.toggle("active", on);
      b.setAttribute("aria-selected", on ? "true" : "false");
    });
    document.querySelectorAll(".tab-panel").forEach((p) => {
      p.classList.toggle("active", p.id === "tab-" + tab);
    });
    if (tab === "gateway") loadStatus();
    if (tab === "accounts") {
      renderAccountsTab();
      loadAccounts();
    }
    if (tab === "keys") {
      renderKeysTab();
      loadKeys();
    }
    if (tab === "models") {
      renderModelsTab();
      if (modelsSubTab === "models") loadModels();
      if (modelsSubTab === "calls") loadCalls();
      if (modelsSubTab === "logs") loadLogs();
    }
  }

  document.querySelectorAll(".tab-btn").forEach((b) => {
    b.addEventListener("click", () => switchTab(b.dataset.tab));
  });
  document.getElementById("refreshBtn").addEventListener("click", refreshAll);
  document.getElementById("langToggle").addEventListener("click", () => {
    lang = lang === "zh" ? "en" : "zh";
    localStorage.setItem("magpie.android.lang", lang);
    applyStaticI18n();
    renderGatewayTab();
    if (activeTab === "accounts") renderAccountsTab();
    if (activeTab === "keys") renderKeysTab();
    if (activeTab === "models") renderModelsTab();
  });
  document.getElementById("modalClose").addEventListener("click", closeModal);
  document.getElementById("modalBackdrop").addEventListener("click", (e) => {
    if (e.target.id === "modalBackdrop") closeModal();
  });

  applyStaticI18n();
  refreshAll();
})();
