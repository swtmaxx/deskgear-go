package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"deskgear-go/internal/hid"
	"deskgear-go/internal/tws"
)

func TestMainViewAllTabsAndSignals(t *testing.T) {
	a := NewDeskGearApp("", nil)

	tt := ui.NewTester(a.MainView, 900, 640)

	// Populate sample hardware telemetry as if devices were detected.
	st := tws.DefaultState()
	st.Connected = true
	st.Model = "vivo TWS 3e"
	st.Firmware = "2.5.9"
	st.LeftBattery = 85
	st.RightBattery = 90
	st.CaseBattery = 60
	st.AncMode = 0
	st.EqMode = 1
	a.applyTwsState(st)

	gperf := hid.G87Performance{
		Valid:        true,
		RateVal:      3,
		LightMode:    1,
		Brightness:   3,
		SleepMinutes: 5,
	}
	acfg := hid.AtkConfig{
		Valid:       true,
		Firmware:    "V1.02",
		PollingCode: 0x01,
		ActiveDpi:   1,
		DpiValues:   [4]int{800, 1600, 2400, 3200},
		Lod:         1,
		DebounceMs:  2,
		MotionSync:  1,
		SleepUnits:  18,
	}
	a.applyPeripherals(
		hid.DeviceStatus{Name: "迈从 G87", Online: true, Battery: 75},
		gperf,
		hid.DeviceStatus{Name: "ATK A9", Online: true, Battery: 65, VoltageMV: 4010},
		acfg,
	)

	if !tt.HasText("DeskGear") || !tt.HasText("85%") || !tt.HasText("75%") || !tt.HasText("65%") {
		t.Fatalf("overview missing expected telemetry: %q", tt.Texts())
	}

	// Switch across all 5 tabs.
	for _, tab := range []string{"耳机", "键盘", "鼠标", "设置", "概览"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("failed to click tab %q: %v", tab, err)
		}
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects detected: %v", se)
	}
}

func TestMiniFlyoutViewAndLowBatAlert(t *testing.T) {
	a := NewDeskGearApp("", nil)
	var notifiedTitle, notifiedBody string
	a.notifyHook = func(title, body string) {
		notifiedTitle = title
		notifiedBody = body
	}

	tt := ui.NewTester(a.MiniFlyoutView, 330, 380)
	if !tt.HasText("DeskGear 快捷面板") {
		t.Fatalf("mini flyout header missing: %q", tt.Texts())
	}

	a.LowBatNotify.Set(true)
	a.LowBatThreshold.Set(20)
	st := tws.DefaultState()
	st.Connected = true
	st.LeftBattery = 15
	st.RightBattery = 80
	a.applyTwsState(st)

	if notifiedTitle == "" || notifiedBody == "" {
		t.Fatalf("expected low-battery notification hook to fire")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads in mini flyout: %v", u)
	}
}

func TestLowBatAlertResetsAfterRecharge(t *testing.T) {
	a := NewDeskGearApp("", nil)
	count := 0
	a.notifyHook = func(title, body string) { count++ }
	a.LowBatNotify.Set(true)
	a.LowBatThreshold.Set(20)
	a.LowBatRepeatMin.Set(0) // remind once per discharge cycle

	st := tws.DefaultState()
	st.Connected = true
	st.LeftBattery = 15
	st.RightBattery = 80
	a.applyTwsState(st)
	if count != 1 {
		t.Fatalf("expected 1 alert on first low reading, got %d", count)
	}

	// Same low reading again with repeatMin=0 should not re-notify.
	a.applyTwsState(st)
	if count != 1 {
		t.Fatalf("expected no duplicate alert, got %d", count)
	}

	// Charging resets the alert latch.
	st.LeftCharging = true
	a.applyTwsState(st)
	st.LeftCharging = false
	st.LeftBattery = 15
	a.applyTwsState(st)
	if count != 2 {
		t.Fatalf("expected alert to fire again after recharge cycle, got %d", count)
	}
}

func TestPeripheralRefreshDoesNotTriggerSpuriousWrites(t *testing.T) {
	a := NewDeskGearApp("", nil)
	tt := ui.NewTester(a.MainView, 900, 640)

	// Switch to mouse tab, then simulate periodic peripheral refresh.
	if err := tt.Click("鼠标"); err != nil {
		t.Fatal(err)
	}
	a.applyPeripherals(
		hid.DeviceStatus{Name: "迈从 G87", Online: true, Battery: 80},
		hid.G87Performance{Valid: true, RateVal: 3, LightMode: 3, Brightness: 2, SleepMinutes: 10},
		hid.DeviceStatus{Name: "ATK A9", Online: true, Battery: 70},
		hid.AtkConfig{
			Valid:       true,
			PollingCode: 0x01,
			ActiveDpi:   1,
			DpiValues:   [4]int{800, 2400, 3200, 6400},
			Lod:         1,
			DebounceMs:  4,
			SleepUnits:  30,
		},
	)
	tt.Advance(300_000_000) // 300ms > 220ms DPI debounce
	if errMsg := a.ErrorMsg.Peek(); errMsg != "" {
		t.Fatalf("unexpected error from spurious HID write on refresh: %q", errMsg)
	}
}

