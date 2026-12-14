package hid

import (
	"fmt"
	"math"
)

const (
	MchoseVID uint16 = 0x41E4
	MchoseG87 uint16 = 0x2001
	AtkVID    uint16 = 0x373B
	AtkA9PID  uint16 = 0x10C9 // 2.4G wireless receiver
	AtkA9Wire uint16 = 0x1116 // wired / charging mode
)

type DeviceStatus struct {
	Name      string
	Online    bool
	Battery   int // -1 = unknown
	Charging  bool
	VoltageMV int // 0 = unknown
}

type G87Performance struct {
	Valid         bool
	Raw           [128]byte
	RateVal       byte // 0=125Hz, 1=250Hz, 2=500Hz, 3=1000Hz
	LatencySwitch byte // 0=off, 1=on
	LightType     byte
	LightMode     byte // 0=off, 1=static, etc.
	WinKeySwitch  byte // 0=off, 1=locked
	SleepMinutes  byte // e.g. 1, 3, 5, 10, 20, 30
	MacSwitch     byte // 0=Win, 1=Mac
	Brightness    byte // 0..4
}

func G87RateName(v byte) string {
	switch v {
	case 1:
		return "250 Hz"
	case 2:
		return "500 Hz"
	case 3:
		return "1000 Hz"
	default:
		return fmt.Sprintf("档位 %d", v)
	}
}

type LightModeOption struct {
	ID   byte
	Name string
}

var G87LightModes = []LightModeOption{
	{0, "关闭灯光"},
	{1, "常亮模式"},
	{2, "呼吸模式"},
	{3, "梦幻彩虹"},
	{4, "一触即发"},
	{5, "雨中漫步"},
	{7, "涟漪扩散"},
	{8, "繁星点点"},
	{10, "川流不息"},
	{11, "随波逐流"},
	{12, "如影随形"},
	{13, "正弦光波"},
	{15, "旋转风车"},
	{16, "七彩瀑布"},
	{17, "花开富贵"},
	{21, "自定义"},
}

func G87LightModeName(id byte) string {
	for _, m := range G87LightModes {
		if m.ID == id {
			return m.Name
		}
	}
	return fmt.Sprintf("模式 %d", id)
}

func G87LightModeNames() []string {
	out := make([]string, len(G87LightModes))
	for i, m := range G87LightModes {
		out[i] = m.Name
	}
	return out
}

func G87LightModeIDByName(name string) (byte, bool) {
	for _, m := range G87LightModes {
		if m.Name == name {
			return m.ID, true
		}
	}
	return 0, false
}

type AtkConfig struct {
	Valid       bool
	Firmware    string
	PollingCode byte // 08=125Hz, 04=250Hz, 02=500Hz, 01=1000Hz
	DpiStages   byte
	ActiveDpi   byte // 0-indexed (0..3)
	DpiValues   [4]int
	Lod         byte // 1=1mm, 2=2mm
	DebounceMs  byte // 0,1,2,4,8,15,20
	MotionSync  byte // 0/1
	SleepUnits  byte // units of 10s
	AngleSnap   byte // 0/1
	Ripple      byte // 0/1
}

func AtkPollingName(code byte) string {
	switch code {
	case 0x08:
		return "125 Hz"
	case 0x04:
		return "250 Hz"
	case 0x02:
		return "500 Hz"
	case 0x01:
		return "1000 Hz"
	default:
		return "--"
	}
}

func DecodeAtkDpi(raw byte) int {
	// ATK A9 NK sensor step: 800/19 ≈ 42.105 DPI per step.
	dpi := int(math.Round(float64(raw+1)*800.0/19.0/50.0)) * 50
	if dpi < 100 {
		dpi = 100
	}
	return dpi
}

func EncodeAtkDpi(dpi int) byte {
	if dpi < 100 {
		dpi = 100
	}
	if dpi > 10000 {
		dpi = 10000
	}
	v := int(math.Round(float64(dpi)*19.0/800.0)) - 1
	if v < 1 {
		v = 1
	}
	if v > 250 {
		v = 250
	}
	return byte(v)
}

func makeAtkReq(cmd, status, addrHi, addrLo, length byte, data []byte) []byte {
	req := make([]byte, 17)
	req[0] = 0x08
	req[1] = cmd
	req[2] = status
	req[3] = addrHi
	req[4] = addrLo
	req[5] = length
	for i := 0; i < len(data) && 6+i < 16; i++ {
		req[6+i] = data[i]
	}
	var sum byte
	for i := 0; i < 16; i++ {
		sum += req[i]
	}
	req[16] = 0x55 - sum
	return req
}
