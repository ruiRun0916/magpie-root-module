package androidgw

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/proc"
)

const firewallChain = "MAGPIE_IN"

// FirewallState describes the live root iptables/ip6tables protection state.
type FirewallState struct {
	Available bool   `json:"available"`
	Active    bool   `json:"active"`
	Mode      string `json:"mode"` // "off", "hotspot", "local", "disabled"
	Error     string `json:"error,omitempty"`
}

var (
	firewallMu sync.Mutex
	cmdRunner  = func(bin string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return proc.CommandContext(ctx, bin, args...).CombinedOutput()
	}
	lookPath     = exec.LookPath
	getEuid      = os.Geteuid
	isAndroidOS  = func() bool { return runtime.GOOS == "android" }
	trackedPorts = map[string]int{}
)

var hotspotIfacesFW = []string{
	"ap+", "swlan+", "softap+", "sap+", "ap_br_+", "tether+",
	"rndis+", "usb+", "ncm+", "bt-pan", "wlan1", "wlan2",
}

var localIfacesFW = []string{
	"wlan+", "eth+", "tailscale+",
}

var cellularIfacesFW = []string{
	"rmnet+", "r_rmnet+", "v4-rmnet+",
	"ccmni+", "cc2mni+", "ccemni+",
	"seth_lte+", "pdp+",
}

// ClearFirewall removes MAGPIE_IN rules from iptables and ip6tables idempotently.
func ClearFirewall() FirewallState {
	return SyncFirewall(false, 0, false, false)
}

// SyncFirewall reconciles the MAGPIE_IN chain in iptables and ip6tables on a
// rooted Android device. Non-root hosts, disabled mode, and missing iptables
// return cleanly with Available=false so gateway startup never fails.
func SyncFirewall(enabled bool, port int, hotspotOnly bool, disabled bool) FirewallState {
	firewallMu.Lock()
	defer firewallMu.Unlock()

	if disabled {
		return FirewallState{Available: false, Active: false, Mode: "disabled"}
	}
	if !isAndroidOS() || getEuid() != 0 {
		return FirewallState{Available: false, Active: false, Mode: "off"}
	}
	ipt, err := lookPath("iptables")
	if err != nil {
		return FirewallState{Available: false, Active: false, Mode: "off"}
	}
	type fwBin struct {
		path string
		isV6 bool
	}
	ipt6, _ := lookPath("ip6tables")
	bins := []fwBin{{path: ipt, isV6: false}}
	if ipt6 != "" {
		bins = append(bins, fwBin{path: ipt6, isV6: true})
	}

	if !enabled {
		var errs []string
		for _, b := range bins {
			if err := detachAndDeleteChain(b.path); err != nil {
				errs = append(errs, err.Error())
			}
			delete(trackedPorts, b.path)
		}
		st := FirewallState{Available: true, Active: false, Mode: "off"}
		if len(errs) > 0 {
			st.Error = strings.Join(errs, "; ")
		}
		return st
	}

	if port <= 0 || port > 65535 {
		return FirewallState{Available: true, Active: false, Mode: "off", Error: fmt.Sprintf("invalid port %d", port)}
	}
	portStr := strconv.Itoa(port)
	mode := "local"
	if hotspotOnly {
		mode = "hotspot"
	}

	var errs []string
	for _, b := range bins {
		if err := applyChain(b.path, b.isV6, port, portStr, hotspotOnly); err != nil {
			errs = append(errs, err.Error())
		}
	}
	st := FirewallState{Available: true, Active: len(errs) == 0, Mode: mode}
	if len(errs) > 0 {
		st.Error = strings.Join(errs, "; ")
	}
	return st
}

func applyChain(bin string, isV6 bool, port int, portStr string, hotspotOnly bool) error {
	// Ensure chain exists, then flush it so rules match desired state cleanly.
	_, _ = cmdRunner(bin, "-w", "5", "-N", firewallChain)
	if out, err := cmdRunner(bin, "-w", "5", "-F", firewallChain); err != nil {
		return fmt.Errorf("%s flush %s: %w (%s)", bin, firewallChain, err, strings.TrimSpace(string(out)))
	}

	// Remove stale jump rules for a previous port if the user changed the port.
	if prev, ok := trackedPorts[bin]; ok && prev != port {
		ps := strconv.Itoa(prev)
		for i := 0; i < 4; i++ {
			if _, err := cmdRunner(bin, "-w", "5", "-D", "INPUT", "-p", "tcp", "--dport", ps, "-j", firewallChain); err != nil {
				break
			}
		}
	}

	rules := buildChainRules(hotspotOnly, isV6)
	for _, r := range rules {
		if out, err := cmdRunner(bin, r...); err != nil {
			return fmt.Errorf("%s rule %v: %w (%s)", bin, r, err, strings.TrimSpace(string(out)))
		}
	}

	// Ensure a single jump rule from INPUT to MAGPIE_IN.
	if _, err := cmdRunner(bin, "-w", "5", "-C", "INPUT", "-p", "tcp", "--dport", portStr, "-j", firewallChain); err != nil {
		if out, err := cmdRunner(bin, "-w", "5", "-I", "INPUT", "1", "-p", "tcp", "--dport", portStr, "-j", firewallChain); err != nil {
			return fmt.Errorf("%s insert jump: %w (%s)", bin, err, strings.TrimSpace(string(out)))
		}
	}
	trackedPorts[bin] = port
	return nil
}

func buildChainRules(hotspotOnly, isV6 bool) [][]string {
	rules := [][]string{
		{"-w", "5", "-A", firewallChain, "-i", "lo", "-j", "ACCEPT"},
	}
	for _, iface := range hotspotIfacesFW {
		rules = append(rules, []string{"-w", "5", "-A", firewallChain, "-i", iface, "-j", "ACCEPT"})
	}
	if !hotspotOnly {
		for _, iface := range localIfacesFW {
			rules = append(rules, []string{"-w", "5", "-A", firewallChain, "-i", iface, "-j", "ACCEPT"})
		}
	} else if !isV6 {
		// Allow single-radio Android hotspot subnet on wlan0 (PeerFilter still checks !hasDedicatedHotspot).
		rules = append(rules, []string{"-w", "5", "-A", firewallChain, "-i", "wlan+", "-s", "192.168.43.0/24", "-j", "ACCEPT"})
	}
	for _, iface := range cellularIfacesFW {
		rules = append(rules, []string{"-w", "5", "-A", firewallChain, "-i", iface, "-j", "DROP"})
	}
	if hotspotOnly {
		rules = append(rules, []string{"-w", "5", "-A", firewallChain, "-j", "DROP"})
	}
	return rules
}

func detachAndDeleteChain(bin string) error {
	// Detach any jump rules matching our chain by inspecting INPUT rules (-S).
	if out, err := cmdRunner(bin, "-w", "5", "-S", "INPUT"); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 4 && fields[0] == "-A" && fields[1] == "INPUT" && strings.Contains(line, "-j "+firewallChain) {
				del := append([]string{"-w", "5", "-D"}, fields[1:]...)
				_, _ = cmdRunner(bin, del...)
			}
		}
	}
	if prev, ok := trackedPorts[bin]; ok && prev > 0 {
		ps := strconv.Itoa(prev)
		for i := 0; i < 4; i++ {
			if _, err := cmdRunner(bin, "-w", "5", "-D", "INPUT", "-p", "tcp", "--dport", ps, "-j", firewallChain); err != nil {
				break
			}
		}
	}
	_, _ = cmdRunner(bin, "-w", "5", "-F", firewallChain)
	_, _ = cmdRunner(bin, "-w", "5", "-X", firewallChain)
	return nil
}
