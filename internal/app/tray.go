package app

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"deskgear-go/internal/config"
)

// Run starts the DeskGear GUI application, tray icon, and background polling.
func (a *DeskGearApp) Run(startInTray bool) error {
	a.guiStarted.Store(true)
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		a.ShowMainWindow()
	})

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting.Store(true)

		a.postMu.Lock()
		tr := a.tray
		a.tray = nil
		win := a.mainWin
		fly := a.flyout
		a.postMu.Unlock()

		if tr != nil {
			tr.Destroy()
		}
		if fly != nil && !fly.IsDestroyed() {
			fly.Hide()
		}
		if win != nil && !win.IsDestroyed() {
			win.Hide()
		}

		done := make(chan struct{})
		go func() {
			a.twsClient.Disconnect()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(250 * time.Millisecond):
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if a.quitting.Load() || !a.MinimizeToTray.Peek() {
			mygo.App.Quit()
		}
	})

	stopTicker := make(chan struct{})
	defer close(stopTicker)

	mygo.App.WhenReady(func() {
		config.SyncAutoStartPath()
		SyncMyGoTheme(a.ThemeName.Peek())

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:         "DeskGear 桌面外设管家",
			Width:         900,
			Height:        640,
			MinWidth:      740,
			MinHeight:     520,
			StateKey:      "deskgear-main",
			TitleBarStyle: mygo.TitleBarHidden,
			Opacity:       a.AlphaPct.Peek() / 100.0,
			AlwaysOnTop:   a.AlwaysOnTop.Peek(),
			Hidden:        startInTray,
			Content:       ui.View(a.MainView),
		})
		if len(a.icon) > 0 {
			_ = win.SetIcon(a.icon)
		}

		win.OnClose(func(e *mygo.CloseEvent) {
			a.postMu.Lock()
			hasTray := a.tray != nil
			a.postMu.Unlock()
			if !a.quitting.Load() && a.MinimizeToTray.Peek() && hasTray {
				e.PreventDefault()
				win.Hide()
			}
		})

		a.postMu.Lock()
		a.mainWin = win
		a.postMu.Unlock()

		a.setupTray()
		a.postMu.Lock()
		hasTray := a.tray != nil
		a.postMu.Unlock()
		if startInTray && !hasTray {
			win.Show()
		}
		a.applyWindowPrefs()

		// Kick off initial hardware discovery and 60s refresh loop.
		a.ConnectTwsAsync(true)
		go StartTickerLoop(a, stopTicker)
	})

	return mygo.App.Run()
}

func (a *DeskGearApp) setupTray() {
	if len(a.icon) == 0 {
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:    a.icon,
		ToolTip: a.BuildTooltip(),
	})
	if err != nil {
		log.Println("tray init failed:", err)
		return
	}
	a.postMu.Lock()
	a.tray = tray
	a.postMu.Unlock()

	if runtime.GOOS == "linux" {
		tray.SetMenu(a.buildTrayMenu())
	} else {
		tray.OnClick(func() { a.ToggleFlyout() })
		tray.OnRightClick(func() {
			a.postMu.Lock()
			fly := a.flyout
			a.postMu.Unlock()
			if fly != nil && !fly.IsDestroyed() {
				fly.Close()
			}
			// On Windows, mygo automatically calls PopUpMenu right after OnRightClick
			// whenever t.menu != nil; calling PopUpMenu manually here would open it twice.
			tray.SetMenu(a.buildTrayMenu())
		})
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.postMu.Lock()
		tr := a.tray
		a.tray = nil
		a.postMu.Unlock()
		if tr != nil {
			tr.Destroy()
		}
	})
}

