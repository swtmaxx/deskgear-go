//go:build !windows

package hid

import "fmt"

func QueryMchoseG87() DeviceStatus {
	return DeviceStatus{Name: "迈从 G87 键盘", Battery: -1}
}

func QueryG87Performance() (G87Performance, error) {
	return G87Performance{}, fmt.Errorf("HID 外设控制仅支持 Windows 系统")
}

func WriteG87Performance(G87Performance) error {
	return fmt.Errorf("HID 外设控制仅支持 Windows 系统")
}

func QueryAtkConfig() (AtkConfig, error) {
	return AtkConfig{}, fmt.Errorf("HID 外设控制仅支持 Windows 系统")
}

func WriteAtkRegPair(uint16, byte) error {
	return fmt.Errorf("HID 外设控制仅支持 Windows 系统")
}

func WriteAtkDpiValue(byte, int) error {
	return fmt.Errorf("HID 外设控制仅支持 Windows 系统")
}

func QueryAtkA9() DeviceStatus {
	return DeviceStatus{Name: "ATK A9 鼠标", Battery: -1}
}
