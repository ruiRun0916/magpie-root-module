package androidgw

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// DefaultUIAddr is the default loopback management UI address.
const DefaultUIAddr = "127.0.0.1:3430"

// Options configures the lightweight Android root-module gateway server.
type Options struct {
	UIAddr     string
	Token      string
	Version    string
	LogPath    string
	NoFirewall bool
}

// Server hosts the Magpie gateway listener and the lightweight mobile UI/API.
type Server struct {
	opts      Options
	token     string
	startedAt time.Time

	uiSrv *http.Server
	ln    net.Listener

	mu       sync.Mutex
	gw       *gateway.Server
	gwCancel context.CancelFunc
	gwDone   chan struct{}
	paused   bool
	cfg      Config
	fw       FirewallState
	closed   bool

	uiAddr atomic.Value // string
}

// New creates an unstarted Server instance.
func New(opts Options) *Server {
	if strings.TrimSpace(opts.UIAddr) == "" {
		opts.UIAddr = DefaultUIAddr
	}
	if opts.Version == "" {
		opts.Version = "dev"
	}
	if opts.LogPath == "" {
		opts.LogPath = strings.TrimSpace(os.Getenv("MAGPIE_ANDROID_LOG"))
	}
	cfg, err := LoadConfigChecked()
	if err != nil {
		log.Printf("androidgw: android-gateway.json unreadable (%v); defaulting to hotspot-only", err)
	}
	s := &Server{
		opts:      opts,
		token:     tokenFromEnvOrNew(opts.Token),
		startedAt: time.Now(),
		cfg:       cfg,
		fw:        FirewallState{Available: false, Mode: "off"},
	}
	s.uiAddr.Store(opts.UIAddr)
	return s
}

// Token returns the active UI/API bearer token.
func (s *Server) Token() string { return s.token }

// UIAddr returns the bound management UI host:port.
func (s *Server) UIAddr() string {
	if v, ok := s.uiAddr.Load().(string); ok {
		return v
	}
	return s.opts.UIAddr
}

// Gateway returns the currently running gateway server, or nil when paused/stopped.
func (s *Server) Gateway() *gateway.Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gw
}

// Handler builds the HTTP handler serving /api/android/* and the embedded WebUI.
func (s *Server) Handler() http.Handler {
	apiMux := http.NewServeMux()
	s.registerAPIRoutes(apiMux)

	sub, err := fs.Sub(uiAssets, "assets")
	if err != nil {
		panic(err)
	}
	fileSrv := http.FileServer(http.FS(sub))
	uiHandler := s.authUI(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasSuffix(p, ".html") || p == "/" {
			rw.Header().Set("Cache-Control", "no-store")
		} else if strings.HasSuffix(p, ".css") || strings.HasSuffix(p, ".js") {
			rw.Header().Set("Cache-Control", "no-cache")
		}
		fileSrv.ServeHTTP(rw, r)
	}))

	apiHandler := s.authAPI(apiMux)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/android/") {
			apiHandler.ServeHTTP(rw, r)
			return
		}
		uiHandler.ServeHTTP(rw, r)
	})
}

// Start binds the UI listener and starts the Magpie gateway in the background.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.opts.UIAddr)
	if err != nil {
		return fmt.Errorf("listen UI on %s: %w", s.opts.UIAddr, err)
	}
	s.mu.Lock()
	s.ln = ln
	s.uiAddr.Store(ln.Addr().String())
	s.uiSrv = &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 30 * time.Second,
	}
	s.mu.Unlock()

	if err := s.startGateway(); err != nil {
		_ = s.uiSrv.Close()
		return err
	}

	go func() {
		catalog.Seed()
		go catalog.KeepFresh()
		provider.FetchNewAtStart(15 * time.Second)
	}()

	go func() {
		if err := s.uiSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("androidgw: UI server error: %v", err)
		}
	}()
	return nil
}

// Serve runs the server until ctx is cancelled, then drains and cleans up firewall rules.
func (s *Server) Serve(ctx context.Context) error {
	if err := s.Start(); err != nil {
		return err
	}
	log.Printf("androidgw: gateway %s · ui http://%s", gateway.URL(), s.UIAddr())
	<-ctx.Done()
	s.Close()
	return nil
}

// Close stops the UI server, stops the gateway, clears PeerFilter, and removes firewall rules.
func (s *Server) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	uiSrv := s.uiSrv
	s.mu.Unlock()

	if uiSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = uiSrv.Shutdown(ctx)
		cancel()
	}
	s.stopGateway(3 * time.Second)
	gateway.SetPeerFilter(nil)
	if !s.opts.NoFirewall {
		_ = ClearFirewall()
	}
}

func (s *Server) startGateway() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.gw != nil {
		return nil
	}
	s.paused = false
	s.applyNetworkPolicyLocked()

	gw := gateway.New()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.gw = gw
	s.gwCancel = cancel
	s.gwDone = done
	go func() {
		defer close(done)
		defer cancel()
		if err := gw.ListenAndServe(ctx); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("androidgw: gateway stopped: %v", err)
		}
		s.mu.Lock()
		if s.gw == gw {
			s.gw = nil
		}
		s.mu.Unlock()
	}()
	return nil
}

func (s *Server) stopGateway(grace time.Duration) {
	s.mu.Lock()
	gw := s.gw
	cancel := s.gwCancel
	done := s.gwDone
	s.gw = nil
	s.gwCancel = nil
	s.gwDone = nil
	s.mu.Unlock()

	if gw != nil {
		gw.Drain(grace)
	}
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(grace + time.Second):
		}
	}
}

func (s *Server) applyNetworkPolicyLocked() {
	st := settings.Load()
	port := st.Port
	if port == 0 {
		port = settings.DefaultPort
	}
	if st.LAN {
		gateway.SetPeerFilter(gateway.PeerSubnetMatcher(s.cfg.HotspotOnly))
	} else {
		gateway.SetPeerFilter(nil)
	}
	s.fw = SyncFirewall(st.LAN, port, s.cfg.HotspotOnly, s.opts.NoFirewall)
}

func (s *Server) syncNetworkPolicy() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.applyNetworkPolicyLocked()
}

func activePort(st settings.Settings) int {
	if st.Port > 0 {
		return st.Port
	}
	return settings.DefaultPort
}

func selfRSSBytes() int64 {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) < 2 {
		return 0
	}
	pages, err := strconv.ParseInt(f[1], 10, 64)
	if err != nil || pages <= 0 {
		return 0
	}
	return pages * int64(os.Getpagesize())
}
