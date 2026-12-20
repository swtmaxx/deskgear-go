package app

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"deskgear-go/internal/config"
	"deskgear-go/internal/hid"
	"deskgear-go/internal/tws"
)

var (
	G87SleepOptions = []struct {
		Minutes byte
		Label   string
	}{
		{1, "1 分钟"},
		{3, "3 分钟"},
		{5, "5 分钟"},
		{10, "10 分钟"},
		{20, "20 分钟"},
		{30, "30 分钟"},
	}

	AtkDebounceOptions = []struct {
		Ms    byte
		Label string
	}{
		{0, "0 ms"},
		{1, "1 ms"},
		{2, "2 ms"},
		{4, "4 ms"},
		{8, "8 ms"},
		{15, "15 ms"},
		{20, "20 ms"},
	}

	AtkSleepOptions = []struct {
		Units byte
		Label string
	}{
		{3, "30 秒"},
		{6, "1 分钟"},
		{18, "3 分钟"},
		{30, "5 分钟"},
		{60, "10 分钟"},
		{180, "30 分钟"},
	}
)

// DeskGearApp holds reactive signals, hardware clients, windows, and tray state.
type DeskGearApp struct {
	macArg string
	icon   []byte

	mainWin *mygo.Window
	flyout  *mygo.Window
	tray    *mygo.Tray

	twsClient *tws.Client

	// Navigation and status
	ActiveTab    *ui.Signal[int] // 0=概览, 1=耳机, 2=键盘, 3=鼠标, 4=设置
	StatusMsg    *ui.Signal[string]
	ErrorMsg     *ui.Signal[string]
	Refreshing   *ui.Signal[bool]
	AlwaysOnTop  *ui.Signal[bool]
	AncPending   *ui.Signal[bool]
	FindRinging  *ui.Signal[bool]

	// Hardware reactive snapshots
	TwsState  *ui.Signal[tws.State]
	G87Status *ui.Signal[hid.DeviceStatus]
	G87Perf   *ui.Signal[hid.G87Performance]
	AtkStatus *ui.Signal[hid.DeviceStatus]
	AtkCfg    *ui.Signal[hid.AtkConfig]

	// Bound UI widget signals (for controls that mutate values)
	TapLeftName    *ui.Signal[string]
	TapRightName   *ui.Signal[string]
	CycleLeftName  *ui.Signal[string]
	CycleRightName *ui.Signal[string]

	G87ModeName  *ui.Signal[string]
	G87SleepName *ui.Signal[string]

	AtkDpiSliderVal *ui.Signal[float64]
	AtkDebounceName *ui.Signal[string]
	AtkSleepName    *ui.Signal[string]

	// Settings signals
	ThemeName       *ui.Signal[string]
	AlphaPct        *ui.Signal[float64]
	AutoStart       *ui.Signal[bool]
	MinimizeToTray  *ui.Signal[bool]
	LowBatNotify    *ui.Signal[bool]
	LowBatThreshold *ui.Signal[float64]
	LowBatRepeatMin *ui.Signal[float64]
	LowBatMuteUntil *ui.Signal[time.Time]

	quitting    atomic.Bool
	guiStarted  atomic.Bool
	g87WriteSeq atomic.Uint64

	postMu     sync.Mutex
	lowBatMu   sync.Mutex
	lastAlert  map[string]time.Time
	nowFn      func() time.Time
	notifyHook func(title, body string)
}

