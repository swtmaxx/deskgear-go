package config

import "testing"

func TestSanitizeAndDefault(t *testing.T) {
	cfg := Config{
		Theme:           "invalid",
		Alpha:           10,
		MinimizeToTray:  false,
		LowBatNotify:    true,
		LowBatThreshold: 99,
		LowBatRepeatMin: -5,
	}
	cfg.Sanitize()
	if cfg.Theme != "深邃黑" {
		t.Fatalf("theme = %q, want 深邃黑", cfg.Theme)
	}
	if cfg.Alpha != 100 {
		t.Fatalf("alpha = %d, want 100", cfg.Alpha)
	}
	if cfg.LowBatThreshold != 20 {
		t.Fatalf("threshold = %d, want 20", cfg.LowBatThreshold)
	}
	if cfg.LowBatRepeatMin != 5 {
		t.Fatalf("repeat = %d, want 5", cfg.LowBatRepeatMin)
	}
}
