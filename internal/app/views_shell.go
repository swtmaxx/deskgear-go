package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"deskgear-go/internal/hid"
)

func (a *DeskGearApp) pal() ThemeColors {
	return PaletteFor(a.ThemeName.Get())
}

// card renders a styled rounded container card matching the active theme.
func (a *DeskGearApp) card(children func()) ui.Element {
	return ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(
			s.Width(s.Fill),
			s.Padding(16),
			s.Gap(10),
			s.Radius(12),
			s.Background(p.Surface),
			s.BorderWidth(1),
			s.BorderColor(p.Border),
		)
	})).Children(children)
}

// fillCard renders a card that stretches vertically to fill its parent column.
func (a *DeskGearApp) fillCard(children func()) ui.Element {
	return ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Grow(1),
			s.Padding(16),
			s.Gap(10),
			s.Radius(12),
			s.Background(p.Surface),
			s.BorderWidth(1),
			s.BorderColor(p.Border),
		)
	})).Children(children)
}

func (a *DeskGearApp) sectionTitle(title string) ui.Element {
	return ui.Text(title).Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(p.Text))
	}))
}

func mutedText[V ui.StringValue](a *DeskGearApp, text V) ui.Element {
	return ui.Text(text).Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(s.FontSize(12), s.TextColor(p.Muted))
	}))
}

func (a *DeskGearApp) statusPill(online func() bool, onText, offText string) ui.Element {
	return ui.Box().Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		bg := p.SurfaceAlt
		bd := p.Border
		fg := p.Muted
		if online() {
			bg = p.AccentSoft
			bd = p.Accent
			fg = p.Accent
		}
		return s.Of(
			s.Padding(3, 10),
			s.Radius(999),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(bd),
			s.TextColor(fg),
		)
	})).Children(func() {
		ui.Text(func() string {
			if online() {
				return onText
			}
			return offText
		}).Style(s.FontSize(11), s.FontWeight(s.Semibold))
	})
}

// batteryMeter renders a horizontal label + percentage + color-coded ProgressBar.
func (a *DeskGearApp) batteryMeter(label string, pct func() int, charging func() bool) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Grow(1), s.FontSize(12), s.TextColor(a.pal().Muted))
			}))
			ui.Text(func() string {
				v := pct()
				if v < 0 {
					return "--"
				}
				if charging != nil && charging() {
					return fmt.Sprintf("%d%% ⚡", v)
				}
				return fmt.Sprintf("%d%%", v)
			}).Style(s.Dynamic(func() s.Attr {
				p := a.pal()
				return s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(BatteryColor(p, pct())))
			}))
		})
		ui.ProgressBar(func() float64 {
			v := pct()
			if v < 0 {
				return 0
			}
			return float64(v) / 100.0
		}).Style(s.Dynamic(func() s.Attr {
			p := a.pal()
			return s.Of(
				s.Width(s.Fill),
				s.Height(6),
				s.Radius(3),
				s.Background(p.SurfaceAlt),
				s.TextColor(BatteryColor(p, pct())),
			)
		}))
	})
}

// pillButtons renders a row of equal-width option buttons with active theme highlighting.
func (a *DeskGearApp) pillButtons(labels []string, activeIdx func() int, onSelect func(int)) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		for idx, label := range labels {
			i := idx
			lbl := label
			ui.Button(lbl).Style(s.Dynamic(func() s.Attr {
				p := a.pal()
				isActive := activeIdx() == i
				bg := p.SurfaceAlt
				bd := p.Border
				fg := p.Text
				if isActive {
					bg = p.Accent
					bd = p.Accent
					fg = s.RGB(0xFF, 0xFF, 0xFF)
				}
				return s.Of(
					s.Width(0),
					s.Grow(1),
					s.Padding(6, 8),
					s.Radius(8),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(bd),
					s.TextColor(fg),
					s.FontSize(12),
				)
			})).OnClick(func() {
				onSelect(i)
			})
		}
	})
}