// NewDeskGearApp constructs the application state from persisted configuration.
func NewDeskGearApp(macArg string, iconPNG []byte) *DeskGearApp {
	cfg := config.Load()
	autoStart := config.IsAutoStartEnabled()

	a := &DeskGearApp{
		macArg:          macArg,
		icon:            iconPNG,
		ActiveTab:       ui.NewSignal(0),
		StatusMsg:       ui.NewSignal("就绪"),
		ErrorMsg:        ui.NewSignal(""),
		Refreshing:      ui.NewSignal(false),
		AlwaysOnTop:     ui.NewSignal(false),
		AncPending:      ui.NewSignal(false),
		FindRinging:     ui.NewSignal(false),
		TwsState:        ui.NewSignal(tws.DefaultState()),
		G87Status:       ui.NewSignal(hid.DeviceStatus{Name: "迈从 G87 键盘", Battery: -1}),
		G87Perf:         ui.NewSignal(hid.G87Performance{}),
		AtkStatus:       ui.NewSignal(hid.DeviceStatus{Name: "ATK A9 NK 鼠标", Battery: -1}),
		AtkCfg:          ui.NewSignal(hid.AtkConfig{}),
		TapLeftName:     ui.NewSignal(tws.DoubleTapActions[1].Name),
		TapRightName:    ui.NewSignal(tws.DoubleTapActions[3].Name),
		CycleLeftName:   ui.NewSignal(tws.AncCycleModes[0].Name),
		CycleRightName:  ui.NewSignal(tws.AncCycleModes[0].Name),
		G87ModeName:     ui.NewSignal(hid.G87LightModes[1].Name),
		G87SleepName:    ui.NewSignal(G87SleepOptions[2].Label),
		AtkDpiSliderVal: ui.NewSignal(1600.0),
		AtkDebounceName: ui.NewSignal(AtkDebounceOptions[2].Label),
		AtkSleepName:    ui.NewSignal(AtkSleepOptions[2].Label),
		ThemeName:       ui.NewSignal(cfg.Theme),
		AlphaPct:        ui.NewSignal(float64(cfg.Alpha)),
		AutoStart:       ui.NewSignal(autoStart),
		MinimizeToTray:  ui.NewSignal(cfg.MinimizeToTray),
		LowBatNotify:    ui.NewSignal(cfg.LowBatNotify),
		LowBatThreshold: ui.NewSignal(float64(cfg.LowBatThreshold)),
		LowBatRepeatMin: ui.NewSignal(float64(cfg.LowBatRepeatMin)),
		LowBatMuteUntil: ui.NewSignal(time.Time{}),
		lastAlert:       make(map[string]time.Time),
		nowFn:           time.Now,
	}

	a.twsClient = tws.NewClient(func(st tws.State) {
		a.runOnUI(func() {
			a.applyTwsState(st)
		})
	})
	return a
}

// runOnUI posts work onto the UI thread when a window is active.
// During shutdown or after GUI windows are destroyed it drops late background callbacks.
func (a *DeskGearApp) runOnUI(fn func()) {
	if a.quitting.Load() {
		return
	}
	a.postMu.Lock()
	win := a.mainWin
	fly := a.flyout
	a.postMu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.Update(fn)
		if fly != nil && !fly.IsDestroyed() {
			fly.Update(func() {})
		}
		return
	}
	if fly != nil && !fly.IsDestroyed() {
		fly.Update(fn)
		return
	}
	if a.guiStarted.Load() {
		return
	}
	fn()
}

func (a *DeskGearApp) saveConfig() {
	cfg := config.Config{
		Theme:           a.ThemeName.Peek(),
		Alpha:           int(a.AlphaPct.Peek() + 0.5),
		MinimizeToTray:  a.MinimizeToTray.Peek(),
		LowBatNotify:    a.LowBatNotify.Peek(),
		LowBatThreshold: int(a.LowBatThreshold.Peek() + 0.5),
		LowBatRepeatMin: int(a.LowBatRepeatMin.Peek() + 0.5),
	}
	cfg.Sanitize()
	config.Save(cfg)
}

func (a *DeskGearApp) applyWindowPrefs() {
	a.postMu.Lock()
	win := a.mainWin
	fly := a.flyout
	a.postMu.Unlock()

	alpha := a.AlphaPct.Peek() / 100.0
	if alpha < 0.7 {
		alpha = 0.7
	}
	if alpha > 1.0 {
		alpha = 1.0
	}
	top := a.AlwaysOnTop.Peek()
	theme := a.ThemeName.Peek()

	if win == nil && fly == nil {
		return
	}
	SyncMyGoTheme(theme)
	if win != nil && !win.IsDestroyed() {
		win.SetOpacity(alpha)
		win.SetAlwaysOnTop(top)
	}
	if fly != nil && !fly.IsDestroyed() {
		fly.SetOpacity(alpha)
	}
	a.refreshTrayTooltip()
}

