package gateway

import (
	"cmp"
	"errors"
	"net"
	"os"
	"slices"
	"strings"
	"sync/atomic"
)

// NetworkEndpoint describes one reachable IPv4 interface address for the gateway.
type NetworkEndpoint struct {
	Interface string `json:"interface"`
	IP        string `json:"ip"`
	URL       string `json:"url"`
	Kind      string `json:"kind"` // "hotspot", "usb_tether", "wifi", "tailscale", "other"
}

// HotspotClient is an active client entry observed in /proc/net/arp on a hotspot
// or tether interface.
type HotspotClient struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Interface string `json:"interface"`
}

// PeerFilter optionally restricts remote gateway callers by peer IP.
// It is nil by default so desktop/server behavior is unchanged.
var PeerFilter atomic.Pointer[func(net.IP) error]

// SetPeerFilter installs or clears PeerFilter.
func SetPeerFilter(fn func(net.IP) error) {
	if fn == nil {
		PeerFilter.Store(nil)
		return
	}
	f := fn
	PeerFilter.Store(&f)
}

var (
	// arpTable reads Linux/Android's IPv4 ARP table; overridden in tests.
	arpTable = func() string {
		b, _ := os.ReadFile("/proc/net/arp")
		return string(b)
	}
	// hostIPNets returns active non-loopback IPv4 subnets with their interface names.
	hostIPNets = func() []ifaceNet {
		var out []ifaceNet
		ifs, _ := net.Interfaces()
		for _, i := range ifs {
			if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := i.Addrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
					out = append(out, ifaceNet{Name: i.Name, Net: n})
				}
			}
		}
		return out
	}
)

type ifaceNet struct {
	Name string
	Net  *net.IPNet
}

func hasDigitsSuffix(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	return ok && rest != "" && strings.Trim(rest, "0123456789") == ""
}

