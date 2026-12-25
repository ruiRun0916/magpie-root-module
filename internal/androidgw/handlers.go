package androidgw

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

const (
	maxJSONBody = 2 << 20
	maxLogBytes = 64 << 10
	maxLogLines = 200
)

var popularPresets = map[string]int{
	"openai":      1,
	"anthropic":   2,
	"google":      3,
	"deepseek":    4,
	"openrouter":  5,
	"zhipu":       6,
	"minimax":     7,
	"qwen":        8,
	"moonshot":    9,
	"volcengine":  10,
	"siliconflow": 11,
	"groq":        12,
	"xai":         13,
	"mistral":     14,
	"ollama":      15,
}

func (s *Server) registerAPIRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/android/health", s.handleHealth)
	mux.HandleFunc("GET /api/android/status", s.handleStatus)
	mux.HandleFunc("POST /api/android/hotspot", s.handleHotspot)
	mux.HandleFunc("POST /api/android/gateway/pause", s.handlePause)

	mux.HandleFunc("GET /api/android/accounts", s.handleAccounts)
	mux.HandleFunc("POST /api/android/signin/start", s.handleSignInStart)
	mux.HandleFunc("GET /api/android/signin/{id}", s.handleSignInStatus)
	mux.HandleFunc("POST /api/android/signin/{id}/callback", s.handleSignInCallback)
	mux.HandleFunc("POST /api/android/signin/{id}/cancel", s.handleSignInCancel)
	mux.HandleFunc("POST /api/android/signin/claude-token", s.handleClaudeToken)
	mux.HandleFunc("POST /api/android/signin/import", s.handleSignInImport)
	mux.HandleFunc("POST /api/android/account/action", s.handleAccountAction)

	mux.HandleFunc("POST /api/android/provider/save", s.handleProviderSave)
	mux.HandleFunc("POST /api/android/provider/toggle", s.handleProviderToggle)
	mux.HandleFunc("POST /api/android/provider/delete", s.handleProviderDelete)
	mux.HandleFunc("POST /api/android/provider/test", s.handleProviderTest)

	mux.HandleFunc("GET /api/android/keys", s.handleKeysList)
	mux.HandleFunc("POST /api/android/keys/{action}", s.handleKeysAction)

	mux.HandleFunc("GET /api/android/models", s.handleModels)
	mux.HandleFunc("POST /api/android/models/test", s.handleModelsTest)
	mux.HandleFunc("GET /api/android/calls", s.handleCalls)
	mux.HandleFunc("GET /api/android/logs", s.handleLogs)
}

func writeJSON(rw http.ResponseWriter, status int, v any) {
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(status)
	_ = json.NewEncoder(rw).Encode(v)
}

func writeErr(rw http.ResponseWriter, status int, msg string) {
	writeJSON(rw, status, map[string]any{"error": msg})
}

func decodeJSON(rw http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(rw, r.Body, maxJSONBody))
	if err := dec.Decode(dst); err != nil {
		writeErr(rw, http.StatusBadRequest, "请求参数解析失败: "+err.Error())
		return false
	}
	return true
}

func (s *Server) handleHealth(rw http.ResponseWriter, _ *http.Request) {
	writeJSON(rw, http.StatusOK, map[string]any{
		"ok":      true,
		"version": s.opts.Version,
	})
}

