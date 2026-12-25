package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	fmt "github.com/yetone/magpie/internal/termsafe/termfmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/androidgw"
	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/proc"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

const androidGatewayUsage = `magpie android-gateway — lightweight gateway and mobile UI for Android root modules

  magpie android-gateway [--ui-addr 127.0.0.1:3430] [--no-firewall]
  magpie android-gateway ctl health [--ui-addr 127.0.0.1:3430]
  magpie android-gateway ctl web-info [--ui-addr 127.0.0.1:3430] [--token-file <path>]
  magpie android-gateway ctl gen-token --file <path>
  magpie android-gateway ctl api [--ui-addr 127.0.0.1:3430] [--token-file <path>] --method <GET|POST> --path </api/android/...> [--body-b64 <base64>]
  magpie android-gateway ctl open-url --url-b64 <base64>
`

func androidGatewayDispatch(args []string) error {
	if len(args) > 0 && args[0] == "ctl" {
		return androidGatewayCtl(args[1:])
	}
	return androidGatewayCmd(args)
}

func androidStartUp() {
	makeDirs()
	settings.Migrate()
	appdir.KeepPrivate()
	if os.Getenv("MAGPIE_ADDR") == "" {
		if raw := strings.TrimSpace(os.Getenv("GATEWAY_PORT")); raw != "" {
			if p, err := strconv.Atoi(raw); err == nil && p > 0 && settings.CheckPort(p) == nil && p != settings.DefaultPort {
				st := settings.Load()
				if st.Port == 0 {
					st.Port = p
					if err := settings.Save(st); err != nil {
						fmt.Fprintf(os.Stderr, "magpie: settings.json: %v\n", err)
					}
				}
			}
		}
	}
	if _, err := provider.FoldCopies(); err != nil {
		fmt.Fprintf(os.Stderr, "magpie: providers.json: %v\n", err)
	}
	if err := provider.HealRenamed(); err != nil {
		fmt.Fprintf(os.Stderr, "magpie: renamed providers: %v\n", err)
	}
}

// androidWebPrep applies Android root module defaults when `magpie web` runs:
// initial GATEWAY_PORT when settings.Port is unset, and defense-in-depth
// PeerFilter when android-gateway.json enables hotspotOnly.
func androidWebPrep() {
	if os.Getenv("MAGPIE_ADDR") == "" {
		if raw := strings.TrimSpace(os.Getenv("GATEWAY_PORT")); raw != "" {
			if p, err := strconv.Atoi(raw); err == nil && p > 0 && settings.CheckPort(p) == nil && p != settings.DefaultPort {
				st := settings.Load()
				if st.Port == 0 {
					st.Port = p
					_ = settings.Save(st)
				}
			}
		}
	}
	if cfg := androidgw.LoadConfig(); cfg.HotspotOnly && settings.Load().LAN {
		gateway.SetPeerFilter(gateway.PeerSubnetMatcher(true))
	} else {
		gateway.SetPeerFilter(nil)
	}
}

func androidMemoryLimit() {
	if os.Getenv("GOMEMLIMIT") == "" && runtime.GOOS == "android" {
		const androidCap = 128 << 20
		debug.SetMemoryLimit(androidCap)
		gateway.SyncPrevResponseCap()
		log.Printf("magpie: android soft memory limit %d MiB; GOMEMLIMIT sets another", androidCap>>20)
		return
	}
	softMemoryLimit()
}