// cellularIface reports whether name is an Android cellular data or internal
// modem/radio interface whose address should not be advertised or allowed for
// local/hotspot sharing.
func cellularIface(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{
		"rmnet", "r_rmnet", "v4-rmnet",
		"ccmni", "cc2mni", "ccemni",
		"seth_lte", "pdp", "umts_router",
		"svnet", "hisi_rmnet", "dummy",
		"p2p", "aware_data", "epdg", "iwlan",
	} {
		if n == p || strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// hotspotIface reports whether name is an Android Wi-Fi/Bluetooth hotspot interface.
func hotspotIface(name string) bool {
	n := strings.ToLower(name)
	if hasDigitsSuffix(n, "ap") || hasDigitsSuffix(n, "sap") {
		return true
	}
	for _, p := range []string{"ap_br_", "swlan", "softap", "tether"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return n == "bt-pan" || n == "wlan1" || n == "wlan2"
}

// usbTetherIface reports whether name is an Android USB tethering interface.
func usbTetherIface(name string) bool {
	n := strings.ToLower(name)
	if strings.HasPrefix(n, "rndis") {
		return true
	}
	return hasDigitsSuffix(n, "usb") || hasDigitsSuffix(n, "ncm")
}

func isSingleRadioHotspotIP(ip net.IP) bool {
	ip4 := ip.To4()
	return ip4 != nil && ip4[0] == 192 && ip4[1] == 168 && ip4[2] == 43 && ip4[3] == 1
}

func classifyIface(name string, ip net.IP, hasDedicatedHotspot bool) string {
	switch {
	case hotspotIface(name):
		return "hotspot"
	case usbTetherIface(name):
		return "usb_tether"
	case !hasDedicatedHotspot && strings.HasPrefix(strings.ToLower(name), "wlan") && isSingleRadioHotspotIP(ip):
		return "hotspot"
	case isTailscaleIP(ip) || strings.HasPrefix(strings.ToLower(name), "tailscale"):
		return "tailscale"
	case strings.HasPrefix(strings.ToLower(name), "wlan") || strings.HasPrefix(strings.ToLower(name), "wl"):
		return "wifi"
	default:
		return "other"
	}
}

func isTailscaleIP(ip net.IP) bool {
	return sharedRanges[0].Contains(ip)
}

func endpointRank(kind string) int {
	switch kind {
	case "hotspot":
		return 0
	case "usb_tether":
		return 1
	case "wifi":
		return 2
	case "tailscale":
		return 3
	default:
		return 4
	}
}

// NetworkEndpoints returns non-cellular reachable IPv4 endpoints sorted with
// hotspot and tether interfaces first.
func NetworkEndpoints() []NetworkEndpoint {
	return networkEndpointsAt(hostAddrs(), Scheme(), Port())
}

func networkEndpointsAt(as []ifaceAddr, scheme, port string) []NetworkEndpoint {
	hasDedicatedHotspot := false
	for _, a := range as {
		if hotspotIface(a.Name) && a.IP.To4() != nil && !a.IP.IsLoopback() && !a.IP.IsLinkLocalUnicast() {
			hasDedicatedHotspot = true
			break
		}
	}
	var out []NetworkEndpoint
	for _, a := range as {
		if hostOnlyBridge(a.Name) || cellularIface(a.Name) {
			continue
		}
		if a.IP.To4() == nil || a.IP.IsLoopback() || a.IP.IsLinkLocalUnicast() || fakeIP(a.IP) {
			continue
		}
		kind := classifyIface(a.Name, a.IP, hasDedicatedHotspot)
		ip := a.IP.String()
		out = append(out, NetworkEndpoint{
			Interface: a.Name,
			IP:        ip,
			URL:       scheme + "://" + net.JoinHostPort(ip, port),
			Kind:      kind,
		})
	}
	slices.SortStableFunc(out, func(a, b NetworkEndpoint) int {
		if c := cmp.Compare(endpointRank(a.Kind), endpointRank(b.Kind)); c != 0 {
			return c
		}
		return cmp.Compare(a.Interface, b.Interface)
	})
	return out
}

// HotspotClients reads active IPv4 clients connected to hotspot or tether
// interfaces from /proc/net/arp.
func HotspotClients() []HotspotClient {
	return parseARPTable(arpTable(), hostIPNets())
}

func parseARPTable(table string, nets []ifaceNet) []HotspotClient {
	hasDedicatedHotspot := false
	for _, n := range nets {
		if hotspotIface(n.Name) {
			hasDedicatedHotspot = true
			break
		}
	}
	var out []HotspotClient
	for _, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 || f[0] == "IP" {
			continue
		}
		ip, flags, mac, dev := f[0], f[2], f[3], f[5]
		if flags == "0x0" || flags == "0" || mac == "00:00:00:00:00:00" {
			continue
		}
		parsed := net.ParseIP(ip)
		if parsed == nil || parsed.To4() == nil {
			continue
		}
		ip4 := parsed.To4()
		allowed := hotspotIface(dev) || usbTetherIface(dev)
		if !allowed && !hasDedicatedHotspot && strings.HasPrefix(strings.ToLower(dev), "wlan") && ip4[0] == 192 && ip4[1] == 168 && ip4[2] == 43 {
			allowed = true
		}
		if !allowed {
			continue
		}
		out = append(out, HotspotClient{IP: ip, MAC: mac, Interface: dev})
	}
	return out
}

var (
	errHotspotOnlyPeer = errors.New("magpie hotspot sharing only allows devices connected to this phone's hotspot")
	errCellularPeer    = errors.New("magpie does not accept requests from cellular interfaces")
)

// PeerSubnetMatcher returns a PeerFilter function that restricts remote peers
// to hotspot/tether subnets when hotspotOnly is true, and always blocks
// cellular interface subnets.
func PeerSubnetMatcher(hotspotOnly bool) func(net.IP) error {
	return func(ip net.IP) error {
		return checkPeerSubnets(ip, hotspotOnly, hostIPNets())
	}
}

func checkPeerSubnets(ip net.IP, hotspotOnly bool, nets []ifaceNet) error {
	if ip == nil {
		if hotspotOnly {
			return errHotspotOnlyPeer
		}
		return nil
	}
	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
	}
	hasDedicatedHotspot := false
	for _, n := range nets {
		if hotspotIface(n.Name) {
			hasDedicatedHotspot = true
			break
		}
	}
	for _, n := range nets {
		if cellularIface(n.Name) && n.Net != nil && n.Net.Contains(ip) {
			return errCellularPeer
		}
	}
	if !hotspotOnly {
		return nil
	}
	for _, n := range nets {
		if n.Net == nil || !n.Net.Contains(ip) {
			continue
		}
		if hotspotIface(n.Name) || usbTetherIface(n.Name) {
			return nil
		}
		if !hasDedicatedHotspot && strings.HasPrefix(strings.ToLower(n.Name), "wlan") && isSingleRadioHotspotIP(n.Net.IP) {
			return nil
		}
	}
	return errHotspotOnlyPeer
}