// MainView constructs the full DeskGear desktop window interface.
func (a *DeskGearApp) MainView() {
	c := ui.Current()
	bar := c.TitleBar()
	var bmp *ui.Bitmap
	if len(a.icon) > 0 {
		bmp, _ = ui.DecodeBitmap(a.icon)
	}

	c.Root().Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(p.Canvas),
			s.TextColor(p.Text),
		)
	}))

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Custom draggable titlebar integrated with Windows caption buttons.
		ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			p := a.pal()
			return s.Of(
				s.Width(s.Fill),
				s.Height(max(b.Height, 44)),
				s.Padding(0, b.Right+14, 0, b.Left+16),
				s.Align(s.Center),
				s.Gap(10),
				s.Background(p.Header),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			if bmp != nil {
				ui.Image(bmp).Style(s.Width(20), s.Height(20), s.Radius(5))
			}
			ui.Text("DeskGear").Style(s.FontSize(15), s.FontWeight(s.Bold))
			ui.Text("桌面外设管家").Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(12), s.TextColor(a.pal().Muted))
			}))
			ui.Spacer()
			ui.Button(func() string {
				if a.AlwaysOnTop.Get() {
					return "📌 已置顶"
				}
				return "置顶"
			}).Style(s.Dynamic(func() s.Attr {
				p := a.pal()
				if a.AlwaysOnTop.Get() {
					return s.Of(s.Padding(4, 10), s.Radius(7), s.FontSize(12), s.Background(p.AccentSoft), s.BorderColor(p.Accent), s.TextColor(p.Accent))
				}
				return s.Of(s.Padding(4, 10), s.Radius(7), s.FontSize(12), s.Background(p.SurfaceAlt), s.BorderColor(p.Border), s.TextColor(p.Text))
			})).OnClick(func() {
				a.AlwaysOnTop.Update(func(v bool) bool { return !v })
				a.applyWindowPrefs()
			})

			ui.Button("浮窗").Style(s.Dynamic(func() s.Attr {
				p := a.pal()
				return s.Of(s.Padding(4, 10), s.Radius(7), s.FontSize(12), s.Background(p.SurfaceAlt), s.BorderColor(p.Border), s.TextColor(p.Text))
			})).OnClick(func() {
				a.ToggleFlyout()
			})

			ui.PrimaryButton(func() string {
				if a.Refreshing.Get() {
					return "刷新中..."
				}
				return "刷新"
			}).Disabled(a.Refreshing).Style(s.Padding(4, 12), s.Radius(7), s.FontSize(12)).OnClick(func() {
				a.RefreshAllAsync()
			})
		})

		// Error notification banner when present.
		ui.Show(func() bool { return a.ErrorMsg.Get() != "" }, func() {
			ui.Row().Style(s.Dynamic(func() s.Attr {
				p := a.pal()
				return s.Of(
					s.Width(s.Fill),
					s.Padding(8, 16),
					s.Align(s.Center),
					s.Gap(8),
					s.Background(s.RGBA(0xEF, 0x44, 0x44, 0.14)),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(p.Bad),
				)
			})).Children(func() {
				ui.Text(a.ErrorMsg).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Grow(1), s.FontSize(12), s.TextColor(a.pal().Bad))
				}))
				ui.Button("关闭").Style(s.Padding(2, 8), s.FontSize(11)).OnClick(func() {
					a.ErrorMsg.Set("")
				})
			})
		})

		// Top 5-tab bar.
		ui.Box().Style(s.Dynamic(func() s.Attr {
			p := a.pal()
			return s.Of(
				s.Width(s.Fill),
				s.Padding(6, 16, 0, 16),
				s.Background(p.Header),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			ui.Tabs(a.ActiveTab, "概览", "耳机", "键盘", "鼠标", "设置").Label("主导航")
		})

		// Active tab body.
		ui.TabPanels(a.ActiveTab,
			a.overviewView,
			a.earbudsView,
			a.keyboardView,
			a.mouseView,
			a.settingsView,
		)

		// Footer status strip.
		ui.Row().Style(s.Dynamic(func() s.Attr {
			p := a.pal()
			return s.Of(
				s.Width(s.Fill),
				s.Padding(6, 16),
				s.Align(s.Center),
				s.Gap(12),
				s.Background(p.Header),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(p.Border),
			)
		})).Children(func() {
			ui.Text(a.StatusMsg).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Grow(1), s.FontSize(11), s.TextColor(a.pal().Muted))
			}))
			ui.Text(func() string { return "主题：" + a.ThemeName.Get() }).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(11), s.TextColor(a.pal().Muted))
			}))
		})
	})
}

