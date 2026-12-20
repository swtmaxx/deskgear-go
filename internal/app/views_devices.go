package app

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"deskgear-go/internal/config"
	"deskgear-go/internal/hid"
	"deskgear-go/internal/tws"
)

func watchChange[T comparable](compute func() T, apply func(v T)) {
	first := true
	ui.Watch(compute, func(v, _ T) {
		if first {
			first = false
			return
		}
		apply(v)
	})
}

func earPosText(inEar, inCase bool) string {
	if inEar {
		return "佩戴中"
	}
	if inCase {
		return "在盒内"
	}
	return "离耳"
}

func (a *DeskGearApp) switchRow(title string, sig *ui.Signal[bool], label string) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Text(title).Style(s.Grow(1), s.FontSize(13))
		ui.Switch(sig, "").Label(label)
	})
}

func (a *DeskGearApp) kvRow(k string, v func() string) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Text(k).Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Grow(1), s.FontSize(12), s.TextColor(a.pal().Muted))
		}))
		ui.Text(v).Style(s.FontSize(12), s.FontWeight(s.Semibold))
	})
}

func (a *DeskGearApp) overviewView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(14)).Children(func() {
		// Row 1: 3 summary cards side-by-side (or responsive columns inside scroll)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			// Card 1: Earbuds
			ui.Column().Style(s.Width(0), s.Grow(1)).Children(func() {
				a.fillCard(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text("vivo TWS 3e").Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Bold))
						a.statusPill(func() bool { return a.TwsState.Get().Connected }, "已连接", "未连接")
					})
					mutedText(a, func() string {
						st := a.TwsState.Get()
						if !st.Connected {
							return "等待蓝牙 RFCOMM 连接"
						}
						return fmt.Sprintf("降噪：%s · 音效：%s", tws.AncModeName(st.AncMode), tws.EqModeName(st.EqMode))
					})
					a.batteryMeter("左耳", func() int { return a.TwsState.Get().LeftBattery }, func() bool { return a.TwsState.Get().LeftCharging })
					a.batteryMeter("右耳", func() int { return a.TwsState.Get().RightBattery }, func() bool { return a.TwsState.Get().RightCharging })
					a.batteryMeter("充电盒", func() int { return a.TwsState.Get().CaseBattery }, func() bool { return a.TwsState.Get().CaseCharging })
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
						ui.Button("重连").Style(s.Width(0), s.Grow(1), s.FontSize(12)).OnClick(func() {
							a.ConnectTwsAsync(false)
						})
						ui.PrimaryButton("详情").Style(s.Width(0), s.Grow(1), s.FontSize(12)).OnClick(func() {
							a.ActiveTab.Set(1)
						})
					})
				})
			})

			// Card 2: Keyboard
			ui.Column().Style(s.Width(0), s.Grow(1)).Children(func() {
				a.fillCard(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text("迈从 G87 键盘").Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Bold))
						a.statusPill(func() bool { return a.G87Status.Get().Online }, "在线", "离线")
					})
					mutedText(a, func() string {
						perf := a.G87Perf.Get()
						if !perf.Valid {
							return "未读取键盘性能参数"
						}
						return fmt.Sprintf("回报率：%s · %s", hid.G87RateName(perf.RateVal), hid.G87LightModeName(perf.LightMode))
					})
					a.batteryMeter("键盘电量", func() int { return a.G87Status.Get().Battery }, nil)
					a.kvRow("背光亮度", func() string {
						p := a.G87Perf.Get()
						if !p.Valid {
							return "--"
						}
						if p.LightMode == 0 {
							return "已关闭"
						}
						return fmt.Sprintf("等级 %d / 4", p.Brightness)
					})
					a.kvRow("低延迟 / Win锁", func() string {
						p := a.G87Perf.Get()
						if !p.Valid {
							return "--"
						}
						lat := map[bool]string{true: "开", false: "关"}[p.LatencySwitch != 0]
						win := map[bool]string{true: "锁", false: "解锁"}[p.WinKeySwitch != 0]
						return fmt.Sprintf("%s / %s", lat, win)
					})
					ui.Spacer()
					ui.PrimaryButton("进入键盘控制").Style(s.Width(s.Fill), s.FontSize(12)).OnClick(func() {
						a.ActiveTab.Set(2)
					})
				})
			})

			// Card 3: Mouse
			ui.Column().Style(s.Width(0), s.Grow(1)).Children(func() {
				a.fillCard(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text("ATK A9 NK 鼠标").Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Bold))
						a.statusPill(func() bool { return a.AtkStatus.Get().Online }, "在线", "离线")
					})
					mutedText(a, func() string {
						cfg := a.AtkCfg.Get()
						if !cfg.Valid {
							return "未读取鼠标配置"
						}
						dpi := 0
						if int(cfg.ActiveDpi) < 4 {
							dpi = cfg.DpiValues[cfg.ActiveDpi]
						}
						return fmt.Sprintf("DPI：%d · %s", dpi, hid.AtkPollingName(cfg.PollingCode))
					})
					a.batteryMeter("鼠标电量", func() int { return a.AtkStatus.Get().Battery }, func() bool { return a.AtkStatus.Get().Charging })
					a.kvRow("电压 / 固件", func() string {
						st := a.AtkStatus.Get()
						cfg := a.AtkCfg.Get()
						v := "--"
						if st.VoltageMV > 0 {
							v = fmt.Sprintf("%dmV", st.VoltageMV)
						}
						fw := "--"
						if cfg.Firmware != "" {
							fw = cfg.Firmware
						}
						return v + " · " + fw
					})
					a.kvRow("LOD / MotionSync", func() string {
						cfg := a.AtkCfg.Get()
						if !cfg.Valid {
							return "--"
						}
						ms := map[bool]string{true: "开", false: "关"}[cfg.MotionSync != 0]
						return fmt.Sprintf("%d mm · %s", cfg.Lod, ms)
					})
					ui.Spacer()
					ui.PrimaryButton("进入鼠标控制").Style(s.Width(s.Fill), s.FontSize(12)).OnClick(func() {
						a.ActiveTab.Set(3)
					})
				})
			})
		})

		// Quick Audio Control card in overview
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				a.sectionTitle("耳机快捷切换")
				ui.Spacer()
				mutedText(a, func() string {
					if a.AncPending.Get() {
						return "切换中..."
					}
					return "当前：" + tws.AncModeName(a.TwsState.Get().AncMode)
				})
			})
			a.pillButtons([]string{"降噪开启", "关闭", "通透模式"}, func() int {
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
	})
}

