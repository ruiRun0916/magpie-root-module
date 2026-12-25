package androidgw

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/edit"
)

// Config holds Android-specific lightweight gateway settings persisted beside
// settings.json in android-gateway.json (0600).
type Config struct {
	HotspotOnly bool `json:"hotspotOnly,omitempty"`
}

func configPath() string {
	return filepath.Join(appdir.Config(), "android-gateway.json")
}

// LoadConfig reads android-gateway.json, returning safe defaults when missing
// and failing closed to HotspotOnly=true if the file cannot be read or parsed.
func LoadConfig() Config {
	cfg, _ := LoadConfigChecked()
	return cfg
}

// LoadConfigChecked reads android-gateway.json and reports whether it failed to parse.
func LoadConfigChecked() (Config, error) {
	b, err := os.ReadFile(configPath())
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{HotspotOnly: true}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{HotspotOnly: true}, err
	}
	return cfg, nil
}

// SaveConfig writes android-gateway.json atomically with mode 0600.
func SaveConfig(cfg Config) error {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := edit.WriteAtomic(p, b); err != nil {
		return err
	}
	return os.Chmod(p, 0o600)
}