func (a *DeskGearApp) applyTwsState(st tws.State) {
	a.TwsState.Set(st)
	a.AncPending.Set(false)
	if !st.Connected {
		a.FindRinging.Set(false)
	}
	if st.DoubleTapLeft >= 0 {
		if name := tws.DoubleTapName(st.DoubleTapLeft); name != "--" {
			a.TapLeftName.Set(name)
		}
	}
	if st.DoubleTapRight >= 0 {
		if name := tws.DoubleTapName(st.DoubleTapRight); name != "--" {
			a.TapRightName.Set(name)
		}
	}
	if st.AncCycleLeft >= 0 {
		if name := tws.AncCycleName(st.AncCycleLeft); name != "--" {
			a.CycleLeftName.Set(name)
		}
	}
	if st.AncCycleRight >= 0 {
		if name := tws.AncCycleName(st.AncCycleRight); name != "--" {
			a.CycleRightName.Set(name)
		}
	}
	a.checkBatteryAlert()
	a.refreshTrayTooltip()
}

func (a *DeskGearApp) applyPeripherals(g87 hid.DeviceStatus, gperf hid.G87Performance, atk hid.DeviceStatus, acfg hid.AtkConfig) {
	// When a 2.4G receiver is still plugged in (Online=true) but the wireless device is asleep,
	// queries time out with Battery=-1 / Valid=false. Keep the last known valid snapshot until
	// the receiver is unplugged (!Online) or a fresh reading arrives.
	if g87.Online {
		prevSt := a.G87Status.Peek()
		if g87.Battery < 0 && prevSt.Online && prevSt.Battery >= 0 {
			g87.Battery = prevSt.Battery
		}
		if !gperf.Valid {
			if prevPerf := a.G87Perf.Peek(); prevPerf.Valid {
				gperf = prevPerf
			}
		}
	}
	if atk.Online {
		prevSt := a.AtkStatus.Peek()
		if atk.Battery < 0 && prevSt.Online && prevSt.Battery >= 0 {
			atk.Battery = prevSt.Battery
			atk.Charging = prevSt.Charging
			atk.VoltageMV = prevSt.VoltageMV
		}
		if !acfg.Valid {
			if prevCfg := a.AtkCfg.Peek(); prevCfg.Valid {
				acfg = prevCfg
			}
		}
	}

	a.G87Status.Set(g87)
	a.G87Perf.Set(gperf)
	a.AtkStatus.Set(atk)
	a.AtkCfg.Set(acfg)

	if gperf.Valid {
		a.G87ModeName.Set(hid.G87LightModeName(gperf.LightMode))
		for _, opt := range G87SleepOptions {
			if opt.Minutes == gperf.SleepMinutes {
				a.G87SleepName.Set(opt.Label)
				break
			}
		}
	}
	if acfg.Valid {
		idx := int(acfg.ActiveDpi)
		if idx >= 0 && idx < 4 && acfg.DpiValues[idx] >= 100 {
			a.AtkDpiSliderVal.Set(float64(acfg.DpiValues[idx]))
		}
		for _, opt := range AtkDebounceOptions {
			if opt.Ms == acfg.DebounceMs {
				a.AtkDebounceName.Set(opt.Label)
				break
			}
		}
		for _, opt := range AtkSleepOptions {
			if opt.Units == acfg.SleepUnits {
				a.AtkSleepName.Set(opt.Label)
				break
			}
		}
	}
	a.checkBatteryAlert()
	a.refreshTrayTooltip()
}