func (a *DeskGearApp) earbudsView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.sectionTitle("设备连接与状态")
				ui.Spacer()
				a.statusPill(func() bool { return a.TwsState.Get().Connected }, "蓝牙已连接", "未连接")
				ui.Button("重连蓝牙").Style(s.Padding(4, 12), s.FontSize(12)).OnClick(func() {
					a.ConnectTwsAsync(false)
				})
			})
			a.kvRow("设备型号 / 芯片", func() string {
				st := a.TwsState.Get()
				if st.Model == "" && st.Chip == "" {
					return "vivo TWS 3e"
				}
				return strings.TrimSpace(st.Model + " " + st.Chip)
			})
			a.kvRow("MAC / 固件版本", func() string {
				st := a.TwsState.Get()
				mac := st.MAC
				if mac == "" {
					mac = "--"
				}
				fw := st.Firmware
				if fw == "" {
					fw = "--"
				}
				return mac + " · " + fw
			})
		})

		a.card(func() {
			a.sectionTitle("实时电量与佩戴位置")
			a.batteryMeter("左耳", func() int { return a.TwsState.Get().LeftBattery }, func() bool { return a.TwsState.Get().LeftCharging })
			a.batteryMeter("右耳", func() int { return a.TwsState.Get().RightBattery }, func() bool { return a.TwsState.Get().RightCharging })
			a.batteryMeter("充电盒", func() int { return a.TwsState.Get().CaseBattery }, func() bool { return a.TwsState.Get().CaseCharging })
			mutedText(a, func() string {
				st := a.TwsState.Get()
				return fmt.Sprintf("左耳：%s · 右耳：%s",
					earPosText(st.LeftInEar, st.LeftInCase),
					earPosText(st.RightInEar, st.RightInCase))
			})
		})

		a.card(func() {
			a.sectionTitle("降噪与音效")
			a.pillButtons([]string{"降噪开启", "关闭", "通透模式"}, func() int {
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
			mutedText(a, "DeepX 立体声音效")
			a.pillButtons(tws.OptionNames(tws.EqModes), func() int {
				eq := a.TwsState.Get().EqMode
				for i, m := range tws.EqModes {
					if int(m.ID) == eq {
						return i
					}
				}
				return -1
			}, func(i int) {
				a.SetEq(tws.EqModes[i].ID)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(6, 0, 0, 0)).Children(func() {
				ui.Text("佩戴检测（摘下暂停）").Style(s.Grow(1), s.FontSize(13))
				ui.Button(func() string {
					if a.TwsState.Get().WearDetectEnabled {
						return "已开启"
					}
					return "已关闭"
				}).Style(s.Dynamic(func() s.Attr {
					p := a.pal()
					if a.TwsState.Get().WearDetectEnabled {
						return s.Of(s.Padding(4, 14), s.Radius(8), s.Background(p.Accent), s.TextColor(s.RGB(0xFF, 0xFF, 0xFF)), s.FontSize(12))
					}
					return s.Of(s.Padding(4, 14), s.Radius(8), s.Background(p.SurfaceAlt), s.BorderColor(p.Border), s.FontSize(12))
				})).OnClick(func() {
					a.SetWearDetect(!a.TwsState.Peek().WearDetectEnabled)
				})
				ui.Button(func() string {
					if a.FindRinging.Get() {
						return "停止响铃"
					}
					return "查找耳机"
				}).Style(s.Padding(4, 14), s.Radius(8), s.FontSize(12)).OnClick(func() {
					a.ToggleFindRing()
				})
			})
		})

		a.card(func() {
			a.sectionTitle("触控手势自定义")
			tapOpts := tws.OptionNames(tws.DoubleTapActions)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text("双击左耳").Style(s.FontSize(12))
				ui.Select(a.TapLeftName, tapOpts).Label("双击左耳").Style(s.Grow(1))
				ui.Text("双击右耳").Style(s.FontSize(12))
				ui.Select(a.TapRightName, tapOpts).Label("双击右耳").Style(s.Grow(1))
				ui.PrimaryButton("应用双击").Style(s.FontSize(12)).OnClick(func() {
					a.ApplyDoubleTap()
				})
			})
			cycOpts := tws.OptionNames(tws.AncCycleModes)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text("长按左耳").Style(s.FontSize(12))
				ui.Select(a.CycleLeftName, cycOpts).Label("长按左耳").Style(s.Grow(1))
				ui.Text("长按右耳").Style(s.FontSize(12))
				ui.Select(a.CycleRightName, cycOpts).Label("长按右耳").Style(s.Grow(1))
				ui.PrimaryButton("应用长按").Style(s.FontSize(12)).OnClick(func() {
					a.ApplyAncCycle()
				})
			})
		})
	})
}