// MiniFlyoutView renders the compact Twinkle-Tray-style flyout anchored to the tray icon.
func (a *DeskGearApp) MiniFlyoutView() {
	c := ui.Current()
	c.Root().Style(s.Dynamic(func() s.Attr {
		p := a.pal()
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(p.Canvas),
			s.TextColor(p.Text),
		)
	}))

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("DeskGear 快捷面板").Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold))
			ui.Button(func() string {
				if a.lowBatMuteActive(a.LowBatMuteUntil.Get()) {
					return "恢复提醒"
				}
				return "静音1h"
			}).Style(s.Padding(4, 8), s.FontSize(11), s.Radius(6)).OnClick(func() {
				if a.IsLowBatMuted() {
					a.MuteLowBat(0)
				} else {
					a.MuteLowBat(time.Hour)
				}
			})
			ui.Button("刷新").Style(s.Padding(4, 10), s.FontSize(11), s.Radius(6)).OnClick(func() {
				a.RefreshAllAsync()
			})
			ui.PrimaryButton("主面板").Style(s.Padding(4, 10), s.FontSize(11), s.Radius(6)).OnClick(func() {
				a.ShowMainWindow()
			})
		})

		// Card 1: Earbuds
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("vivo TWS 3e").Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
				a.statusPill(func() bool { return a.TwsState.Get().Connected }, "已连接", "未连接")
			})
			a.batteryMeter("左耳", func() int { return a.TwsState.Get().LeftBattery }, func() bool { return a.TwsState.Get().LeftCharging })
			a.batteryMeter("右耳", func() int { return a.TwsState.Get().RightBattery }, func() bool { return a.TwsState.Get().RightCharging })
			a.batteryMeter("充电盒", func() int { return a.TwsState.Get().CaseBattery }, func() bool { return a.TwsState.Get().CaseCharging })
			a.pillButtons([]string{"降噪", "关闭", "通透"}, func() int {
				switch a.TwsState.Get().AncMode {
				case 0:
					return 0
				case 1:
					return 1
				case 2:
					return 2
				default:
					return -1
				}
			}, func(i int) {
				modes := []byte{0x00, 0x01, 0x02}
				a.SetAnc(modes[i])
			})
		})

		// Card 2: Keyboard
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("迈从 G87 键盘").Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
				a.statusPill(func() bool { return a.G87Status.Get().Online }, "在线", "离线")
			})
			a.batteryMeter("键盘电量", func() int { return a.G87Status.Get().Battery }, nil)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					perf := a.G87Perf.Get()
					if !perf.Valid {
						return "参数：未读取"
					}
					return fmt.Sprintf("回报率 %s · %s", hid.G87RateName(perf.RateVal), hid.G87LightModeName(perf.LightMode))
				}).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Grow(1), s.FontSize(11), s.TextColor(a.pal().Muted))
				}))
				ui.Button(func() string {
					if a.G87Perf.Get().LightMode == 0 {
						return "开灯"
					}
					return "关灯"
				}).Style(s.Padding(4, 10), s.FontSize(11), s.Radius(6)).OnClick(func() {
					a.UpdateG87Perf(func(p *hid.G87Performance) {
						if p.LightMode == 0 {
							p.LightMode = 1
						} else {
							p.LightMode = 0
						}
					})
				})
			})
		})

		// Card 3: Mouse
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("ATK A9 NK 鼠标").Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
				a.statusPill(func() bool { return a.AtkStatus.Get().Online }, "在线", "离线")
			})
			a.batteryMeter("鼠标电量", func() int { return a.AtkStatus.Get().Battery }, func() bool { return a.AtkStatus.Get().Charging })
			a.pillButtons([]string{"1档", "2档", "3档", "4档"}, func() int {
				cfg := a.AtkCfg.Get()
				if !cfg.Valid {
					return -1
				}
				return int(cfg.ActiveDpi)
			}, func(i int) {
				stage := byte(i)
				a.WriteAtkReg(0x0004, stage, func(c *hid.AtkConfig) { c.ActiveDpi = stage })
			})
			ui.Text(func() string {
				cfg := a.AtkCfg.Get()
				if !cfg.Valid || int(cfg.ActiveDpi) >= 4 {
					return "当前 DPI：--"
				}
				return fmt.Sprintf("当前 DPI：%d · 回报率 %s", cfg.DpiValues[cfg.ActiveDpi], hid.AtkPollingName(cfg.PollingCode))
			}).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.FontSize(11), s.TextColor(a.pal().Muted))
			}))
		})
	})
}
