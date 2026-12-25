//go:build linux

package androiddns

import (
	"os"
	"strings"
)

const (
	androidApexCACerts   = "/apex/com.android.conscrypt/cacerts"
	androidSystemCACerts = "/system/etc/security/cacerts"
	androidUserCACerts   = "/data/misc/keychain/certs-added"
)

// installCACerts sets SSL_CERT_DIR on Android 14+ when Conscrypt's APEX cert
// directory exists and the caller has not overridden certificate paths.
// Go's crypto/x509/root_linux.go checks legacy Android paths only.
func installCACerts() {
	if os.Getenv("SSL_CERT_DIR") != "" || os.Getenv("SSL_CERT_FILE") != "" {
		return
	}
	if dirs := caCertDirs(dirExists); dirs != "" {
		_ = os.Setenv("SSL_CERT_DIR", dirs)
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// caCertDirs returns the colon-separated Android CA directories when the
// Android 14+ Conscrypt APEX directory is present, or "" to keep Go's default.
func caCertDirs(exists func(string) bool) string {
	if !exists(androidApexCACerts) {
		return ""
	}
	var dirs []string
	for _, d := range []string{androidApexCACerts, androidSystemCACerts, androidUserCACerts} {
		if exists(d) {
			dirs = append(dirs, d)
		}
	}
	return strings.Join(dirs, ":")
}