func (a *DeskGearApp) keyboardView() {
	watchChange(a.G87ModeName.Get, func(name string) {
		cur := a.G87Perf.Peek()
		id, ok := hid.G87LightModeIDByName(name)
		if !ok || !cur.Valid || cur.LightMode == id {
			return
		}
		a.UpdateG87Perf(func(p *hid.G87Performance) {
			p.LightMode = id
		})
	})
	watchChange(a.G87SleepName.Get, func(label string) {
		cur := a.G87Perf.Peek()
		if !cur.Valid {
			return
		}
		for _, opt := range G87SleepOptions {
			if opt.Label == label {
				if cur.SleepMinutes == opt.Minutes {
					return
				}
				mins := opt.Minutes
				a.UpdateG87Perf(func(p *hid.G87Performance) {
					p.SleepMinutes = mins
				})
				break
			}
		}
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.sectionTitle("迈从 G87 键盘")
				ui.Spacer()
				a.statusPill(func() bool { return a.G87Status.Get().Online }, "在线", "离线")
				ui.Button("刷新键盘").Style(s.Padding(4, 12), s.FontSize(12)).OnClick(func() {
					a.RefreshPeripheralsAsync()
				})
			})
			a.batteryMeter("键盘电量", func() int { return a.G87Status.Get().Battery }, nil)
		})

		a.card(func() {
			a.sectionTitle("背光与灯效")
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text("灯效模式").Style(s.FontSize(12))
				ui.Select(a.G87ModeName, hid.G87LightModeNames()).Label("键盘灯效").Style(s.Grow(1))
				ui.Button(func() string {
					if a.G87Perf.Get().LightMode == 0 {
						return "开启背光"
					}
					return "关闭背光"
				}).Style(s.FontSize(12)).OnClick(func() {
					a.UpdateG87Perf(func(p *hid.G87Performance) {
						if p.LightMode == 0 {
							p.LightMode = 1
						} else {
							p.LightMode = 0
						}
					})
				})
			})
			mutedText(a, "背光亮度（0–4 档）")
			a.pillButtons([]string{"关 (0)", "1 档", "2 档", "3 档", "4 档"}, func() int {
				p := a.G87Perf.Get()
				if !p.Valid {
					return -1
				}
				return int(p.Brightness)
			}, func(i int) {
				b := byte(i)
				a.UpdateG87Perf(func(p *hid.G87Performance) { p.Brightness = b })
			})
		})

		a.card(func() {
			a.sectionTitle("回报率与系统按键")
			mutedText(a, "无线 / 有线回报率")
			g87Rates := []byte{1, 2, 3}
			a.pillButtons([]string{"250 Hz", "500 Hz", "1000 Hz"}, func() int {
				p := a.G87Perf.Get()
				if !p.Valid {
					return -1
				}
				for idx, rv := range g87Rates {
					if p.RateVal == rv {
						return idx
					}
				}
				return -1
			}, func(i int) {
				r := g87Rates[i]
				a.UpdateG87Perf(func(p *hid.G87Performance) { p.RateVal = r })
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.Button(func() string {
					if a.G87Perf.Get().LatencySwitch != 0 {
						return "低延迟模式：开"
					}
					return "低延迟模式：关"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.G87Perf.Get().LatencySwitch != 0)
				})).OnClick(func() {
					a.UpdateG87Perf(func(p *hid.G87Performance) {
						if p.LatencySwitch != 0 {
							p.LatencySwitch = 0
						} else {
							p.LatencySwitch = 1
						}
					})
				})

				ui.Button(func() string {
					if a.G87Perf.Get().WinKeySwitch != 0 {
						return "锁 Win 键：开"
					}
					return "锁 Win 键：关"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.G87Perf.Get().WinKeySwitch != 0)
				})).OnClick(func() {
					a.UpdateG87Perf(func(p *hid.G87Performance) {
						if p.WinKeySwitch != 0 {
							p.WinKeySwitch = 0
						} else {
							p.WinKeySwitch = 1
						}
					})
				})

				ui.Button(func() string {
					if a.G87Perf.Get().MacSwitch != 0 {
						return "布局：Mac 模式"
					}
					return "布局：Windows"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.G87Perf.Get().MacSwitch != 0)
				})).OnClick(func() {
					a.UpdateG87Perf(func(p *hid.G87Performance) {
						if p.MacSwitch != 0 {
							p.MacSwitch = 0
						} else {
							p.MacSwitch = 1
						}
					})
				})
			})

			sleepLabels := make([]string, len(G87SleepOptions))
			for i, o := range G87SleepOptions {
				sleepLabels[i] = o.Label
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.Text("无线自动休眠时间").Style(s.Grow(1), s.FontSize(12))
				ui.Select(a.G87SleepName, sleepLabels).Label("键盘休眠时间").Style(s.Width(160))
			})
		})
	})
}

