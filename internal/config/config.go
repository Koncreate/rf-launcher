// Package config holds the launcher's local configuration (spec §8, §18, §19).
//
// The launcher is intentionally stateless except for local installation
// metadata; config is the only persisted local state and never stores
// passwords (§18).
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// General mirrors spec §19 General.
type General struct {
	LaunchOnStartup bool   `json:"launch_on_startup"`
	AutoUpdate      bool   `json:"auto_update"`
	CloseToTray     bool   `json:"close_to_tray"`
	Theme           string `json:"theme"`
}

// Downloads mirrors spec §19 Downloads.
type Downloads struct {
	DownloadLimit     int `json:"download_limit"`     // KB/s, 0 = unlimited
	ParallelDownloads int `json:"parallel_downloads"` // 1..16
	CacheSize         int `json:"cache_size"`         // MB
}

// Game mirrors spec §19 Game.
type Game struct {
	LaunchArguments string `json:"launch_arguments"`
	GraphicsPreset  string `json:"graphics_preset"`
	VerifyOnStartup bool   `json:"verify_on_startup"`
}

// Advanced mirrors spec §19 Advanced.
type Advanced struct {
	LogLevel    string `json:"log_level"` // debug|info|warn|error
	CrashUpload bool   `json:"crash_upload"`
}

// Config is the full persisted configuration document.
type Config struct {
	General   General   `json:"general"`
	Downloads Downloads `json:"downloads"`
	Game      Game      `json:"game"`
	Advanced  Advanced  `json:"advanced"`
}

// Default returns a sane default configuration.
func Default() Config {
	return Config{
		General: General{
			LaunchOnStartup: false,
			AutoUpdate:      true,
			CloseToTray:     true,
			Theme:           "dark",
		},
		Downloads: Downloads{
			DownloadLimit:     0,
			ParallelDownloads: 4,
			CacheSize:         2048,
		},
		Game: Game{
			LaunchArguments: "",
			GraphicsPreset:  "high",
			VerifyOnStartup: true,
		},
		Advanced: Advanced{
			LogLevel:    "info",
			CrashUpload: false,
		},
	}
}

// Load reads config from path. On missing file it writes and returns Default.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := Default()
			if werr := Save(path, cfg); werr != nil {
				return cfg, werr
			}
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// Save atomically writes config as pretty JSON.
func Save(path string, cfg Config) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("mkdir config: %w", err)
		}
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return os.Rename(tmp, path)
}
