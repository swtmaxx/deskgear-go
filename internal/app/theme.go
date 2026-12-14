package app

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
)

// ThemeColors defines semantic colors for DeskGear's 3 selectable themes.
type ThemeColors struct {
	IsLight    bool
	Canvas     s.Color
	Header     s.Color
	Surface    s.Color
	SurfaceAlt s.Color
	Border     s.Color
	Text       s.Color
	Muted      s.Color
	Accent     s.Color
	AccentSoft s.Color
	Good       s.Color
	Warn       s.Color
	Bad        s.Color
}

var (
	themeDark = ThemeColors{
		IsLight:    false,
		Canvas:     s.RGB(0x0D, 0x10, 0x17),
		Header:     s.RGB(0x13, 0x17, 0x22),
		Surface:    s.RGB(0x17, 0x1C, 0x28),
		SurfaceAlt: s.RGB(0x1F, 0x26, 0x36),
		Border:     s.RGB(0x2A, 0x33, 0x47),
		Text:       s.RGB(0xF1, 0xF5, 0xF9),
		Muted:      s.RGB(0x94, 0xA3, 0xB8),
		Accent:     s.RGB(0x3B, 0x82, 0xF6),
		AccentSoft: s.RGBA(0x3B, 0x82, 0xF6, 0.16),
		Good:       s.RGB(0x22, 0xC5, 0x5E),
		Warn:       s.RGB(0xF5, 0x9E, 0x0B),
		Bad:        s.RGB(0xEF, 0x44, 0x44),
	}

	themeMidnight = ThemeColors{
		IsLight:    false,
		Canvas:     s.RGB(0x08, 0x12, 0x26),
		Header:     s.RGB(0x0D, 0x1A, 0x33),
		Surface:    s.RGB(0x11, 0x21, 0x3F),
		SurfaceAlt: s.RGB(0x19, 0x2E, 0x54),
		Border:     s.RGB(0x27, 0x42, 0x73),
		Text:       s.RGB(0xE8, 0xF0, 0xFE),
		Muted:      s.RGB(0x8E, 0xA8, 0xD6),
		Accent:     s.RGB(0x38, 0xBD, 0xF8),
		AccentSoft: s.RGBA(0x38, 0xBD, 0xF8, 0.16),
		Good:       s.RGB(0x34, 0xD3, 0x99),
		Warn:       s.RGB(0xFB, 0xBF, 0x24),
		Bad:        s.RGB(0xF8, 0x71, 0x71),
	}

	themeLight = ThemeColors{
		IsLight:    true,
		Canvas:     s.RGB(0xF4, 0xF6, 0xFA),
		Header:     s.RGB(0xFF, 0xFF, 0xFF),
		Surface:    s.RGB(0xFF, 0xFF, 0xFF),
		SurfaceAlt: s.RGB(0xEE, 0xF2, 0xF8),
		Border:     s.RGB(0xD8, 0xE0, 0xEC),
		Text:       s.RGB(0x0F, 0x17, 0x2A),
		Muted:      s.RGB(0x64, 0x74, 0x8B),
		Accent:     s.RGB(0x25, 0x63, 0xEB),
		AccentSoft: s.RGBA(0x25, 0x63, 0xEB, 0.12),
		Good:       s.RGB(0x16, 0xA3, 0x4A),
		Warn:       s.RGB(0xD9, 0x77, 0x06),
		Bad:        s.RGB(0xDC, 0x26, 0x26),
	}
)

// PaletteFor returns DeskGear's theme palette for the given theme name.
func PaletteFor(name string) ThemeColors {
	switch name {
	case "午夜蓝":
		return themeMidnight
	case "简约浅色":
		return themeLight
	default:
		return themeDark
	}
}

// BatteryColor selects semantic battery bar color.
func BatteryColor(p ThemeColors, pct int) s.Color {
	if pct < 0 {
		return p.Muted
	}
	if pct <= 20 {
		return p.Bad
	}
	if pct <= 45 {
		return p.Warn
	}
	return p.Good
}

// SyncMyGoTheme updates MyGo's native light/dark appearance source.
func SyncMyGoTheme(name string) {
	if mygo.Theme == nil {
		return
	}
	if name == "简约浅色" {
		mygo.Theme.SetSource(mygo.ThemeLight)
	} else {
		mygo.Theme.SetSource(mygo.ThemeDark)
	}
}
