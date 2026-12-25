//go:build linux

package androiddns

import (
	"os"
	"testing"
)

func TestCACertDirs(t *testing.T) {
	cases := []struct {
		name   string
		exists map[string]bool
		want   string
	}{
		{
			name: "android 14+ apex, legacy and user dirs",
			exists: map[string]bool{
				androidApexCACerts:   true,
				androidSystemCACerts: true,
				androidUserCACerts:   true,
			},
			want: androidApexCACerts + ":" + androidSystemCACerts + ":" + androidUserCACerts,
		},
		{
			name: "android 14+ apex only",
			exists: map[string]bool{
				androidApexCACerts: true,
			},
			want: androidApexCACerts,
		},
		{
			name: "android 14+ apex and system without user certs",
			exists: map[string]bool{
				androidApexCACerts:   true,
				androidSystemCACerts: true,
			},
			want: androidApexCACerts + ":" + androidSystemCACerts,
		},
		{
			name: "legacy android without apex keeps Go default",
			exists: map[string]bool{
				androidSystemCACerts: true,
				androidUserCACerts:   true,
			},
			want: "",
		},
		{
			name:   "no android cert dirs",
			exists: map[string]bool{},
			want:   "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := caCertDirs(func(p string) bool { return tc.exists[p] })
			if got != tc.want {
				t.Fatalf("caCertDirs() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInstallCACertsPreservesUserEnv(t *testing.T) {
	t.Setenv("SSL_CERT_DIR", "/custom/certs")
	t.Setenv("SSL_CERT_FILE", "")
	installCACerts()
	if got := os.Getenv("SSL_CERT_DIR"); got != "/custom/certs" {
		t.Fatalf("SSL_CERT_DIR overridden: got %q", got)
	}

	t.Setenv("SSL_CERT_DIR", "")
	t.Setenv("SSL_CERT_FILE", "/custom/ca.pem")
	installCACerts()
	if got := os.Getenv("SSL_CERT_DIR"); got != "" {
		t.Fatalf("SSL_CERT_DIR set despite SSL_CERT_FILE: got %q", got)
	}
}