// ConnectTwsAsync connects to vivo TWS 3e in the background.
func (a *DeskGearApp) ConnectTwsAsync(silent bool) {
	a.StatusMsg.Set("正在连接耳机与扫描外设...")
	if !silent {
		a.ErrorMsg.Set("")
	}
	go func() {
		err := a.twsClient.Connect(a.macArg)
		a.runOnUI(func() {
			if err != nil {
				if !silent {
					a.ErrorMsg.Set(err.Error())
				}
				a.StatusMsg.Set("耳机未连接")
			} else {
				a.ErrorMsg.Set("")
				a.StatusMsg.Set("蓝牙控制通道已连接")
			}
		})
		a.RefreshPeripheralsAsync()
	}()
}

// RefreshAllAsync queries all connected hardware asynchronously.
func (a *DeskGearApp) RefreshAllAsync() {
	if a.Refreshing.Peek() {
		return
	}
	a.Refreshing.Set(true)
	a.StatusMsg.Set("正在刷新设备状态...")
	go func() {
		st := a.twsClient.GetState()
		if st.Connected {
			if err := a.twsClient.RefreshAll(); err != nil {
				_ = a.twsClient.Connect(a.macArg)
			}
		} else {
			_ = a.twsClient.Connect(a.macArg)
		}
		g87 := hid.QueryMchoseG87()
		var gperf hid.G87Performance
		if g87.Online {
			gperf, _ = hid.QueryG87Performance()
		}
		atk := hid.QueryAtkA9()
		var acfg hid.AtkConfig
		if atk.Online {
			acfg, _ = hid.QueryAtkConfig()
		}
		a.runOnUI(func() {
			a.Refreshing.Set(false)
			a.applyPeripherals(g87, gperf, atk, acfg)
			a.StatusMsg.Set(fmt.Sprintf("已更新 (%s)", time.Now().Format("15:04:05")))
		})
	}()
}

// RefreshPeripheralsAsync refreshes HID keyboard and mouse telemetry asynchronously.
func (a *DeskGearApp) RefreshPeripheralsAsync() {
	go func() {
		g87 := hid.QueryMchoseG87()
		var gperf hid.G87Performance
		if g87.Online {
			gperf, _ = hid.QueryG87Performance()
		}
		atk := hid.QueryAtkA9()
		var acfg hid.AtkConfig
		if atk.Online {
			acfg, _ = hid.QueryAtkConfig()
		}
		a.runOnUI(func() {
			a.applyPeripherals(g87, gperf, atk, acfg)
		})
	}()
}

func (a *DeskGearApp) SetAnc(mode byte) {
	st := a.TwsState.Peek()
	if !st.Connected {
		a.ErrorMsg.Set("耳机尚未连接，请先点击重连蓝牙")
		return
	}
	prevAnc := st.AncMode
	a.AncPending.Set(true)
	st.AncMode = int(mode)
	a.TwsState.Set(st)
	a.ErrorMsg.Set("")
	go func() {
		if err := a.twsClient.SetAncMode(mode); err != nil {
			a.runOnUI(func() {
				a.AncPending.Set(false)
				cur := a.TwsState.Peek()
				if cur.AncMode == int(mode) {
					cur.AncMode = prevAnc
					a.TwsState.Set(cur)
				}
				a.ErrorMsg.Set(err.Error())
			})
			return
		}
		time.Sleep(150 * time.Millisecond)
		if err := a.twsClient.RefreshAll(); err != nil {
			a.runOnUI(func() {
				a.AncPending.Set(false)
				a.ErrorMsg.Set(err.Error())
			})
			return
		}
		time.Sleep(1200 * time.Millisecond)
		a.runOnUI(func() {
			a.AncPending.Set(false)
		})
	}()
}

func (a *DeskGearApp) SetEq(eq byte) {
	st := a.TwsState.Peek()
	if !st.Connected {
		a.ErrorMsg.Set("耳机尚未连接")
		return
	}
	prevEq := st.EqMode
	st.EqMode = int(eq)
	a.TwsState.Set(st)
	a.ErrorMsg.Set("")
	go func() {
		if err := a.twsClient.SetEqMode(eq); err != nil {
			a.runOnUI(func() {
				cur := a.TwsState.Peek()
				if cur.EqMode == int(eq) {
					cur.EqMode = prevEq
					a.TwsState.Set(cur)
				}
				a.ErrorMsg.Set(err.Error())
			})
		}
	}()
}