func TestSleepRefreshPreservesCachedPeripheralConfig(t *testing.T) {
	a := NewDeskGearApp("", nil)
	a.applyPeripherals(
		hid.DeviceStatus{Name: "迈从 G87 键盘", Online: true, Battery: 80},
		hid.G87Performance{Valid: true, RateVal: 3, LightMode: 2, Brightness: 4},
		hid.DeviceStatus{Name: "ATK A9 NK 鼠标", Online: true, Battery: 70, VoltageMV: 3980},
		hid.AtkConfig{Valid: true, ActiveDpi: 1, DpiValues: [4]int{800, 1600, 2400, 3200}, PollingCode: 0x01},
	)

	// Simulate wireless devices entering sleep (receiver still Online, queries time out).
	a.applyPeripherals(
		hid.DeviceStatus{Name: "迈从 G87 键盘", Online: true, Battery: -1},
		hid.G87Performance{},
		hid.DeviceStatus{Name: "ATK A9 NK 鼠标", Online: true, Battery: -1},
		hid.AtkConfig{},
	)

	if !a.G87Perf.Peek().Valid || a.G87Status.Peek().Battery != 80 {
		t.Fatalf("expected cached G87 state to persist during sleep: status=%+v perf=%+v", a.G87Status.Peek(), a.G87Perf.Peek())
	}
	if !a.AtkCfg.Peek().Valid || a.AtkStatus.Peek().Battery != 70 {
		t.Fatalf("expected cached ATK state to persist during sleep: status=%+v cfg=%+v", a.AtkStatus.Peek(), a.AtkCfg.Peek())
	}

	// Unplugging the receiver (!Online) should clear cached config.
	a.applyPeripherals(
		hid.DeviceStatus{Name: "迈从 G87 键盘", Online: false, Battery: -1},
		hid.G87Performance{},
		hid.DeviceStatus{Name: "ATK A9 NK 鼠标", Online: false, Battery: -1},
		hid.AtkConfig{},
	)
	if a.G87Perf.Peek().Valid || a.AtkCfg.Peek().Valid {
		t.Fatalf("expected cached configs to clear when receiver is offline")
	}
}

func TestLowBatTemporaryMuteAndExpiry(t *testing.T) {
	a := NewDeskGearApp("", nil)
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, time.Local)
	a.nowFn = func() time.Time { return now }

	count := 0
	a.notifyHook = func(title, body string) { count++ }
	a.LowBatNotify.Set(true)
	a.LowBatThreshold.Set(20)
	a.LowBatRepeatMin.Set(0)

	st := tws.DefaultState()
	st.Connected = true
	st.LeftBattery = 15

	// Mute for 1 hour: low battery alert should be suppressed.
	a.MuteLowBat(time.Hour)
	if !a.IsLowBatMuted() {
		t.Fatal("expected IsLowBatMuted() == true after MuteLowBat(1h)")
	}
	a.applyTwsState(st)
	if count != 0 {
		t.Fatalf("expected 0 alerts while muted, got %d", count)
	}

	// Still muted at +59m.
	now = now.Add(59 * time.Minute)
	a.applyTwsState(st)
	if count != 0 {
		t.Fatalf("expected 0 alerts at +59m, got %d", count)
	}

	// Past +60m: mute auto-clears and alert fires.
	now = now.Add(2 * time.Minute)
	a.applyTwsState(st)
	if a.IsLowBatMuted() {
		t.Fatal("expected mute to clear after expiry")
	}
	if count != 1 {
		t.Fatalf("expected 1 alert after mute expiry, got %d", count)
	}

	// UI test: Settings mute button and restore button.
	tt := ui.NewTester(a.MainView, 900, 640)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("1 小时"); err != nil {
		t.Fatal(err)
	}
	if !a.IsLowBatMuted() {
		t.Fatal("expected clicking '1 小时' to enable mute")
	}
	if err := tt.Click("恢复提醒"); err != nil {
		t.Fatal(err)
	}
	if a.IsLowBatMuted() {
		t.Fatal("expected clicking '恢复提醒' to clear mute")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
}
