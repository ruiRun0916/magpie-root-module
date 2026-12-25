package proc

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Windows' rundll32 is named by its path in the system folder: by its bare
// name a PATHEXT without .EXE (WSL passed one on as ".CPL") found nothing,
// and the sign-in's page never opened (#2043, xiaobaifly7).
func TestBrowserNamesRundll32ByItsPath(t *testing.T) {
	url := "https://mcp.cloudflare.com/authorize?state=a&b=c"
	name, args := browserCommand("windows", `C:\WINDOWS`, url)
	if want := filepath.Join(`C:\WINDOWS`, "System32", "rundll32.exe"); name != want {
		t.Fatalf("launcher %q, want %q", name, want)
	}
	if len(args) != 2 || args[0] != "url.dll,FileProtocolHandler" || args[1] != url {
		t.Fatalf("args %q", args)
	}
	// no SystemRoot to go by: the bare name, as before
	if name, _ := browserCommand("windows", "", url); name != "rundll32" {
		t.Fatalf("without SystemRoot: %q", name)
	}
	for goos, want := range map[string]string{"darwin": "open", "linux": "xdg-open", "android": "termux-open-url"} {
		if name, args := browserCommand(goos, "", url); name != want || len(args) != 1 || args[0] != url {
			t.Errorf("%s: %q %q", goos, name, args)
		}
	}
}

// BROWSER names the browser a page opens in, as xdg-open and Python read
// it: the first command found, %s for the url, none for no browser. A
// sign-in's page opened in the default browser, signed in to another
// account, and four sign-ins all landed on that one (#8763).
func TestBrowserIsTheOneBrowserNames(t *testing.T) {
	url := "https://example.test/device?code=AB-CD"
	// a program's path with a space in it, as Windows' Program Files
	spaced := filepath.Join(string(filepath.Separator)+"opt", "My Browser", "browser")
	have := map[string]bool{"wslview": true, "firefox": true, spaced: true}
	look := func(name string) (string, error) {
		if have[name] {
			return name, nil
		}
		return "", errors.New("not found")
	}
	list := func(xs ...string) string { return strings.Join(xs, string(filepath.ListSeparator)) }
	for _, c := range []struct {
		env  string
		name string
		args []string
		ok   bool
	}{
		{"", "", nil, false},
		{"none", "", nil, true},
		{"wslview", "wslview", []string{url}, true},
		{"firefox --private-window", "firefox", []string{"--private-window", url}, true},
		{"firefox -P work %s", "firefox", []string{"-P", "work", url}, true},
		{list("nothere", "firefox"), "firefox", []string{url}, true},
		{"nothere --flag", "", nil, false},
		{spaced, spaced, []string{url}, true},
		{`"` + spaced + `"`, spaced, []string{url}, true},
	} {
		name, args, ok := userBrowser(c.env, url, look)
		if name != c.name || !slices.Equal(args, c.args) || ok != c.ok {
			t.Errorf("BROWSER=%q: %q %q %v, want %q %q %v", c.env, name, args, ok, c.name, c.args, c.ok)
		}
	}
}

// OpenBrowser goes by BROWSER: the page starts in the browser it names, and
// none starts nothing (#8763).
func TestOpenBrowserGoesByBROWSER(t *testing.T) {
	var started [][]string
	old := startBrowser
	startBrowser = func(cmd *exec.Cmd) error { started = append(started, cmd.Args); return nil }
	t.Cleanup(func() { startBrowser = old })
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	url := "https://example.test/device?code=AB-CD"
	t.Setenv("BROWSER", `"`+self+`"`)
	if err := OpenBrowser(url); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BROWSER", "none")
	if err := OpenBrowser(url); err != nil {
		t.Fatal(err)
	}
	if len(started) != 1 || started[0][len(started[0])-1] != url || filepath.Base(started[0][0]) != filepath.Base(self) {
		t.Fatalf("started %q, want only %s with the url", started, self)
	}
}

// A link that is a browser's switch is never handed to one: with BROWSER
// naming Chrome, "--gpu-launcher=…" (or "/gpu-launcher=…", a switch on
// Windows) from a sign-in's link would run a command. Nothing starts, by
// BROWSER or by the system's opener.
func TestOpenBrowserRefusesASwitch(t *testing.T) {
	var started [][]string
	old := startBrowser
	startBrowser = func(cmd *exec.Cmd) error { started = append(started, cmd.Args); return nil }
	t.Cleanup(func() { startBrowser = old })
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, browser := range []string{`"` + self + `"`, ""} {
		t.Setenv("BROWSER", browser)
		for _, u := range []string{"--gpu-launcher=/bin/sh -c id", "-a", "/gpu-launcher=calc.exe", "", "example.test/path"} {
			if err := OpenBrowser(u); err == nil {
				t.Errorf("BROWSER=%q: %q opened", browser, u)
			}
		}
	}
	if len(started) != 0 {
		t.Fatalf("started %q", started)
	}
	t.Setenv("BROWSER", `"`+self+`"`)
	for _, u := range []string{"https://example.test/a?b=-c", "cindy://import?x=1", "mailto:a@example.test"} {
		if err := OpenBrowser(u); err != nil {
			t.Fatalf("%q: %v", u, err)
		}
	}
	if len(started) != 3 {
		t.Fatalf("started %q, want the three links", started)
	}
}

func TestAndroidBrowserCommandFallback(t *testing.T) {
	url := "https://example.com/oauth?state=1"
	have := func(m map[string]string) func(string) (string, error) {
		return func(name string) (string, error) {
			if p, ok := m[name]; ok {
				return p, nil
			}
			return "", errors.New("not found")
		}
	}
	if name, args := androidBrowserCommand(url, have(map[string]string{"termux-open-url": "/data/data/com.termux/files/usr/bin/termux-open-url", "/system/bin/am": "/system/bin/am"})); name != "termux-open-url" || !slices.Equal(args, []string{url}) {
		t.Fatalf("with termux-open-url: got %q %q", name, args)
	}
	wantAM := []string{"start", "--user", "0", "-a", "android.intent.action.VIEW", "-d", url}
	if name, args := androidBrowserCommand(url, have(map[string]string{"/system/bin/am": "/system/bin/am"})); name != "/system/bin/am" || !slices.Equal(args, wantAM) {
		t.Fatalf("with /system/bin/am only: got %q %q", name, args)
	}
	if name, args := androidBrowserCommand(url, have(map[string]string{"am": "/system/bin/am"})); name != "/system/bin/am" || !slices.Equal(args, wantAM) {
		t.Fatalf("with am on PATH: got %q %q", name, args)
	}
	if name, args := androidBrowserCommand(url, have(map[string]string{})); name != "termux-open-url" || !slices.Equal(args, []string{url}) {
		t.Fatalf("with neither: got %q %q", name, args)
	}
}
