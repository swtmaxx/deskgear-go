package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds persisted user preferences for DeskGear.
type Config struct {
	Theme           string `json:"theme"`
	Alpha           int    `json:"alpha"`
	MinimizeToTray  bool   `json:"minimize_to_tray"`
	LowBatNotify    bool   `json:"low_bat_notify"`
	LowBatThreshold int    `json:"low_bat_threshold"`
	LowBatRepeatMin int    `json:"low_bat_repeat_min"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Theme:           "深邃黑",
		Alpha:           100,
		MinimizeToTray:  true,
		LowBatNotify:    true,
		LowBatThreshold: 20,
		LowBatRepeatMin: 5,
	}
}

// Sanitize clamps configuration fields into valid ranges.
func (c *Config) Sanitize() {
	if c.Theme != "深邃黑" && c.Theme != "午夜蓝" && c.Theme != "简约浅色" {
		c.Theme = "深邃黑"
	}
	if c.Alpha < 70 || c.Alpha > 100 {
		c.Alpha = 100
	}
	if c.LowBatThreshold <= 0 || c.LowBatThreshold > 50 {
		c.LowBatThreshold = 20
	}
	if c.LowBatRepeatMin < 0 {
		c.LowBatRepeatMin = 5
	}
}

// FilePath returns the path to DeskGear's config.json.
func FilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir, err = os.UserHomeDir()
		if err != nil || dir == "" {
			return "config.json"
		}
	}
	return filepath.Join(dir, "DeskGear", "config.json")
}

// Load reads config from disk (migrating from legacy vivo-tws-3e if present).
func Load() Config {
	cfg := Default()
	data, err := os.ReadFile(FilePath())
	if err != nil {
		if dir, e := os.UserConfigDir(); e == nil && dir != "" {
			data, err = os.ReadFile(filepath.Join(dir, "vivo-tws-3e", "config.json"))
		}
	}
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	cfg.Sanitize()
	return cfg
}

// Save persists config to disk.
func Save(cfg Config) {
	cfg.Sanitize()
	path := FilePath()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}