func (a *DeskGearApp) mouseView() {
	c := ui.Current()
	var cancelDpi func()
	ui.OnCleanup(func() {
		if cancelDpi != nil {
			cancelDpi()
		}
	})

	watchChange(a.AtkDpiSliderVal.Get, func(val float64) {
		if cancelDpi != nil {
			cancelDpi()
			cancelDpi = nil
		}
		cur := a.AtkCfg.Peek()
		target := int(val + 0.5)
		if !cur.Valid || int(cur.ActiveDpi) >= 4 || cur.DpiValues[cur.ActiveDpi] == target {
			return
		}
		stage := cur.ActiveDpi
		cancelDpi = c.After(220*time.Millisecond, func() {
			cancelDpi = nil
			latest := a.AtkCfg.Peek()
			if latest.Valid && latest.ActiveDpi == stage && latest.DpiValues[stage] != target {
				a.WriteAtkDpi(stage, target)
			}
		})
	})

	watchChange(a.AtkDebounceName.Get, func(label string) {
		cur := a.AtkCfg.Peek()
		if !cur.Valid {
			return
		}
		for _, opt := range AtkDebounceOptions {
			if opt.Label == label {
				if cur.DebounceMs == opt.Ms {
					return
				}
				ms := opt.Ms
				a.WriteAtkReg(0x00A9, ms, func(cfg *hid.AtkConfig) { cfg.DebounceMs = ms })
				break
			}
		}
	})

	watchChange(a.AtkSleepName.Get, func(label string) {
		cur := a.AtkCfg.Peek()
		if !cur.Valid {
			return
		}
		for _, opt := range AtkSleepOptions {
			if opt.Label == label {
				if cur.SleepUnits == opt.Units {
					return
				}
				u := opt.Units
				a.WriteAtkReg(0x00AD, u, func(cfg *hid.AtkConfig) { cfg.SleepUnits = u })
				break
			}
		}
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.sectionTitle("ATK A9 NK 鼠标")
				ui.Spacer()
				a.statusPill(func() bool { return a.AtkStatus.Get().Online }, "在线", "离线")
				ui.Button("刷新鼠标").Style(s.Padding(4, 12), s.FontSize(12)).OnClick(func() {
					a.RefreshPeripheralsAsync()
				})
			})
			a.batteryMeter("鼠标电量", func() int { return a.AtkStatus.Get().Battery }, func() bool { return a.AtkStatus.Get().Charging })
			a.kvRow("电池电压 / 固件版本", func() string {
				st := a.AtkStatus.Get()
				cfg := a.AtkCfg.Get()
				v := "--"
				if st.VoltageMV > 0 {
					v = fmt.Sprintf("%d mV", st.VoltageMV)
				}
				fw := "--"
				if cfg.Firmware != "" {
					fw = cfg.Firmware
				}
				return v + " · " + fw
			})
		})

		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				a.sectionTitle("4 档 DPI 与精确自定义 (100 – 10000)")
				ui.Spacer()
				ui.Text(func() string {
					return fmt.Sprintf("%.0f DPI", a.AtkDpiSliderVal.Get())
				}).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(a.pal().Accent))
				}))
			})

			// 4-stage buttons showing live DPI per stage.
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for stIdx := 0; stIdx < 4; stIdx++ {
					i := stIdx
					ui.Button(func() string {
						cfg := a.AtkCfg.Get()
						if cfg.Valid && cfg.DpiValues[i] > 0 {
							return fmt.Sprintf("档%d: %d", i+1, cfg.DpiValues[i])
						}
						return fmt.Sprintf("档位 %d", i+1)
					}).Style(s.Dynamic(func() s.Attr {
						return a.toggleBtnStyle(a.AtkCfg.Get().Valid && int(a.AtkCfg.Get().ActiveDpi) == i)
					})).OnClick(func() {
						stage := byte(i)
						a.WriteAtkReg(0x0004, stage, func(cfg *hid.AtkConfig) { cfg.ActiveDpi = stage })
					})
				}
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.StepSlider(a.AtkDpiSliderVal, 100, 10000, 50).Label("精确 DPI 滑块").Style(s.Grow(1))
				ui.NumberInput(a.AtkDpiSliderVal, 100, 10000, 50).Label("精确 DPI 数值").Style(s.Width(130))
				ui.PrimaryButton("应用").Style(s.FontSize(12)).OnClick(func() {
					cfg := a.AtkCfg.Peek()
					a.WriteAtkDpi(cfg.ActiveDpi, int(a.AtkDpiSliderVal.Peek()+0.5))
				})
			})

			// Quick DPI presets
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for _, pv := range []int{800, 1200, 1600, 2400, 3200, 6400} {
					v := pv
					ui.Button(fmt.Sprintf("%d", v)).Style(s.Dynamic(func() s.Attr {
						cur := int(a.AtkDpiSliderVal.Get() + 0.5)
						return a.toggleBtnStyle(cur == v)
					})).OnClick(func() {
						cfg := a.AtkCfg.Peek()
						a.WriteAtkDpi(cfg.ActiveDpi, v)
					})
				}
			})
		})

		a.card(func() {
			a.sectionTitle("传感器与回报率设置")
			mutedText(a, "鼠标回报率")
			pollCodes := []byte{0x08, 0x04, 0x02, 0x01}
			a.pillButtons([]string{"125 Hz", "250 Hz", "500 Hz", "1000 Hz"}, func() int {
				cfg := a.AtkCfg.Get()
				if !cfg.Valid {
					return -1
				}
				for idx, code := range pollCodes {
					if cfg.PollingCode == code {
						return idx
					}
				}
				return -1
			}, func(i int) {
				code := pollCodes[i]
				a.WriteAtkReg(0x0000, code, func(cfg *hid.AtkConfig) { cfg.PollingCode = code })
			})

			mutedText(a, "静默高度 (LOD)")
			a.pillButtons([]string{"1 mm (低响应)", "2 mm (标准)"}, func() int {
				cfg := a.AtkCfg.Get()
				if !cfg.Valid || (cfg.Lod != 1 && cfg.Lod != 2) {
					return -1
				}
				return int(cfg.Lod - 1)
			}, func(i int) {
				lod := byte(i + 1)
				a.WriteAtkReg(0x000A, lod, func(cfg *hid.AtkConfig) { cfg.Lod = lod })
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.Button(func() string {
					if a.AtkCfg.Get().MotionSync != 0 {
						return "MotionSync：开"
					}
					return "MotionSync：关"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.AtkCfg.Get().MotionSync != 0)
				})).OnClick(func() {
					nxt := byte(1)
					if a.AtkCfg.Peek().MotionSync != 0 {
						nxt = 0
					}
					a.WriteAtkReg(0x00AB, nxt, func(cfg *hid.AtkConfig) { cfg.MotionSync = nxt })
				})

				ui.Button(func() string {
					if a.AtkCfg.Get().AngleSnap != 0 {
						return "直线修正：开"
					}
					return "直线修正：关"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.AtkCfg.Get().AngleSnap != 0)
				})).OnClick(func() {
					nxt := byte(1)
					if a.AtkCfg.Peek().AngleSnap != 0 {
						nxt = 0
					}
					a.WriteAtkReg(0x00AF, nxt, func(cfg *hid.AtkConfig) { cfg.AngleSnap = nxt })
				})

				ui.Button(func() string {
					if a.AtkCfg.Get().Ripple != 0 {
						return "波纹修正：开"
					}
					return "波纹修正：关"
				}).Style(s.Dynamic(func() s.Attr {
					return a.toggleBtnStyle(a.AtkCfg.Get().Ripple != 0)
				})).OnClick(func() {
					nxt := byte(1)
					if a.AtkCfg.Peek().Ripple != 0 {
						nxt = 0
					}
					a.WriteAtkReg(0x00B1, nxt, func(cfg *hid.AtkConfig) { cfg.Ripple = nxt })
				})
			})

			debLabels := make([]string, len(AtkDebounceOptions))
			for i, o := range AtkDebounceOptions {
				debLabels[i] = o.Label
			}
			sleepLabels := make([]string, len(AtkSleepOptions))
			for i, o := range AtkSleepOptions {
				sleepLabels[i] = o.Label
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.Text("去抖延迟").Style(s.FontSize(12))
				ui.Select(a.AtkDebounceName, debLabels).Label("按键去抖").Style(s.Grow(1))
				ui.Text("休眠时间").Style(s.FontSize(12))
				ui.Select(a.AtkSleepName, sleepLabels).Label("鼠标休眠").Style(s.Grow(1))
			})
		})
	})
}

