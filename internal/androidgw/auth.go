package androidgw

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	uiCookieName = "magpie_android_ui"
	uiCookieAge  = 400 * 24 * time.Hour
	signInPath   = "/_auth/signin"
)

// NewToken generates a random 32-hex-character UI auth token.
func NewToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func tokenFromEnvOrNew(explicit string) string {
	if t := strings.TrimSpace(explicit); t != "" {
		return t
	}
	if t := strings.TrimSpace(os.Getenv("MAGPIE_WEB_KEY")); t != "" {
		return t
	}
	return NewToken()
}

func sameToken(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func bearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) >= 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func hasValidCookie(r *http.Request, token string) bool {
	for _, c := range r.CookiesNamed(uiCookieName) {
		if sameToken(c.Value, token) {
			return true
		}
	}
	return false
}

func setUICookie(rw http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(rw, &http.Cookie{
		Name:     uiCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(uiCookieAge / time.Second),
	})
}

func allowedCORSOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme == "https" && (host == "mui.kernelsu.org" || host == "mui.apatch.dev") {
		return true
	}
	if u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1") {
		return true
	}
	return false
}

func sameOriginOK(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" {
			return false
		}
		if !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return true
}

func (s *Server) applyCORS(rw http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	ok := allowedCORSOrigin(origin)
	if r.Method == http.MethodOptions {
		if ok {
			rw.Header().Set("Access-Control-Allow-Origin", origin)
			rw.Header().Set("Vary", "Origin")
			rw.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			rw.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			rw.Header().Set("Access-Control-Max-Age", "600")
			rw.WriteHeader(http.StatusNoContent)
			return true
		}
		rw.WriteHeader(http.StatusForbidden)
		return true
	}
	if ok && bearerToken(r) != "" {
		rw.Header().Set("Access-Control-Allow-Origin", origin)
		rw.Header().Set("Vary", "Origin")
	}
	return false
}

func (s *Server) authAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if s.applyCORS(rw, r) {
			return
		}
		if r.URL.Path == "/api/android/health" {
			next.ServeHTTP(rw, r)
			return
		}
		if bt := bearerToken(r); bt != "" {
			if sameToken(bt, s.token) {
				next.ServeHTTP(rw, r)
				return
			}
			writeErr(rw, http.StatusUnauthorized, "无效的访问令牌")
			return
		}
		if hasValidCookie(r, s.token) {
			if !sameOriginOK(r) {
				writeErr(rw, http.StatusForbidden, "不允许跨站访问")
				return
			}
			next.ServeHTTP(rw, r)
			return
		}
		writeErr(rw, http.StatusUnauthorized, "需要登录访问令牌")
	})
}

func (s *Server) authUI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			next.ServeHTTP(rw, r)
			return
		}
		if r.URL.Path == signInPath && r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(rw, r.Body, 4096)
			if !sameToken(strings.TrimSpace(r.PostFormValue("key")), s.token) {
				renderLoginPage(rw, "令牌不正确，请重新输入。")
				return
			}
			setUICookie(rw, r, s.token)
			http.Redirect(rw, r, "/", http.StatusSeeOther)
			return
		}
		if q := r.URL.Query(); q.Has("k") {
			if !sameToken(strings.TrimSpace(q.Get("k")), s.token) {
				renderLoginPage(rw, "链接中的令牌无效或已过期。")
				return
			}
			setUICookie(rw, r, s.token)
			http.Redirect(rw, r, "/", http.StatusSeeOther)
			return
		}
		if hasValidCookie(r, s.token) {
			next.ServeHTTP(rw, r)
			return
		}
		if r.Method == http.MethodGet && (r.URL.Path == "/" || r.URL.Path == "/index.html") {
			renderLoginPage(rw, "")
			return
		}
		http.Error(rw, "unauthorized", http.StatusUnauthorized)
	})
}

func renderLoginPage(rw http.ResponseWriter, errMsg string) {
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(http.StatusUnauthorized)
	errHTML := ""
	if errMsg != "" {
		errHTML = `<p class="err">` + html.EscapeString(errMsg) + `</p>`
	}
	_, _ = rw.Write([]byte(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<title>Magpie Gateway</title>
<style>
:root{--bg:#f4f4f5;--card:#fff;--line:#e4e4e7;--ink:#18181b;--muted:#52525b;--btn:#2563eb;--btn-ink:#fff;--err:#dc2626}
@media(prefers-color-scheme:dark){:root{--bg:#0f0f10;--card:#18181b;--line:#27272a;--ink:#f4f4f5;--muted:#a1a1aa;--btn:#3b82f6;--btn-ink:#fff;--err:#f87171}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:20px;background:var(--bg);color:var(--ink);font:15px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif}
.card{width:100%;max-width:360px;background:var(--card);border:1px solid var(--line);border-radius:10px;padding:20px}
h1{font-size:18px;font-weight:600;margin:0 0 6px}
p{font-size:13px;color:var(--muted);margin:0 0 14px}
p.err{color:var(--err);margin-bottom:10px}
label{display:block;font-size:13px;margin-bottom:6px;color:var(--muted)}
input{width:100%;height:42px;padding:0 12px;font:14px ui-monospace,SFMono-Regular,Menlo,monospace;color:var(--ink);background:var(--bg);border:1px solid var(--line);border-radius:8px;margin-bottom:12px}
input:focus{outline:2px solid var(--btn);outline-offset:-1px}
button{width:100%;height:42px;border:0;border-radius:8px;background:var(--btn);color:var(--btn-ink);font:600 14px inherit;cursor:pointer}
</style>
</head>
<body>
<form class="card" method="post" action="` + signInPath + `">
<h1>Magpie Gateway</h1>
<p>请输入模块访问令牌（位于 /data/adb/magpie/web.token，或通过模块操作按钮打开）。</p>
` + errHTML + `
<label for="key">访问令牌</label>
<input id="key" name="key" type="password" autocomplete="current-password" required autofocus>
<button type="submit">进入</button>
</form>
</body>
</html>`))
}
