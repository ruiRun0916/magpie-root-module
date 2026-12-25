package androidgw

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type fwCall struct {
	bin  string
	args []string
}

func withMockFW(t *testing.T, android bool, euid int, bins map[string]string, run func(bin string, args ...string) ([]byte, error)) {
	t.Helper()
	oldRunner := cmdRunner
	oldLook := lookPath
	oldEuid := getEuid
	oldAndroid := isAndroidOS
	oldTracked := trackedPorts
	cmdRunner = run
	lookPath = func(name string) (string, error) {
		if p, ok := bins[name]; ok {
			return p, nil
		}
		return "", errors.New("not found")
	}
	getEuid = func() int { return euid }
	isAndroidOS = func() bool { return android }
	trackedPorts = map[string]int{}
	t.Cleanup(func() {
		cmdRunner = oldRunner
		lookPath = oldLook
		getEuid = oldEuid
		isAndroidOS = oldAndroid
		trackedPorts = oldTracked
	})
}

func TestSyncFirewallGuards(t *testing.T) {
	var calls []fwCall
	run := func(bin string, args ...string) ([]byte, error) {
		calls = append(calls, fwCall{bin: bin, args: slices.Clone(args)})
		return nil, nil
	}

	withMockFW(t, true, 0, map[string]string{"iptables": "/system/bin/iptables"}, run)
	st := SyncFirewall(true, 3425, true, true)
	if st.Available || st.Active || st.Mode != "disabled" || len(calls) != 0 {
		t.Fatalf("disabled: got %+v, calls=%d", st, len(calls))
	}

	withMockFW(t, false, 0, map[string]string{"iptables": "/usr/sbin/iptables"}, run)
	st = SyncFirewall(true, 3425, true, false)
	if st.Available || st.Active || st.Mode != "off" || len(calls) != 0 {
		t.Fatalf("non-android: got %+v, calls=%d", st, len(calls))
	}

	withMockFW(t, true, 2000, map[string]string{"iptables": "/system/bin/iptables"}, run)
	st = SyncFirewall(true, 3425, true, false)
	if st.Available || st.Active || st.Mode != "off" || len(calls) != 0 {
		t.Fatalf("non-root: got %+v, calls=%d", st, len(calls))
	}

	withMockFW(t, true, 0, map[string]string{}, run)
	st = SyncFirewall(true, 3425, true, false)
	if st.Available || st.Active || st.Mode != "off" || len(calls) != 0 {
		t.Fatalf("no iptables: got %+v, calls=%d", st, len(calls))
	}

	withMockFW(t, true, 0, map[string]string{"iptables": "/system/bin/iptables"}, run)
	st = SyncFirewall(true, 0, true, false)
	if !st.Available || st.Active || st.Error == "" {
		t.Fatalf("invalid port: got %+v", st)
	}
}

func TestSyncFirewallModesPortChangeAndClear(t *testing.T) {
	var calls []fwCall
	run := func(bin string, args ...string) ([]byte, error) {
		calls = append(calls, fwCall{bin: bin, args: slices.Clone(args)})
		if slices.Contains(args, "-C") {
			return nil, errors.New("not present")
		}
		if slices.Contains(args, "-S") {
			return []byte("-P INPUT ACCEPT\n-A INPUT -p tcp -m tcp --dport 4444 -j MAGPIE_IN\n"), nil
		}
		return nil, nil
	}
	bins := map[string]string{
		"iptables":  "/system/bin/iptables",
		"ip6tables": "/system/bin/ip6tables",
	}
	withMockFW(t, true, 0, bins, run)

	// ON: hotspot-only (drops anything after lo + hotspot ifaces)
	st := SyncFirewall(true, 3425, true, false)
	if !st.Available || !st.Active || st.Mode != "hotspot" || st.Error != "" {
		t.Fatalf("hotspot mode: got %+v", st)
	}
	var sawDrop, sawWlanAny, sawSingleRadioV4, sawSingleRadioV6, sawJump3425, sawV6 bool
	for _, c := range calls {
		joined := strings.Join(c.args, " ")
		if c.bin == "/system/bin/ip6tables" {
			sawV6 = true
		}
		if joined == "-w 5 -A MAGPIE_IN -j DROP" {
			sawDrop = true
		}
		if joined == "-w 5 -A MAGPIE_IN -i wlan+ -j ACCEPT" {
			sawWlanAny = true
		}
		if joined == "-w 5 -A MAGPIE_IN -i wlan+ -s 192.168.43.0/24 -j ACCEPT" {
			if c.bin == "/system/bin/ip6tables" {
				sawSingleRadioV6 = true
			} else {
				sawSingleRadioV4 = true
			}
		}
		if joined == "-w 5 -I INPUT 1 -p tcp --dport 3425 -j MAGPIE_IN" {
			sawJump3425 = true
		}
	}
	if !sawDrop || sawWlanAny || !sawSingleRadioV4 || sawSingleRadioV6 || !sawJump3425 || !sawV6 {
		t.Fatalf("hotspot rules wrong: drop=%v wlanAny=%v singleV4=%v singleV6=%v jump=%v v6=%v", sawDrop, sawWlanAny, sawSingleRadioV4, sawSingleRadioV6, sawJump3425, sawV6)
	}

	// ON: local mode (hotspot + wifi/eth, drops cellular, no catch-all DROP)
	calls = nil
	st = SyncFirewall(true, 4444, false, false)
	if !st.Available || !st.Active || st.Mode != "local" {
		t.Fatalf("local mode: got %+v", st)
	}
	var sawDelOld, sawWlanLocal, sawCellularDrop, sawCatchAll bool
	for _, c := range calls {
		joined := strings.Join(c.args, " ")
		if joined == "-w 5 -D INPUT -p tcp --dport 3425 -j MAGPIE_IN" {
			sawDelOld = true
		}
		if strings.Contains(joined, "-i wlan+ -j ACCEPT") {
			sawWlanLocal = true
		}
		if strings.Contains(joined, "-i rmnet+ -j DROP") {
			sawCellularDrop = true
		}
		if joined == "-w 5 -A MAGPIE_IN -j DROP" {
			sawCatchAll = true
		}
	}
	if !sawDelOld || !sawWlanLocal || !sawCellularDrop || sawCatchAll {
		t.Fatalf("local/port-change rules wrong: delOld=%v wlan=%v cell=%v catchAll=%v", sawDelOld, sawWlanLocal, sawCellularDrop, sawCatchAll)
	}

	// Clear removes jump rules from -S INPUT and deletes MAGPIE_IN.
	calls = nil
	st = ClearFirewall()
	if !st.Available || st.Active || st.Mode != "off" {
		t.Fatalf("clear: got %+v", st)
	}
	var sawDetachFromS, sawFlush, sawDelete bool
	for _, c := range calls {
		joined := strings.Join(c.args, " ")
		if strings.HasPrefix(joined, "-w 5 -D INPUT -p tcp -m tcp --dport 4444 -j MAGPIE_IN") {
			sawDetachFromS = true
		}
		if joined == "-w 5 -F MAGPIE_IN" {
			sawFlush = true
		}
		if joined == "-w 5 -X MAGPIE_IN" {
			sawDelete = true
		}
	}
	if !sawDetachFromS || !sawFlush || !sawDelete {
		t.Fatalf("clear rules wrong: detach=%v flush=%v delete=%v", sawDetachFromS, sawFlush, sawDelete)
	}
}