func (a *DeskGearApp) settingsView() {
	watchChange(a.AlphaPct.Get, func(float64) {
		a.applyWindowPrefs()
		a.saveConfig()
	})
	watchChange(a.MinimizeToTray.Get, func(bool) {
		a.saveConfig()
	})
	watchChange(a.LowBatNotify.Get, func(bool) {
		a.saveConfig()
	})
	watchChange(a.LowBatThreshold.Get, func(float64) {
		a.saveConfig()
	})
	watchChange(a.LowBatRepeatMin.Get, func(float64) {
		a.saveConfig()
	})
	watchChange(a.AutoStart.Get, func(on bool) {
		if on == config.IsAutoStartEnabled() {
			return
		}
		a.ToggleAutoStart(on)
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		a.card(func() {
			a.sectionTitle("外观与窗口设置")
			themes := []string{"深邃黑", "午夜蓝", "简约浅色"}
			a.pillButtons(themes, func() int {
				cur := a.ThemeName.Get()
				for i, t := range themes {
					if t == cur {
						return i
					}
				}
				return 0
			}, func(i int) {
				a.ThemeName.Set(themes[i])
				a.applyWindowPrefs()
				a.saveConfig()
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(4, 0, 0, 0)).Children(func() {
				ui.Text("窗口透明度").Style(s.FontSize(13))
				ui.StepSlider(a.AlphaPct, 70, 100, 5).Label("窗口透明度").Style(s.Grow(1))
				ui.Text(func() string {
					return fmt.Sprintf("%.0f%%", a.AlphaPct.Get())
				}).Style(s.Width(44), s.FontSize(12), s.TextAlign(s.End))
			})
		})

		a.card(func() {
			a.sectionTitle("托盘与启动行为")
			a.switchRow("开机自动启动（后台托盘运行 --tray）", a.AutoStart, "开机自启")
			a.switchRow("点击关闭按钮时最小化到系统托盘", a.MinimizeToTray, "关闭最小化到托盘")
		})

		a.card(func() {
			a.sectionTitle("低电量系统通知")
			a.switchRow("启用低电量提醒弹窗", a.LowBatNotify, "低电量通知")
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text("触发阈值 (%)").Style(s.FontSize(12))
				ui.NumberInput(a.LowBatThreshold, 5, 50, 5).Label("低电阈值").Style(s.Width(120))
				ui.Text("重复间隔 (分钟)").Style(s.FontSize(12))
				ui.NumberInput(a.LowBatRepeatMin, 0, 60, 1).Label("重提醒间隔").Style(s.Width(120))
				ui.Spacer()
				ui.Button("测试通知").Style(s.FontSize(12)).OnClick(func() {
					a.TestNotify()
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
				mutedText(a, func() string {
					until := a.LowBatMuteUntil.Get()
					if a.lowBatMuteActive(until) {
						return fmt.Sprintf("临时静音：至 %s", until.Format("15:04"))
					}
					return "临时静音：未开启"
				})
				ui.Spacer()
				for _, opt := range []struct {
					label string
					dur   time.Duration
				}{
					{"30 分钟", 30 * time.Minute},
					{"1 小时", 1 * time.Hour},
					{"2 小时", 2 * time.Hour},
					{"4 小时", 4 * time.Hour},
				} {
					d := opt.dur
					ui.Button(opt.label).Style(s.Padding(4, 10), s.FontSize(12), s.Radius(6)).OnClick(func() {
						a.MuteLowBat(d)
					})
				}
				ui.Show(func() bool { return a.lowBatMuteActive(a.LowBatMuteUntil.Get()) }, func() {
					ui.PrimaryButton("恢复提醒").Style(s.Padding(4, 10), s.FontSize(12), s.Radius(6)).OnClick(func() {
						a.MuteLowBat(0)
					})
				})
			})
		})

		a.card(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Button("隐藏到托盘").Style(s.FontSize(12)).OnClick(func() {
					a.HideToTray()
				})
				ui.Button("打开快捷浮窗").Style(s.FontSize(12)).OnClick(func() {
					a.ToggleFlyout()
				})
				ui.Spacer()
				ui.Button("彻底退出程序").Style(s.Dynamic(func() s.Attr {
					p := a.pal()
					return s.Of(
						s.Padding(6, 16),
						s.Radius(8),
						s.Background(p.Bad),
						s.BorderWidth(0),
						s.TextColor(s.RGB(0xFF, 0xFF, 0xFF)),
						s.FontSize(12),
					)
				})).OnClick(func() {
					a.ForceQuit()
				})
			})
		})
	})
}

func (a *DeskGearApp) toggleBtnStyle(active bool) s.Attr {
	p := a.pal()
	bg := p.SurfaceAlt
	bd := p.Border
	fg := p.Text
	if active {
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
}