func (a *DeskGearApp) SetWearDetect(on bool) {
	st := a.TwsState.Peek()
	if !st.Connected {
		a.ErrorMsg.Set("耳机尚未连接")
		return
	}
	prevOn := st.WearDetectEnabled
	st.WearDetectKnown = true
	st.WearDetectEnabled = on
	a.TwsState.Set(st)
	go func() {
		if err := a.twsClient.SetWearDetection(on); err != nil {
			a.runOnUI(func() {
				cur := a.TwsState.Peek()
				if cur.WearDetectEnabled == on {
					cur.WearDetectEnabled = prevOn
					a.TwsState.Set(cur)
				}
				a.ErrorMsg.Set(err.Error())
			})
		}
	}()
}

func (a *DeskGearApp) ToggleFindRing() {
	st := a.TwsState.Peek()
	if !st.Connected {
		a.ErrorMsg.Set("耳机尚未连接")
		return
	}
	prev := a.FindRinging.Peek()
	next := !prev
	a.FindRinging.Set(next)
	go func() {
		if err := a.twsClient.SetFindRing(next); err != nil {
			a.runOnUI(func() {
				if a.FindRinging.Peek() == next {
					a.FindRinging.Set(prev)
				}
				a.ErrorMsg.Set(err.Error())
			})
		}
	}()
}

func (a *DeskGearApp) ApplyDoubleTap() {
	if !a.TwsState.Peek().Connected {
		a.ErrorMsg.Set("耳机尚未连接")
		return
	}
	l := tws.OptionIDByName(tws.DoubleTapActions, a.TapLeftName.Peek(), 0x01)
	r := tws.OptionIDByName(tws.DoubleTapActions, a.TapRightName.Peek(), 0x03)
	a.StatusMsg.Set("正在应用双击手势...")
	go func() {
		err := a.twsClient.SetDoubleTap(l, r)
		a.runOnUI(func() {
			if err != nil {
				a.ErrorMsg.Set(err.Error())
			} else {
				a.StatusMsg.Set("已保存双击手势")
			}
		})
	}()
}

func (a *DeskGearApp) ApplyAncCycle() {
	if !a.TwsState.Peek().Connected {
		a.ErrorMsg.Set("耳机尚未连接")
		return
	}
	l := tws.OptionIDByName(tws.AncCycleModes, a.CycleLeftName.Peek(), 0x0B)
	r := tws.OptionIDByName(tws.AncCycleModes, a.CycleRightName.Peek(), 0x0B)
	a.StatusMsg.Set("正在应用长按切换循环...")
	go func() {
		err := a.twsClient.SetAncCycle(l, r)
		a.runOnUI(func() {
			if err != nil {
				a.ErrorMsg.Set(err.Error())
			} else {
				a.StatusMsg.Set("已保存长按循环模式")
			}
		})
	}()
}

func (a *DeskGearApp) UpdateG87Perf(mutate func(*hid.G87Performance)) {
	perf := a.G87Perf.Peek()
	if !perf.Valid {
		a.ErrorMsg.Set("G87 键盘配置尚未读取完成，请先按一下键盘按键或点击刷新")
		return
	}
	mutate(&perf)
	a.G87Perf.Set(perf)
	a.G87ModeName.Set(hid.G87LightModeName(perf.LightMode))
	a.ErrorMsg.Set("")
	seq := a.g87WriteSeq.Add(1)
	go func(p hid.G87Performance, mySeq uint64) {
		if a.g87WriteSeq.Load() != mySeq {
			return
		}
		if err := hid.WriteG87Performance(p); err != nil {
			a.runOnUI(func() { a.ErrorMsg.Set(err.Error()) })
		}
		if a.g87WriteSeq.Load() == mySeq {
			a.RefreshPeripheralsAsync()
		}
	}(perf, seq)
}