func (s *Server) buildStatus() map[string]any {
	st := settings.Load()
	port := activePort(st)
	s.mu.Lock()
	gw := s.gw
	paused := s.paused
	hotspotOnly := s.cfg.HotspotOnly
	fw := s.fw
	s.mu.Unlock()

	listenAddr := ""
	running := gw != nil
	if gw != nil {
		listenAddr = gw.Addr()
		if listenAddr == "" {
			running = false
		}
	}
	localURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	if gw != nil && gw.Addr() != "" {
		localURL = fmt.Sprintf("http://127.0.0.1:%s", gateway.Port())
	}

	keys, _ := access.List()
	defaultKeyMasked := ""
	for _, k := range keys {
		if k.Off {
			continue
		}
		if k.LAN || k.ID == st.LANKeyID {
			defaultKeyMasked = k.Masked
			break
		}
		if defaultKeyMasked == "" {
			defaultKeyMasked = k.Masked
		}
	}
	provs := provider.All()
	accountsCount := 0
	for _, p := range provs {
		if p.Account != nil {
			accountsCount += max(len(provider.Logins(p.Account.Agent)), 1)
		}
	}

	return map[string]any{
		"running":          running,
		"paused":           paused,
		"port":             port,
		"listenAddr":       listenAddr,
		"uiAddr":           s.UIAddr(),
		"lan":              st.LAN,
		"hotspotOnly":      hotspotOnly,
		"localKey":         st.LocalKey,
		"localURL":         localURL,
		"endpoints":        gateway.NetworkEndpoints(),
		"hotspotClients":   gateway.HotspotClients(),
		"firewall":         fw,
		"defaultKeyMasked": defaultKeyMasked,
		"hasGatewayKey":    defaultKeyMasked != "",
		"modelsCount":      len(provider.Catalog()),
		"providersCount":   len(provs),
		"accountsCount":    accountsCount,
		"keysCount":        len(keys),
		"pid":              os.Getpid(),
		"rssBytes":         selfRSSBytes(),
		"uptimeSeconds":    int64(time.Since(s.startedAt).Seconds()),
		"version":          s.opts.Version,
		"goos":             runtime.GOOS,
		"goarch":           runtime.GOARCH,
	}
}

func (s *Server) handleStatus(rw http.ResponseWriter, _ *http.Request) {
	writeJSON(rw, http.StatusOK, s.buildStatus())
}