func (a *DeskGearApp) buildTrayMenu() *mygo.Menu {
	muteSub := []*mygo.MenuItem{
		{Label: "30 分钟", Click: func(*mygo.MenuItem, *mygo.Window) { a.MuteLowBat(30 * time.Minute) }},
		{Label: "1 小时", Click: func(*mygo.MenuItem, *mygo.Window) { a.MuteLowBat(1 * time.Hour) }},
		{Label: "2 小时", Click: func(*mygo.MenuItem, *mygo.Window) { a.MuteLowBat(2 * time.Hour) }},
		{Label: "4 小时", Click: func(*mygo.MenuItem, *mygo.Window) { a.MuteLowBat(4 * time.Hour) }},
	}

	items := []*mygo.MenuItem{
		{Label: "显示快捷浮窗 (Mini)", Click: func(*mygo.MenuItem, *mygo.Window) { a.ToggleFlyout() }},
		{Label: "打开 DeskGear 主面板", Click: func(*mygo.MenuItem, *mygo.Window) { a.ShowMainWindow() }},
		mygo.Separator(),
		{Label: "耳机：开启降噪", Click: func(*mygo.MenuItem, *mygo.Window) { a.SetAnc(0x00) }},
		{Label: "耳机：通透模式", Click: func(*mygo.MenuItem, *mygo.Window) { a.SetAnc(0x02) }},
		{Label: "耳机：关闭降噪", Click: func(*mygo.MenuItem, *mygo.Window) { a.SetAnc(0x01) }},
		mygo.Separator(),
	}
	if a.IsLowBatMuted() {
		until := a.LowBatMuteUntil.Peek()
		items = append(items, &mygo.MenuItem{
			Label: "恢复低电提醒（静音至 " + until.Format("15:04") + "）",
			Click: func(*mygo.MenuItem, *mygo.Window) { a.MuteLowBat(0) },
		})
	}
	items = append(items,
		&mygo.MenuItem{Label: "临时关闭低电提醒", Submenu: muteSub},
		mygo.Separator(),
		&mygo.MenuItem{Label: "立即刷新设备状态", Click: func(*mygo.MenuItem, *mygo.Window) { a.RefreshAllAsync() }},
		&mygo.MenuItem{Label: "退出 DeskGear", Click: func(*mygo.MenuItem, *mygo.Window) { a.ForceQuit() }},
	)
	return mygo.NewMenu(items)
}

func (a *DeskGearApp) refreshTrayTooltip() {
	a.postMu.Lock()
	tray := a.tray
	a.postMu.Unlock()
	if tray != nil {
		tray.SetToolTip(a.BuildTooltip())
	}
}

// ShowMainWindow brings the primary tabbed control panel to the front.
func (a *DeskGearApp) ShowMainWindow() {
	a.postMu.Lock()
	win := a.mainWin
	fly := a.flyout
	a.postMu.Unlock()

	if fly != nil && !fly.IsDestroyed() {
		fly.Close()
	}
	if win == nil || win.IsDestroyed() {
		return
	}
	if win.IsMinimized() {
		win.Restore()
	}
	win.Show()
	win.Focus()
}

// HideToTray hides the main window into the tray.
func (a *DeskGearApp) HideToTray() {
	a.postMu.Lock()
	win := a.mainWin
	a.postMu.Unlock()
	if win != nil && !win.IsDestroyed() {
		win.Hide()
	}
}

// ToggleFlyout opens or closes the compact tray flyout card.
func (a *DeskGearApp) ToggleFlyout() {
	a.postMu.Lock()
	fly := a.flyout
	tray := a.tray
	win := a.mainWin
	a.postMu.Unlock()

	if fly != nil && !fly.IsDestroyed() {
		fly.Close()
		return
	}

	opts := mygo.FlyoutOptions{
		Placement: mygo.PlacementBottom,
		Gap:       6,
		Width:     330,
		Height:    460,
		Focusable: true,
		Shadow:    true,
		Popover:   true,
		Content:   ui.View(a.MiniFlyoutView),
	}
	if tray != nil {
		opts.Tray = tray
	} else if win != nil && !win.IsDestroyed() {
		opts.Parent = win
		opts.Anchor = mygo.Rectangle{X: 20, Y: 20, Width: 80, Height: 30}
	}

	f := mygo.NewFlyout(opts)
	f.SetOpacity(a.AlphaPct.Peek() / 100.0)
	f.OnClosed(func() {
		a.postMu.Lock()
		if a.flyout == f {
			a.flyout = nil
		}
		a.postMu.Unlock()
	})
	a.postMu.Lock()
	a.flyout = f
	a.postMu.Unlock()
}

// ForceQuit exits DeskGear cleanly regardless of minimize-to-tray preference.
func (a *DeskGearApp) ForceQuit() {
	a.quitting.Store(true)
	mygo.App.Quit()
}