func (a *DeskGearApp) WriteAtkReg(addr uint16, val byte, mutate func(*hid.AtkConfig)) {
	cfg := a.AtkCfg.Peek()
	if !cfg.Valid {
		a.ErrorMsg.Set("ATK A9 配置尚未读取完成，请先移动一下鼠标或点击刷新")
		return
	}
	mutate(&cfg)
	a.AtkCfg.Set(cfg)
	if int(cfg.ActiveDpi) < 4 && cfg.DpiValues[cfg.ActiveDpi] >= 100 {
		a.AtkDpiSliderVal.Set(float64(cfg.DpiValues[cfg.ActiveDpi]))
	}
	a.ErrorMsg.Set("")
	go func() {
		if err := hid.WriteAtkRegPair(addr, val); err != nil {
			a.runOnUI(func() { a.ErrorMsg.Set(err.Error()) })
		}
		a.RefreshPeripheralsAsync()
	}()
}

func (a *DeskGearApp) WriteAtkDpi(stage byte, dpi int) {
	if stage >= 4 {
		a.ErrorMsg.Set(fmt.Sprintf("无效的 DPI 档位: %d", stage))
		return
	}
	if dpi < 100 {
		dpi = 100
	}
	if dpi > 10000 {
		dpi = 10000
	}
	cfg := a.AtkCfg.Peek()
	if !cfg.Valid {
		a.ErrorMsg.Set("ATK A9 配置尚未读取完成，请先移动一下鼠标或点击刷新")
		return
	}
	cfg.DpiValues[stage] = dpi
	a.AtkCfg.Set(cfg)
	a.AtkDpiSliderVal.Set(float64(dpi))
	a.ErrorMsg.Set("")
	go func() {
		if err := hid.WriteAtkDpiValue(stage, dpi); err != nil {
			a.runOnUI(func() { a.ErrorMsg.Set(err.Error()) })
		}
		a.RefreshPeripheralsAsync()
	}()
}

func (a *DeskGearApp) ToggleAutoStart(enabled bool) {
	if err := config.SetAutoStart(enabled); err != nil {
		a.ErrorMsg.Set(err.Error())
		a.AutoStart.Set(!enabled)
		return
	}
	a.StatusMsg.Set(map[bool]string{true: "已开启开机自启", false: "已关闭开机自启"}[enabled])
}

func (a *DeskGearApp) now() time.Time {
	if a.nowFn != nil {
		return a.nowFn()
	}
	return time.Now()
}

// MuteLowBat temporarily disables low-battery notifications for duration d.
// Passing d <= 0 clears any active temporary mute immediately.
func (a *DeskGearApp) MuteLowBat(d time.Duration) {
	if d <= 0 {
		a.LowBatMuteUntil.Set(time.Time{})
		a.StatusMsg.Set("已恢复低电量提醒")
		return
	}
	until := a.now().Add(d)
	a.LowBatMuteUntil.Set(until)
	a.StatusMsg.Set(fmt.Sprintf("已临时关闭低电量提醒至 %s", until.Format("15:04")))
}

// IsLowBatMuted reports whether low-battery notifications are currently temporarily muted.
func (a *DeskGearApp) IsLowBatMuted() bool {
	until := a.LowBatMuteUntil.Peek()
	return !until.IsZero() && a.now().Before(until)
}

// LowBatMuteUntilTime returns the active mute expiry time, subscribing to LowBatMuteUntil.
func (a *DeskGearApp) lowBatMuteActive(until time.Time) bool {
	return !until.IsZero() && a.now().Before(until)
}

