package androidgw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func isolatedHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	return dir
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	return rw
}

func TestConfigMissingAndCorruptFailClosed(t *testing.T) {
	isolatedHome(t)
	cfg, err := LoadConfigChecked()
	if err != nil {
		t.Fatalf("missing config should not error: %v", err)
	}
	if cfg.HotspotOnly {
		t.Fatalf("missing config should default HotspotOnly=false")
	}
	if err := os.MkdirAll(appdir.Config(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath(), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadConfigChecked()
	if err == nil {
		t.Fatalf("expected parse error for corrupt config")
	}
	if !cfg.HotspotOnly {
		t.Fatalf("corrupt config should fail closed to HotspotOnly=true")
	}
	if err := SaveConfig(Config{HotspotOnly: true}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(configPath())
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", fi.Mode().Perm())
	}
	cfg, err = LoadConfigChecked()
	if err != nil || !cfg.HotspotOnly {
		t.Fatalf("reload saved config: got %+v, err=%v", cfg, err)
	}
}

func TestAuthAndCORS(t *testing.T) {
	isolatedHome(t)
	srv := New(Options{Token: "tok123456", Version: "1.2.3", NoFirewall: true})
	h := srv.Handler()

	// Health is unauthenticated.
	rw := doJSON(t, h, http.MethodGet, "/api/android/health", "", nil, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("health: expected 200, got %d (%s)", rw.Code, rw.Body.String())
	}

	// Status requires auth.
	rw = doJSON(t, h, http.MethodGet, "/api/android/status", "", nil, nil)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("status unauth: expected 401, got %d", rw.Code)
	}

	// Wrong bearer token rejected.
	rw = doJSON(t, h, http.MethodGet, "/api/android/status", "wrong", nil, nil)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("status wrong token: expected 401, got %d", rw.Code)
	}

	// Valid bearer token accepted, CORS echoed for KernelSU WebUI & localhost only.
	for _, tc := range []struct {
		origin string
		want   string
	}{
		{"https://mui.kernelsu.org", "https://mui.kernelsu.org"},
		{"https://mui.apatch.dev", "https://mui.apatch.dev"},
		{"http://localhost:8080", "http://localhost:8080"},
		{"http://127.0.0.1:9000", "http://127.0.0.1:9000"},
		{"https://evil.example", ""},
	} {
		rw = doJSON(t, h, http.MethodGet, "/api/android/status", "tok123456", nil, map[string]string{"Origin": tc.origin})
		if rw.Code != http.StatusOK {
			t.Fatalf("status bearer (%s): expected 200, got %d", tc.origin, rw.Code)
		}
		if got := rw.Header().Get("Access-Control-Allow-Origin"); got != tc.want {
			t.Fatalf("CORS for %s: got %q, want %q", tc.origin, got, tc.want)
		}
	}

	// Preflight allowed for KernelSU, forbidden for evil origin.
	rw = doJSON(t, h, http.MethodOptions, "/api/android/status", "", nil, map[string]string{"Origin": "https://mui.kernelsu.org"})
	if rw.Code != http.StatusNoContent {
		t.Fatalf("preflight allowed: got %d", rw.Code)
	}
	rw = doJSON(t, h, http.MethodOptions, "/api/android/status", "", nil, map[string]string{"Origin": "https://evil.example"})
	if rw.Code != http.StatusForbidden {
		t.Fatalf("preflight evil: got %d", rw.Code)
	}

	// Cookie auth via /?k=<token> redirect, then same-origin passes and cross-site fails.
	req := httptest.NewRequest(http.MethodGet, "/?k=tok123456", nil)
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/" {
		t.Fatalf("/?k=: expected 303 /, got %d loc=%q", rw.Code, rw.Header().Get("Location"))
	}
	cookies := rw.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly {
		t.Fatalf("expected HttpOnly cookie, got %+v", cookies)
	}
	cookieHdr := cookies[0].Name + "=" + cookies[0].Value
	rw = doJSON(t, h, http.MethodGet, "/api/android/status", "", nil, map[string]string{
		"Cookie":         cookieHdr,
		"Sec-Fetch-Site": "same-origin",
	})
	if rw.Code != http.StatusOK {
		t.Fatalf("cookie same-origin: expected 200, got %d (%s)", rw.Code, rw.Body.String())
	}
	rw = doJSON(t, h, http.MethodGet, "/api/android/status", "", nil, map[string]string{
		"Cookie":         cookieHdr,
		"Sec-Fetch-Site": "cross-site",
	})
	if rw.Code != http.StatusForbidden {
		t.Fatalf("cookie cross-site: expected 403, got %d", rw.Code)
	}
	// Cookie requests never receive CORS allow-origin.
	rw = doJSON(t, h, http.MethodGet, "/api/android/status", "", nil, map[string]string{
		"Cookie": cookieHdr,
		"Origin": "https://mui.kernelsu.org",
	})
	if rw.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("cookie auth should not echo CORS allow-origin")
	}

	// Unauthenticated root serves minimal login page (401).
	rw = doJSON(t, h, http.MethodGet, "/", "", nil, nil)
	if rw.Code != http.StatusUnauthorized || !strings.Contains(rw.Body.String(), "Magpie Gateway") {
		t.Fatalf("login page: expected 401 form, got %d", rw.Code)
	}
	// Authenticated root serves WebUI HTML.
	rw = doJSON(t, h, http.MethodGet, "/", "", nil, map[string]string{"Cookie": cookieHdr})
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "app.js") {
		t.Fatalf("webui index: expected 200 html, got %d", rw.Code)
	}
}

