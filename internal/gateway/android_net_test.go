package gateway

import (
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

func TestAndroidInterfaceClassifiers(t *testing.T) {
	for _, n := range []string{"rmnet_data0", "rmnet0", "r_rmnet_data1", "v4-rmnet_data0", "ccmni0", "cc2mni1", "ccemni0", "seth_lte0", "pdp0", "umts_router0", "svnet0", "hisi_rmnet0", "dummy0", "p2p0", "aware_data0", "epdg0", "iwlan0"} {
		if !cellularIface(n) {
			t.Errorf("cellularIface(%q) = false, want true", n)
		}
	}
	for _, n := range []string{"wlan0", "wlan1", "ap0", "swlan0", "rndis0", "usb0", "eth0", "tailscale0"} {
		if cellularIface(n) {
			t.Errorf("cellularIface(%q) = true, want false", n)
		}
	}

	for _, n := range []string{"ap0", "ap1", "ap_br_wlan2", "swlan0", "softap0", "sap0", "tether0", "bt-pan", "wlan1", "wlan2"} {
		if !hotspotIface(n) {
			t.Errorf("hotspotIface(%q) = false, want true", n)
		}
	}
	for _, n := range []string{"wlan0", "app0", "eth0", "rndis0", "rmnet_data0"} {
		if hotspotIface(n) {
			t.Errorf("hotspotIface(%q) = true, want false", n)
		}
	}

	for _, n := range []string{"rndis0", "rndis_bam0", "usb0", "ncm0"} {
		if !usbTetherIface(n) {
			t.Errorf("usbTetherIface(%q) = false, want true", n)
		}
	}
	for _, n := range []string{"wlan0", "ap0", "usblp", "usbmon0"} {
		if usbTetherIface(n) {
			t.Errorf("usbTetherIface(%q) = true, want false", n)
		}
	}
}

func TestLANHostsExcludesAndroidCellular(t *testing.T) {
	t.Setenv("MAGPIE_PUBLIC_URL", "")
	t.Setenv("MAGPIE_ADDR", "")
	ifacesAre(t, []ifaceAddr{
		{"rmnet_data0", net.ParseIP("10.22.33.44")},
		{"ccmni0", net.ParseIP("10.99.88.77")},
		{"ap0", net.ParseIP("192.168.43.1")},
		{"wlan0", net.ParseIP("192.168.1.5")},
	})
	want := []string{"192.168.43.1", "192.168.1.5"}
	if got := LANHosts(); !slices.Equal(got, want) {
		t.Fatalf("LANHosts() = %v, want %v", got, want)
	}
}

func TestNetworkEndpointsOrderAndClassification(t *testing.T) {
	as := []ifaceAddr{
		{"rmnet_data0", net.ParseIP("10.22.33.44")},
		{"tailscale0", net.ParseIP("100.88.1.2")},
		{"wlan0", net.ParseIP("192.168.1.5")},
		{"rndis0", net.ParseIP("192.168.42.129")},
		{"ap0", net.ParseIP("192.168.43.1")},
		{"eth0", net.ParseIP("192.168.10.2")},
		{"docker0", net.ParseIP("172.17.0.1")},
	}
	got := networkEndpointsAt(as, "http", "3425")
	wantKinds := []string{"hotspot", "usb_tether", "wifi", "tailscale", "other"}
	if len(got) != len(wantKinds) {
		t.Fatalf("got %d endpoints: %+v", len(got), got)
	}
	for i, wk := range wantKinds {
		if got[i].Kind != wk {
			t.Errorf("endpoint[%d] = %+v, want kind %q", i, got[i], wk)
		}
	}
	if got[0].URL != "http://192.168.43.1:3425" || got[0].Interface != "ap0" {
		t.Errorf("first endpoint = %+v", got[0])
	}

	// Single-radio hotspot fallback: wlan0 with 192.168.43.1 and no ap0/swlan*.
	single := networkEndpointsAt([]ifaceAddr{{"wlan0", net.ParseIP("192.168.43.1")}}, "http", "3425")
	if len(single) != 1 || single[0].Kind != "hotspot" {
		t.Fatalf("single-radio wlan0 = %+v, want kind hotspot", single)
	}
}

func mustCIDR(t *testing.T, s string) *net.IPNet {
	t.Helper()
	ip, n, err := net.ParseCIDR(s)
	if err != nil {
		t.Fatal(err)
	}
	n.IP = ip
	return n
}

func TestParseARPTable(t *testing.T) {
	table := strings.Join([]string{
		"IP address       HW type     Flags       HW address            Mask     Device",
		"192.168.43.10    0x1         0x2         aa:bb:cc:dd:ee:01     *        ap0",
		"192.168.43.11    0x1         0x0         aa:bb:cc:dd:ee:02     *        ap0",
		"192.168.43.12    0x1         0x2         00:00:00:00:00:00     *        ap0",
		"192.168.1.20     0x1         0x2         aa:bb:cc:dd:ee:03     *        wlan0",
		"192.168.42.55    0x1         0x2         aa:bb:cc:dd:ee:04     *        rndis0",
	}, "\n")
	nets := []ifaceNet{
		{Name: "ap0", Net: mustCIDR(t, "192.168.43.1/24")},
		{Name: "wlan0", Net: mustCIDR(t, "192.168.1.5/24")},
		{Name: "rndis0", Net: mustCIDR(t, "192.168.42.129/24")},
	}
	got := parseARPTable(table, nets)
	if len(got) != 2 {
		t.Fatalf("parseARPTable got %d clients: %+v", len(got), got)
	}
	if got[0].IP != "192.168.43.10" || got[0].Interface != "ap0" {
		t.Errorf("got[0] = %+v", got[0])
	}
	if got[1].IP != "192.168.42.55" || got[1].Interface != "rndis0" {
		t.Errorf("got[1] = %+v", got[1])
	}
}

func TestPeerFilterInLanGuard(t *testing.T) {
	wasNets := hostIPNets
	t.Cleanup(func() {
		hostIPNets = wasNets
		SetPeerFilter(nil)
	})
	hostIPNets = func() []ifaceNet {
		return []ifaceNet{
			{Name: "rmnet_data0", Net: mustCIDR(t, "10.22.33.44/24")},
			{Name: "ap0", Net: mustCIDR(t, "192.168.43.1/24")},
			{Name: "wlan0", Net: mustCIDR(t, "192.168.1.5/24")},
		}
	}
	s := settings.Load()
	s.LAN = true
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	SetPeerFilter(PeerSubnetMatcher(true))

	// Check pure matcher semantics for cellular vs wifi vs hotspot.
	if err := (*PeerFilter.Load())(net.ParseIP("10.22.33.99")); err == nil {
		t.Error("expected cellular peer to be blocked")
	}
	if err := (*PeerFilter.Load())(net.ParseIP("192.168.1.50")); err == nil {
		t.Error("expected wifi peer to be blocked in hotspot-only mode")
	}
	if err := (*PeerFilter.Load())(net.ParseIP("192.168.43.10")); err != nil {
		t.Errorf("expected hotspot peer to be allowed: %v", err)
	}

	// Check lanGuard integration directly.
	reached := false
	h := lanGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	}))

	reqBlocked := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	reqBlocked.RemoteAddr = "192.168.1.50:54321"
	rwBlocked := httptest.NewRecorder()
	h.ServeHTTP(rwBlocked, reqBlocked)
	if rwBlocked.Code != http.StatusForbidden || reached || !strings.Contains(rwBlocked.Body.String(), "hotspot") {
		t.Fatalf("wifi peer in hotspot-only mode: code=%d reached=%v body=%q", rwBlocked.Code, reached, rwBlocked.Body.String())
	}

	// Hotspot peer passes PeerFilter (reaches caller auth step, returning 401 without a key instead of 403).
	reqHotspot := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	reqHotspot.RemoteAddr = "192.168.43.10:54321"
	rwHotspot := httptest.NewRecorder()
	h.ServeHTTP(rwHotspot, reqHotspot)
	if rwHotspot.Code == http.StatusForbidden {
		t.Fatalf("hotspot peer unexpectedly blocked by PeerFilter: code=%d body=%q", rwHotspot.Code, rwHotspot.Body.String())
	}

	// With hotspotOnly=false, Wi-Fi is allowed past PeerFilter while cellular is still blocked.
	SetPeerFilter(PeerSubnetMatcher(false))
	if err := (*PeerFilter.Load())(net.ParseIP("192.168.1.50")); err != nil {
		t.Errorf("expected wifi peer allowed when hotspotOnly=false: %v", err)
	}
	if err := (*PeerFilter.Load())(net.ParseIP("10.22.33.99")); err == nil {
		t.Error("expected cellular peer blocked even when hotspotOnly=false")
	}
}
