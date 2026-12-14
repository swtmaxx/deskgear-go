package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"deskgear-go/internal/app"
	"deskgear-go/internal/tws"
)

//go:embed resources/icon.png
var embeddedIconPNG []byte

func runCLI(mac string, anc, eq, find int) int {
	client := tws.NewClient(nil)
	if err := client.Connect(mac); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer client.Disconnect()

	time.Sleep(400 * time.Millisecond)
	if anc >= 0 {
		if err := client.SetAncMode(byte(anc)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("已发送降噪切换指令: %s\n", tws.AncModeName(anc))
		time.Sleep(1500 * time.Millisecond)
	}
	if eq >= 0 {
		if err := client.SetEqMode(byte(eq)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("已发送音效切换指令: %s\n", tws.EqModeName(eq))
		time.Sleep(300 * time.Millisecond)
	}
	if find >= 0 {
		if err := client.SetFindRing(find == 1); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		time.Sleep(200 * time.Millisecond)
	}

	s := client.GetState()
	fmtBat := func(v int, chg bool) string {
		if v < 0 {
			return "--"
		}
		if chg {
			return fmt.Sprintf("%d%% ⚡", v)
		}
		return fmt.Sprintf("%d%%", v)
	}
	fmt.Printf("设备: %s (%s) | 固件: %s | MAC: %s\n", s.Model, s.Chip, s.Firmware, s.MAC)
	fmt.Printf("电量: 左耳 %s | 右耳 %s | 充电盒 %s\n",
		fmtBat(s.LeftBattery, s.LeftCharging),
		fmtBat(s.RightBattery, s.RightCharging),
		fmtBat(s.CaseBattery, s.CaseCharging))
	fmt.Printf("状态: 降噪=%s | 音效=%s | 佩戴检测=%v\n",
		tws.AncModeName(s.AncMode), tws.EqModeName(s.EqMode), s.WearDetectEnabled)
	return 0
}

func main() {
	mac := flag.String("mac", "", "指定蓝牙 MAC 地址（默认自动从注册表识别）")
	status := flag.Bool("status", false, "命令行打印当前状态后退出")
	anc := flag.Int("anc", -1, "设置降噪: 0=降噪, 1=关闭, 2=通透")
	eq := flag.Int("eq", -1, "设置音效: 0=标准, 1=人声, 2=低音, 3=高音, 5=听书")
	find := flag.Int("find", -1, "查找耳机响铃: 1=响铃, 0=停止")
	trayMode := flag.Bool("tray", false, "启动后直接最小化到系统托盘")
	flag.Parse()

	if *status || *anc >= 0 || *eq >= 0 || *find >= 0 {
		if *anc >= 0 && *anc != 0 && *anc != 1 && *anc != 2 {
			fmt.Fprintf(os.Stderr, "无效的 --anc 参数: %d（仅支持 0=降噪, 1=关闭, 2=通透）\n", *anc)
			os.Exit(2)
		}
		if *eq >= 0 && *eq != 0 && *eq != 1 && *eq != 2 && *eq != 3 && *eq != 5 {
			fmt.Fprintf(os.Stderr, "无效的 --eq 参数: %d（仅支持 0=标准, 1=人声, 2=低音, 3=高音, 5=听书）\n", *eq)
			os.Exit(2)
		}
		if *find >= 0 && *find != 0 && *find != 1 {
			fmt.Fprintf(os.Stderr, "无效的 --find 参数: %d（仅支持 0=停止, 1=响铃）\n", *find)
			os.Exit(2)
		}
		os.Exit(runCLI(*mac, *anc, *eq, *find))
	}

	deskApp := app.NewDeskGearApp(*mac, embeddedIconPNG)
	if err := deskApp.Run(*trayMode); err != nil {
		log.Fatal(err)
	}
}