func androidGatewayCmd(args []string) error {
	uiAddr := androidgw.DefaultUIAddr
	noFirewall := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--no-firewall":
			noFirewall = true
		case a == "--ui-addr":
			if i+1 >= len(args) {
				return errors.New("--ui-addr requires host:port")
			}
			i++
			uiAddr = args[i]
		case strings.HasPrefix(a, "--ui-addr="):
			uiAddr = strings.TrimPrefix(a, "--ui-addr=")
		default:
			return fmt.Errorf("unknown argument %q\n\n%s", a, strings.TrimRight(androidGatewayUsage, "\n"))
		}
	}
	if strings.TrimSpace(uiAddr) == "" {
		return errors.New("--ui-addr cannot be empty")
	}

	androidStartUp()
	androidMemoryLimit()
	gateway.Serves = "android-gateway"
	gateway.WhileServing = append(gateway.WhileServing, func(ctx context.Context) {
		provider.KeepTimedOffWoken(ctx, nil)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	proc.KeepReaping(ctx)

	done := stopGatewayOnSignalAs(func(os.Signal) { cancel() })
	defer done()

	srv := androidgw.New(androidgw.Options{
		UIAddr:     uiAddr,
		Version:    version,
		NoFirewall: noFirewall,
	})
	return srv.Serve(ctx)
}

func androidGatewayCtl(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing ctl subcommand\n\n%s", strings.TrimRight(androidGatewayUsage, "\n"))
	}
	switch args[0] {
	case "health":
		return androidCtlHealth(args[1:])
	case "web-info":
		return androidCtlWebInfo(args[1:])
	case "gen-token":
		return androidCtlGenToken(args[1:])
	case "api":
		return androidCtlAPI(args[1:])
	case "open-url":
		return androidCtlOpenURL(args[1:])
	default:
		return fmt.Errorf("unknown ctl subcommand %q\n\n%s", args[0], strings.TrimRight(androidGatewayUsage, "\n"))
	}
}

func parseFlagValue(args []string, i *int, flag string) (string, bool, error) {
	a := args[*i]
	if a == flag {
		if *i+1 >= len(args) {
			return "", true, fmt.Errorf("%s requires a value", flag)
		}
		*i++
		return args[*i], true, nil
	}
	if rest, ok := strings.CutPrefix(a, flag+"="); ok {
		return rest, true, nil
	}
	return "", false, nil
}

func readToken(tokenFile string) string {
	if p := strings.TrimSpace(tokenFile); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			if t := strings.TrimSpace(string(b)); t != "" {
				return t
			}
		}
	}
	return strings.TrimSpace(os.Getenv("MAGPIE_WEB_KEY"))
}

func ctlHealthCheck(uiAddr string) (map[string]any, bool) {
	c := &http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://" + uiAddr + "/api/android/health")
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil, false
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, false
	}
	ok, _ := out["ok"].(bool)
	return out, ok
}

func androidCtlHealth(args []string) error {
	uiAddr := androidgw.DefaultUIAddr
	for i := 0; i < len(args); i++ {
		if v, ok, err := parseFlagValue(args, &i, "--ui-addr"); err != nil {
			return err
		} else if ok {
			uiAddr = v
			continue
		}
		return fmt.Errorf("unknown argument %q", args[i])
	}
	out, ok := ctlHealthCheck(uiAddr)
	if !ok {
		return fmt.Errorf("android-gateway not healthy at %s", uiAddr)
	}
	b, _ := json.Marshal(out)
	_, _ = os.Stdout.Write(append(b, '\n'))
	return nil
}

func androidCtlWebInfo(args []string) error {
	uiAddr := androidgw.DefaultUIAddr
	tokenFile := ""
	for i := 0; i < len(args); i++ {
		if v, ok, err := parseFlagValue(args, &i, "--ui-addr"); err != nil {
			return err
		} else if ok {
			uiAddr = v
			continue
		}
		if v, ok, err := parseFlagValue(args, &i, "--token-file"); err != nil {
			return err
		} else if ok {
			tokenFile = v
			continue
		}
		return fmt.Errorf("unknown argument %q", args[i])
	}
	_, running := ctlHealthCheck(uiAddr)
	info := map[string]any{
		"running": running,
		"uiAddr":  uiAddr,
		"token":   readToken(tokenFile),
	}
	b, _ := json.Marshal(info)
	_, _ = os.Stdout.Write(append(b, '\n'))
	return nil
}