func TestHotspotProviderKeysAndModelsTest(t *testing.T) {
	isolatedHome(t)
	st := settings.Load()
	st.Port = 0
	if err := settings.Save(st); err != nil {
		t.Fatal(err)
	}

	// Local mock OpenAI-compatible upstream (testenv permits loopback).
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/chat/completions" {
			rw.Header().Set("Content-Type", "application/json")
			_, _ = rw.Write([]byte(`{"id":"chatcmpl-test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`))
			return
		}
		if r.URL.Path == "/v1/models" {
			rw.Header().Set("Content-Type", "application/json")
			_, _ = rw.Write([]byte(`{"object":"list","data":[{"id":"mock-model"}]}`))
			return
		}
		http.NotFound(rw, r)
	}))
	defer mockUpstream.Close()

	// Pick an ephemeral gateway port via a temp listener so we don't collide.
	srv := New(Options{UIAddr: "127.0.0.1:0", Token: "secret-tok", Version: "test", NoFirewall: true})
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// Wait briefly for gateway listener to bind.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if gw := srv.Gateway(); gw != nil && gw.Addr() != "" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if gw := srv.Gateway(); gw == nil || gw.Addr() == "" {
		t.Fatalf("gateway did not bind in time")
	}

	h := srv.Handler()

	// 1. Turn hotspot ON with HotspotOnly=true -> LAN enabled, key auto-created, config persisted.
	on := true
	hsOnly := true
	rw := doJSON(t, h, http.MethodPost, "/api/android/hotspot", "secret-tok", map[string]any{
		"on":          on,
		"hotspotOnly": hsOnly,
	}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("hotspot on: %d %s", rw.Code, rw.Body.String())
	}
	var status map[string]any
	if err := json.Unmarshal(rw.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status["lan"] != true || status["hotspotOnly"] != true || status["hasGatewayKey"] != true {
		t.Fatalf("hotspot on status unexpected: %+v", status)
	}
	if got := LoadConfig(); !got.HotspotOnly {
		t.Fatalf("expected HotspotOnly persisted as true")
	}

	// 2. Turn hotspot OFF -> LAN disabled.
	on = false
	rw = doJSON(t, h, http.MethodPost, "/api/android/hotspot", "secret-tok", map[string]any{"on": on}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("hotspot off: %d %s", rw.Code, rw.Body.String())
	}
	_ = json.Unmarshal(rw.Body.Bytes(), &status)
	if status["lan"] != false {
		t.Fatalf("expected lan=false after hotspot off, got %+v", status)
	}

	// 3. Add a custom provider pointing to mock upstream, toggle off/on, test model, delete.
	rw = doJSON(t, h, http.MethodPost, "/api/android/provider/save", "secret-tok", map[string]any{
		"name":     "MockAI",
		"key":      "sk-mock-1234567890",
		"protocol": "chat",
		"baseURL":  mockUpstream.URL + "/v1",
		"models":   []string{"mock-model"},
	}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("provider save: %d %s", rw.Code, rw.Body.String())
	}
	var saveRes struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rw.Body.Bytes(), &saveRes)
	if saveRes.ID == "" {
		t.Fatalf("expected provider id")
	}

	rw = doJSON(t, h, http.MethodPost, "/api/android/provider/toggle", "secret-tok", map[string]any{
		"id":       saveRes.ID,
		"disabled": true,
	}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("provider toggle off: %d %s", rw.Code, rw.Body.String())
	}
	if p, ok := findProvider(saveRes.ID); !ok || !p.Off {
		t.Fatalf("expected provider off, got %+v ok=%v", p, ok)
	}
	rw = doJSON(t, h, http.MethodPost, "/api/android/provider/toggle", "secret-tok", map[string]any{
		"id":       saveRes.ID,
		"disabled": false,
	}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("provider toggle on: %d %s", rw.Code, rw.Body.String())
	}

	// Wait briefly for model catalog to see saved provider, then call models/test.
	modelID := saveRes.ID + "/mock-model"
	if len(provider.Catalog()) == 0 {
		t.Fatalf("expected catalog to contain saved model")
	}
	rw = doJSON(t, h, http.MethodPost, "/api/android/models/test", "secret-tok", map[string]any{
		"model": modelID,
	}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("models test: %d %s", rw.Code, rw.Body.String())
	}
	var testRes struct {
		OK    bool   `json:"ok"`
		Reply string `json:"reply"`
		Error string `json:"error"`
	}
	_ = json.Unmarshal(rw.Body.Bytes(), &testRes)
	if !testRes.OK || testRes.Reply != "OK" {
		t.Fatalf("models test unexpected: %+v (body=%s)", testRes, rw.Body.String())
	}

	// 4. Keys add / copy / off / remove.
	rw = doJSON(t, h, http.MethodPost, "/api/android/keys/add", "secret-tok", map[string]any{"name": "Laptop"}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("keys add: %d %s", rw.Code, rw.Body.String())
	}
	var keyRes struct {
		Secret string `json:"secret"`
		Keys   []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"keys"`
	}
	_ = json.Unmarshal(rw.Body.Bytes(), &keyRes)
	if keyRes.Secret == "" {
		t.Fatalf("expected secret on key add: %s", rw.Body.String())
	}
	var laptopID string
	for _, k := range keyRes.Keys {
		if k.Name == "Laptop" {
			laptopID = k.ID
		}
	}
	if laptopID == "" {
		t.Fatalf("expected Laptop key in list: %+v", keyRes.Keys)
	}
	rw = doJSON(t, h, http.MethodPost, "/api/android/keys/remove", "secret-tok", map[string]any{"key": laptopID}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("keys remove: %d %s", rw.Code, rw.Body.String())
	}

	// 5. Delete provider.
	rw = doJSON(t, h, http.MethodPost, "/api/android/provider/delete", "secret-tok", map[string]any{"id": saveRes.ID}, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("provider delete: %d %s", rw.Code, rw.Body.String())
	}

	// 6. Logs endpoint reads tail cleanly.
	logFile := filepath.Join(t.TempDir(), "gw.log")
	var lb strings.Builder
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&lb, "line-%d\n", i)
	}
	if err := os.WriteFile(logFile, []byte(lb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, err := tailFileLines(logFile, 40, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 || lines[2] != "line-10" {
		t.Fatalf("tailFileLines got %+v", lines)
	}

	// Ensure gateway PeerFilter gets cleared cleanly on close.
	srv.Close()
	if gateway.PeerFilter.Load() != nil {
		t.Fatalf("expected PeerFilter cleared on close")
	}
}
