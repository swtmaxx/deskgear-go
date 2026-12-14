//go:build !windows

package config

// IsAutoStartEnabled always returns false on non-Windows platforms.
func IsAutoStartEnabled() bool { return false }

// SyncAutoStartPath is a no-op on non-Windows platforms.
func SyncAutoStartPath() {}

// SetAutoStart returns nil on non-Windows platforms.
func SetAutoStart(bool) error { return nil }