func androidCtlGenToken(args []string) error {
	file := ""
	for i := 0; i < len(args); i++ {
		if v, ok, err := parseFlagValue(args, &i, "--file"); err != nil {
			return err
		} else if ok {
			file = v
			continue
		}
		return fmt.Errorf("unknown argument %q", args[i])
	}
	file = strings.TrimSpace(file)
	if file == "" {
		return errors.New("gen-token requires --file <path>")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tok := androidgw.NewToken()
	if err := edit.WriteAtomic(file, []byte(tok+"\n")); err != nil {
		return err
	}
	return os.Chmod(file, 0o600)
}

func validateAndroidAPIPath(p string) error {
	if !strings.HasPrefix(p, "/api/android/") {
		return fmt.Errorf("path must start with /api/android/: %q", p)
	}
	if strings.Contains(p, "://") || strings.ContainsAny(p, "\r\n") || strings.Contains(p, "..") {
		return fmt.Errorf("invalid API path: %q", p)
	}
	return nil
}

func androidCtlAPI(args []string) error {
	uiAddr := androidgw.DefaultUIAddr
	tokenFile := ""
	method := ""
	path := ""
	bodyB64 := ""
	for i := 0; i < len(args); i++ {
		if v, ok, err := parseFlagValue(args, &i, "--ui-addr"); err != nil {
			return err
		} else if ok {
			uiAddr = v
			continue
		}
		if v, ok, err := parseFlagValue(args, &i, "--token-file"); err != nil {
			return err
		} else if ok {
			tokenFile = v
			continue
		}
		if v, ok, err := parseFlagValue(args, &i, "--method"); err != nil {
			return err
		} else if ok {
			method = strings.ToUpper(strings.TrimSpace(v))
			continue
		}
		if v, ok, err := parseFlagValue(args, &i, "--path"); err != nil {
			return err
		} else if ok {
			path = strings.TrimSpace(v)
			continue
		}
		if v, ok, err := parseFlagValue(args, &i, "--body-b64"); err != nil {
			return err
		} else if ok {
			bodyB64 = strings.TrimSpace(v)
			continue
		}
		return fmt.Errorf("unknown argument %q", args[i])
	}
	if method != http.MethodGet && method != http.MethodPost {
		return fmt.Errorf("method must be GET or POST, got %q", method)
	}
	if err := validateAndroidAPIPath(path); err != nil {
		return err
	}
	tok := readToken(tokenFile)
	if tok == "" {
		return errors.New("missing UI token")
	}

	var body io.Reader
	if bodyB64 != "" {
		raw, err := base64.StdEncoding.DecodeString(bodyB64)
		if err != nil {
			return fmt.Errorf("decode --body-b64: %w", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, "http://"+uiAddr+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c := &http.Client{Timeout: 35 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var er struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &er) == nil && er.Error != "" {
			return errors.New(er.Error)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	os.Stdout.Write(respBody)
	if len(respBody) == 0 || respBody[len(respBody)-1] != '\n' {
		fmt.Println()
	}
	return nil
}

func androidCtlOpenURL(args []string) error {
	urlB64 := ""
	for i := 0; i < len(args); i++ {
		if v, ok, err := parseFlagValue(args, &i, "--url-b64"); err != nil {
			return err
		} else if ok {
			urlB64 = strings.TrimSpace(v)
			continue
		}
		return fmt.Errorf("unknown argument %q", args[i])
	}
	if urlB64 == "" {
		return errors.New("open-url requires --url-b64 <base64>")
	}
	raw, err := base64.StdEncoding.DecodeString(urlB64)
	if err != nil {
		return fmt.Errorf("decode --url-b64: %w", err)
	}
	u, err := url.Parse(strings.TrimSpace(string(raw)))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("refusing non-http(s) URL: %q", string(raw))
	}
	return proc.OpenBrowser(u.String())
}