func (s *Server) handleHotspot(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		On          *bool `json:"on"`
		HotspotOnly *bool `json:"hotspotOnly"`
		Port        *int  `json:"port"`
		LocalKey    *bool `json:"localKey"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	if in.Port != nil {
		if err := settings.CheckPort(*in.Port); err != nil {
			writeErr(rw, http.StatusBadRequest, err.Error())
			return
		}
		st := settings.Load()
		if st.Port != *in.Port {
			st.Port = *in.Port
			if err := settings.Save(st); err != nil {
				writeErr(rw, http.StatusInternalServerError, err.Error())
				return
			}
		}
	}
	if in.On != nil {
		if err := access.ConfigureLAN(*in.On, false); err != nil {
			writeErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if in.LocalKey != nil {
		if err := settings.SetLocalKey(*in.LocalKey); err != nil {
			writeErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if in.HotspotOnly != nil {
		s.mu.Lock()
		nextCfg := s.cfg
		nextCfg.HotspotOnly = *in.HotspotOnly
		s.mu.Unlock()
		if err := SaveConfig(nextCfg); err != nil {
			writeErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
		s.mu.Lock()
		s.cfg = nextCfg
		s.mu.Unlock()
	}

	s.syncNetworkPolicy()
	if gw := s.Gateway(); gw != nil {
		if err := gw.Relisten(); err != nil {
			writeErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(rw, http.StatusOK, s.buildStatus())
}

func (s *Server) handlePause(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Paused bool `json:"paused"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	if in.Paused {
		s.mu.Lock()
		s.paused = true
		s.mu.Unlock()
		s.stopGateway(3 * time.Second)
	} else {
		if err := s.startGateway(); err != nil {
			writeErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(rw, http.StatusOK, s.buildStatus())
}

func maskKey(k string) string {
	k = strings.TrimSpace(k)
	if k == "" {
		return ""
	}
	if len(k) <= 8 {
		return "••••"
	}
	return k[:4] + "…" + k[len(k)-4:]
}

type accountItemJSON struct {
	User   string `json:"user"`
	Plan   string `json:"plan,omitempty"`
	Active bool   `json:"active"`
	On     bool   `json:"on"`
	Lapsed string `json:"lapsed,omitempty"`
	Until  string `json:"until,omitempty"`
}

type providerItemJSON struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Preset      string            `json:"preset,omitempty"`
	Kind        string            `json:"kind"` // "subscription" | "apikey"
	Agent       string            `json:"agent,omitempty"`
	On          bool              `json:"on"`
	Off         bool              `json:"off"`
	Chat        string            `json:"chat,omitempty"`
	Responses   string            `json:"responses,omitempty"`
	Anthropic   string            `json:"anthropic,omitempty"`
	Gemini      string            `json:"gemini,omitempty"`
	BaseAPI     string            `json:"baseAPI,omitempty"`
	KeyMasked   string            `json:"keyMasked,omitempty"`
	KeyCount    int               `json:"keyCount,omitempty"`
	ModelsCount int               `json:"modelsCount"`
	Accounts    []accountItemJSON `json:"accounts,omitempty"`
}

type subscriptionOptionJSON struct {
	ID     string `json:"id"`
	Agent  string `json:"agent"`
	Site   string `json:"site,omitempty"`
	Name   string `json:"name"`
	Method string `json:"method"` // "oauth", "device", "token"
}

func (s *Server) handleAccounts(rw http.ResponseWriter, _ *http.Request) {
	cat := provider.Catalog()
	modelCount := map[string]int{}
	for _, e := range cat {
		if e.Provider != nil && e.Group == "" {
			modelCount[e.Provider.ID]++
		}
	}

	provs := provider.All()
	items := make([]providerItemJSON, 0, len(provs))
	for _, p := range provs {
		it := providerItemJSON{
			ID:          p.ID,
			Name:        cmp.Or(p.Shown(), p.Name, p.ID),
			Preset:      p.Preset,
			Kind:        "apikey",
			On:          p.On(),
			Off:         p.Off,
			Chat:        p.Chat,
			Responses:   p.Responses,
			Anthropic:   p.Anthropic,
			Gemini:      p.Gemini,
			BaseAPI:     p.BaseAPI,
			KeyMasked:   maskKey(p.Key),
			KeyCount:    len(p.KeysOn()),
			ModelsCount: modelCount[p.ID],
		}
		if p.Account != nil {
			it.Kind = "subscription"
			it.Agent = p.Account.Agent
			ls := provider.Logins(p.Account.Agent)
			for _, l := range ls {
				ai := accountItemJSON{
					User:   l.User,
					Plan:   l.Plan,
					Active: l.Active,
					On:     l.On,
					Lapsed: l.Lapsed,
				}
				if l.Until != nil {
					ai.Until = l.Until.Format(time.RFC3339)
				}
				it.Accounts = append(it.Accounts, ai)
			}
			if len(it.Accounts) == 0 && p.Account.User != "" {
				it.Accounts = append(it.Accounts, accountItemJSON{
					User:   p.Account.User,
					Plan:   p.Account.Plan,
					Active: true,
					On:     !p.Off,
				})
			}
		}
		items = append(items, it)
	}

	type presetItem struct {
		provider.PresetDef
		Popular bool `json:"popular,omitempty"`
	}
	allPresets := provider.Presets()
	presetItems := make([]presetItem, 0, len(allPresets))
	for _, pr := range allPresets {
		if pr.Kind == provider.KindRemote {
			continue
		}
		_, pop := popularPresets[pr.ID]
		presetItems = append(presetItems, presetItem{PresetDef: pr, Popular: pop})
	}
	slices.SortStableFunc(presetItems, func(a, b presetItem) int {
		pa, pb := popularPresets[a.ID], popularPresets[b.ID]
		if pa == 0 {
			pa = 999
		}
		if pb == 0 {
			pb = 999
		}
		if c := cmp.Compare(pa, pb); c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	subs := []subscriptionOptionJSON{
		{ID: "codex-oauth", Agent: "codex", Name: "ChatGPT / Codex (OAuth)", Method: "oauth"},
		{ID: "codex-device", Agent: "codex", Site: provider.CodexDeviceSite, Name: "ChatGPT / Codex (Device Code)", Method: "device"},
		{ID: "copilot-device", Agent: "copilot", Name: "GitHub Copilot (Device Code)", Method: "device"},
		{ID: "gemini-oauth", Agent: "gemini", Name: "Google Gemini CLI (OAuth)", Method: "oauth"},
		{ID: "chatgpt-api", Agent: provider.ChatGPTAPIID, Name: "ChatGPT API (OAuth)", Method: "oauth"},
		{ID: "claude-token", Agent: "claude", Name: "Claude Setup Token", Method: "token"},
	}

	writeJSON(rw, http.StatusOK, map[string]any{
		"providers":     items,
		"presets":       presetItems,
		"subscriptions": subs,
	})
}

func (s *Server) handleSignInStart(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Agent    string `json:"agent"`
		Site     string `json:"site"`
		LinkOnly bool   `json:"linkOnly"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	agent := strings.TrimSpace(in.Agent)
	if agent == "" {
		writeErr(rw, http.StatusBadRequest, "缺少 agent 参数")
		return
	}
	st, err := provider.StartSignInWith(agent, provider.SignInOptions{Site: strings.TrimSpace(in.Site), Away: in.LinkOnly})
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, st)
}

func (s *Server) handleSignInStatus(rw http.ResponseWriter, r *http.Request) {
	st, ok := provider.SignInStatus(r.PathValue("id"))
	if !ok {
		writeErr(rw, http.StatusNotFound, "登录会话不存在或已过期")
		return
	}
	writeJSON(rw, http.StatusOK, st)
}

func (s *Server) handleSignInCallback(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	if err := provider.SubmitSignInCallback(r.PathValue("id"), strings.TrimSpace(in.URL)); err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSignInCancel(rw http.ResponseWriter, r *http.Request) {
	provider.CancelSignIn(r.PathValue("id"))
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleClaudeToken(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	user, err := provider.AddClaudeSetupToken(strings.TrimSpace(in.Token))
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	go provider.FetchNew(8 * time.Second)
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true, "user": user})
}

func (s *Server) handleSignInImport(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Agent      string   `json:"agent"`
		Files      []string `json:"files"`
		AccessOnly bool     `json:"accessOnly"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	if strings.TrimSpace(in.Agent) == "" || len(in.Files) == 0 {
		writeErr(rw, http.StatusBadRequest, "请选择账号类型并粘贴 JSON 内容")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	imported, err := provider.ImportLoginsWith(ctx, strings.TrimSpace(in.Agent), in.Files, provider.ImportOptions{AccessOnly: in.AccessOnly})
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	go provider.FetchNew(8 * time.Second)
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true, "imported": imported})
}

func (s *Server) handleAccountAction(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Action string `json:"action"`
		Agent  string `json:"agent"`
		User   string `json:"user"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	var err error
	switch strings.TrimSpace(in.Action) {
	case "on":
		err = provider.SetLoginOn(in.Agent, in.User, true)
	case "off":
		err = provider.SetLoginOn(in.Agent, in.User, false)
	case "forget":
		err = provider.ForgetLogin(in.Agent, in.User)
	case "switch":
		_, err = provider.SwitchLoginHow(in.Agent, in.User)
	default:
		writeErr(rw, http.StatusBadRequest, "不支持的操作: "+in.Action)
		return
	}
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func findProvider(id string) (provider.Provider, bool) {
	for _, p := range provider.All() {
		if p.ID == id {
			return p, true
		}
	}
	return provider.Provider{}, false
}

func (s *Server) handleProviderSave(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		ID        string   `json:"id"`
		Preset    string   `json:"preset"`
		Name      string   `json:"name"`
		Key       string   `json:"key"`
		Protocol  string   `json:"protocol"`
		BaseURL   string   `json:"baseURL"`
		Chat      string   `json:"chat"`
		Responses string   `json:"responses"`
		Anthropic string   `json:"anthropic"`
		Gemini    string   `json:"gemini"`
		Models    []string `json:"models"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}

	var p provider.Provider
	isNew := strings.TrimSpace(in.ID) == ""
	if !isNew {
		existing, ok := findProvider(strings.TrimSpace(in.ID))
		if !ok {
			writeErr(rw, http.StatusNotFound, "未找到该服务商")
			return
		}
		p = existing
	} else if preset := strings.TrimSpace(in.Preset); preset != "" {
		pr, err := provider.FromPreset(preset)
		if err != nil {
			writeErr(rw, http.StatusBadRequest, err.Error())
			return
		}
		p = pr
	}

	if name := strings.TrimSpace(in.Name); name != "" {
		p.Name = name
	}
	if key := strings.TrimSpace(in.Key); key != "" {
		p.Key = key
	}
	if base := strings.TrimSpace(in.BaseURL); base != "" {
		proto := strings.ToLower(strings.TrimSpace(in.Protocol))
		if proto == "" {
			proto = "chat"
		}
		p.BaseAPI = proto
		switch proto {
		case "chat":
			p.Chat = base
		case "responses":
			p.Responses = base
		case "anthropic":
			p.Anthropic = base
		case "gemini":
			p.Gemini = base
		default:
			writeErr(rw, http.StatusBadRequest, "不支持的协议类型: "+proto)
			return
		}
	}
	if v := strings.TrimSpace(in.Chat); v != "" {
		p.Chat = v
	}
	if v := strings.TrimSpace(in.Responses); v != "" {
		p.Responses = v
	}
	if v := strings.TrimSpace(in.Anthropic); v != "" {
		p.Anthropic = v
	}
	if v := strings.TrimSpace(in.Gemini); v != "" {
		p.Gemini = v
	}
	if in.Models != nil {
		var clean []string
		for _, m := range in.Models {
			if m = strings.TrimSpace(m); m != "" {
				clean = append(clean, m)
			}
		}
		p.Models = clean
	}

	var id string
	var err error
	if isNew {
		id, err = provider.Add(p)
	} else {
		id = p.ID
		err = provider.Save(p)
	}
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	go provider.FetchNew(8 * time.Second)
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (s *Server) handleProviderToggle(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		ID       string `json:"id"`
		Disabled bool   `json:"disabled"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	p, ok := findProvider(strings.TrimSpace(in.ID))
	if !ok {
		writeErr(rw, http.StatusNotFound, "未找到该服务商")
		return
	}
	p.Off = in.Disabled
	if err := provider.Save(p); err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleProviderDelete(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	if err := provider.Delete(strings.TrimSpace(in.ID)); err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleProviderTest(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	p, ok := findProvider(strings.TrimSpace(in.ID))
	if !ok {
		writeErr(rw, http.StatusNotFound, "未找到该服务商")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	results := p.Test(ctx)
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true, "results": results})
}

func (s *Server) handleKeysList(rw http.ResponseWriter, _ *http.Request) {
	keys, err := access.List()
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, err.Error())
		return
	}
	if keys == nil {
		keys = []access.Key{}
	}
	writeJSON(rw, http.StatusOK, map[string]any{
		"keys":     keys,
		"localKey": settings.Load().LocalKey,
	})
}

func (s *Server) handleKeysAction(rw http.ResponseWriter, r *http.Request) {
	action := strings.TrimSpace(r.PathValue("action"))
	switch action {
	case "add", "rename", "rotate", "on", "off", "remove", "copy":
	default:
		writeErr(rw, http.StatusNotFound, "不支持的密钥操作")
		return
	}
	var in struct {
		Key    string `json:"key"`
		Name   string `json:"name"`
		Secret string `json:"secret"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	secret, err := access.Update(action+"-key", access.Change{
		Key:    in.Key,
		Name:   in.Name,
		Secret: in.Secret,
	})
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	keys, err := access.List()
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, err.Error())
		return
	}
	if keys == nil {
		keys = []access.Key{}
	}
	writeJSON(rw, http.StatusOK, map[string]any{
		"keys":   keys,
		"secret": secret,
	})
}

type modelItemJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Provider     string `json:"provider,omitempty"`
	ProviderName string `json:"providerName,omitempty"`
	Group        bool   `json:"group,omitempty"`
}

func (s *Server) handleModels(rw http.ResponseWriter, _ *http.Request) {
	cat := provider.Catalog()
	out := make([]modelItemJSON, 0, len(cat))
	for _, e := range cat {
		if e.Group != "" {
			out = append(out, modelItemJSON{
				ID:           provider.GroupPrefix + e.Group,
				Name:         cmp.Or(e.Name, e.Group),
				ProviderName: "Group",
				Group:        true,
			})
			continue
		}
		pid := ""
		pname := ""
		if e.Provider != nil {
			pid = e.Provider.ID
			pname = cmp.Or(e.Provider.Shown(), e.Provider.Name, pid)
		}
		out = append(out, modelItemJSON{
			ID:           e.ID,
			Name:         cmp.Or(e.Name, e.Model, e.ID),
			Provider:     pid,
			ProviderName: pname,
		})
	}
	writeJSON(rw, http.StatusOK, map[string]any{"models": out})
}

func (s *Server) handleModelsTest(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Model string `json:"model"`
	}
	if !decodeJSON(rw, r, &in) {
		return
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		writeErr(rw, http.StatusBadRequest, "缺少 model 参数")
		return
	}
	gw := s.Gateway()
	if gw == nil || gw.Addr() == "" {
		writeErr(rw, http.StatusServiceUnavailable, "网关当前未运行")
		return
	}
	target := "http://" + net.JoinHostPort("127.0.0.1", gateway.Port()) + "/v1/chat/completions"
	payload, _ := json.Marshal(map[string]any{
		"model":      model,
		"max_tokens": 16,
		"stream":     false,
		"messages": []map[string]string{
			{"role": "user", "content": "Reply OK"},
		},
	})

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+gateway.OwnKey())
	start := time.Now()
	resp, err := gateway.SelfClient(30 * time.Second).Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		writeJSON(rw, http.StatusOK, map[string]any{
			"ok":        false,
			"latencyMs": latency,
			"error":     err.Error(),
		})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		writeJSON(rw, http.StatusOK, map[string]any{
			"ok":        false,
			"status":    resp.StatusCode,
			"latencyMs": latency,
			"error":     msg,
		})
		return
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	reply := ""
	if json.Unmarshal(body, &parsed) == nil && len(parsed.Choices) > 0 {
		reply = strings.TrimSpace(parsed.Choices[0].Message.Content)
	}
	writeJSON(rw, http.StatusOK, map[string]any{
		"ok":        true,
		"status":    resp.StatusCode,
		"latencyMs": latency,
		"reply":     reply,
	})
}