func (a *DeskGearApp) checkBatteryAlert() {
	if !a.LowBatNotify.Peek() {
		return
	}
	if until := a.LowBatMuteUntil.Peek(); !until.IsZero() {
		if a.now().Before(until) {
			return
		}
		a.LowBatMuteUntil.Set(time.Time{})
	}
	thr := int(a.LowBatThreshold.Peek() + 0.5)
	if thr <= 0 {
		return
	}
	repeatMin := int(a.LowBatRepeatMin.Peek() + 0.5)
	resetThr := thr + 3

	st := a.TwsState.Peek()
	g87 := a.G87Status.Peek()
	atk := a.AtkStatus.Peek()

	var low []string
	var keys []string
	var resetKeys []string

	inspect := func(online bool, bat int, charging bool, key, label string) {
		if !online || bat < 0 {
			return
		}
		if charging || bat > resetThr {
			resetKeys = append(resetKeys, key)
			return
		}
		if bat <= thr {
			low = append(low, fmt.Sprintf("%s %d%%", label, bat))
			keys = append(keys, key)
		}
	}

	inspect(st.Connected, st.LeftBattery, st.LeftCharging, "tws_l", "左耳")
	inspect(st.Connected, st.RightBattery, st.RightCharging, "tws_r", "右耳")
	inspect(st.Connected, st.CaseBattery, st.CaseCharging, "tws_c", "充电盒")
	inspect(g87.Online, g87.Battery, g87.Charging, "g87", "G87 键盘")
	inspect(atk.Online, atk.Battery, atk.Charging, "atk", "ATK A9 鼠标")

	now := a.now()
	a.lowBatMu.Lock()
	for _, k := range resetKeys {
		delete(a.lastAlert, k)
	}
	shouldNotify := false
	for _, k := range keys {
		prev, ok := a.lastAlert[k]
		if !ok || (repeatMin > 0 && now.Sub(prev) >= time.Duration(repeatMin)*time.Minute) {
			shouldNotify = true
			a.lastAlert[k] = now
		}
	}
	a.lowBatMu.Unlock()

	if len(low) > 0 && shouldNotify {
		a.sendNotification("DeskGear 低电量提醒", fmt.Sprintf("以下外设电量低于 %d%%：%s，请及时充电。", thr, strings.Join(low, "、")))
	}
}

// TestNotify fires a sample low-battery notification.
func (a *DeskGearApp) TestNotify() {
	a.sendNotification("DeskGear 低电量提醒（测试）", fmt.Sprintf("当前设定低电阈值为 %d%%，重提醒间隔为 %d 分钟。", int(a.LowBatThreshold.Peek()+0.5), int(a.LowBatRepeatMin.Peek()+0.5)))
}

func (a *DeskGearApp) sendNotification(title, body string) {
	if a.notifyHook != nil {
		a.notifyHook(title, body)
		return
	}
	if !mygo.NotificationsSupported() {
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:    "deskgear-lowbat",
		Title: title,
		Body:  body,
		Image: a.icon,
	})
	go func() {
		_ = n.Show()
	}()
}

// BuildTooltip summarizes all 3 devices for tray hover text.
func (a *DeskGearApp) BuildTooltip() string {
	st := a.TwsState.Peek()
	g87 := a.G87Status.Peek()
	atk := a.AtkStatus.Peek()
	var parts []string
	if st.Connected {
		parts = append(parts, fmt.Sprintf("耳机 L:%s R:%s", fmtBat(st.LeftBattery), fmtBat(st.RightBattery)))
	}
	if g87.Online {
		parts = append(parts, fmt.Sprintf("键盘 %s", fmtBat(g87.Battery)))
	}
	if atk.Online {
		parts = append(parts, fmt.Sprintf("鼠标 %s", fmtBat(atk.Battery)))
	}
	if len(parts) == 0 {
		return "DeskGear 桌面外设管家 (未发现在线设备)"
	}
	return "DeskGear | " + strings.Join(parts, " | ")
}

func fmtBat(v int) string {
	if v < 0 {
		return "--"
	}
	return fmt.Sprintf("%d%%", v)
}

func StartTickerLoop(a *DeskGearApp, stop <-chan struct{}) {
	// Periodically refresh HID peripherals every 60s and check low-battery state.
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			a.RefreshPeripheralsAsync()
		}
	}
}