type callItemJSON struct {
	ID           uint64 `json:"id"`
	Time         string `json:"time"`
	Agent        string `json:"agent"`
	Model        string `json:"model"`
	Provider     string `json:"provider"`
	Status       int    `json:"status"`
	DurationMs   int64  `json:"durationMs"`
	InputTokens  int    `json:"inputTokens"`
	OutputTokens int    `json:"outputTokens"`
	Error        string `json:"error,omitempty"`
}

func (s *Server) handleCalls(rw http.ResponseWriter, _ *http.Request) {
	gw := s.Gateway()
	if gw == nil {
		writeJSON(rw, http.StatusOK, map[string]any{"calls": []callItemJSON{}})
		return
	}
	recent := gw.Recent()
	limit := min(len(recent), 50)
	out := make([]callItemJSON, 0, limit)
	for i := len(recent) - 1; i >= 0 && len(out) < limit; i-- {
		c := recent[i]
		out = append(out, callItemJSON{
			ID:           c.ID,
			Time:         c.Time.Format(time.RFC3339),
			Agent:        c.Agent,
			Model:        c.Model,
			Provider:     c.Provider,
			Status:       c.Status,
			DurationMs:   c.Millis,
			InputTokens:  c.Usage.Input,
			OutputTokens: c.Usage.Output,
			Error:        c.Error,
		})
	}
	writeJSON(rw, http.StatusOK, map[string]any{"calls": out})
}

func (s *Server) handleLogs(rw http.ResponseWriter, _ *http.Request) {
	path := strings.TrimSpace(s.opts.LogPath)
	if path == "" {
		writeJSON(rw, http.StatusOK, map[string]any{"path": "", "lines": []string{}})
		return
	}
	lines, err := tailFileLines(path, maxLogBytes, maxLogLines)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeJSON(rw, http.StatusOK, map[string]any{"path": path, "lines": []string{}})
			return
		}
		writeErr(rw, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"path": path, "lines": lines})
}

func tailFileLines(path string, maxBytes int64, maxLines int) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := fi.Size()
	start := max(size-maxBytes, 0)
	if start > 0 {
		if _, err := f.Seek(start, io.SeekStart); err != nil {
			return nil, err
		}
	}
	b, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return nil, err
	}
	text := string(b)
	if start > 0 {
		if idx := strings.IndexByte(text, '\n'); idx >= 0 {
			text = text[idx+1:]
		}
	}
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return []string{}, nil
	}
	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines, nil
}
