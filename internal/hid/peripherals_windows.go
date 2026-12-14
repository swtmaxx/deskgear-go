//go:build windows

package hid

import (
	"encoding/binary"
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

const (
	digcfPresent         = 0x00000002
	digcfDeviceInterface = 0x00000010

	genericRead        = 0x80000000
	genericWrite       = 0x40000000
	fileShareRead      = 0x00000001
	fileShareWrite     = 0x00000002
	openExisting       = 3
	fileFlagOverlapped = 0x40000000
	invalidHandle      = ^uintptr(0)
	waitObject0        = 0
	errorIOPending     = syscall.Errno(997)
)

var (
	g87Mu sync.Mutex
	atkMu sync.Mutex

	hidDLL      = syscall.NewLazyDLL("hid.dll")
	setupapiDLL = syscall.NewLazyDLL("setupapi.dll")
	kernel32DLL = syscall.NewLazyDLL("kernel32.dll")

	procHidDGetHidGuid    = hidDLL.NewProc("HidD_GetHidGuid")
	procHidDGetAttributes = hidDLL.NewProc("HidD_GetAttributes")
	procHidDGetPreparsed  = hidDLL.NewProc("HidD_GetPreparsedData")
	procHidDFreePreparsed = hidDLL.NewProc("HidD_FreePreparsedData")
	procHidPGetCaps       = hidDLL.NewProc("HidP_GetCaps")

	procSetupDiGetClassDevs = setupapiDLL.NewProc("SetupDiGetClassDevsW")
	procSetupDiEnumIfaces   = setupapiDLL.NewProc("SetupDiEnumDeviceInterfaces")
	procSetupDiGetIfaceDet  = setupapiDLL.NewProc("SetupDiGetDeviceInterfaceDetailW")
	procSetupDiDestroyInfo  = setupapiDLL.NewProc("SetupDiDestroyDeviceInfoList")

	procCreateFileW          = kernel32DLL.NewProc("CreateFileW")
	procCloseHandle          = kernel32DLL.NewProc("CloseHandle")
	procWriteFile            = kernel32DLL.NewProc("WriteFile")
	procReadFile             = kernel32DLL.NewProc("ReadFile")
	procCreateEventW         = kernel32DLL.NewProc("CreateEventW")
	procResetEvent           = kernel32DLL.NewProc("ResetEvent")
	procWaitForSingleObject  = kernel32DLL.NewProc("WaitForSingleObject")
	procCancelIoEx           = kernel32DLL.NewProc("CancelIoEx")
	procGetOverlappedResult  = kernel32DLL.NewProc("GetOverlappedResult")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type spDeviceInterfaceData struct {
	cbSize             uint32
	interfaceClassGuid guid
	flags              uint32
	reserved           uintptr
}

type hiddAttributes struct {
	size          uint32
	vendorID      uint16
	productID     uint16
	versionNumber uint16
}

type hidpCaps struct {
	usage                     uint16
	usagePage                 uint16
	inputReportByteLength     uint16
	outputReportByteLength    uint16
	featureReportByteLength   uint16
	reserved                  [17]uint16
	numberLinkCollectionNodes uint16
	numberInputButtonCaps     uint16
	numberInputValueCaps      uint16
	numberInputDataIndices    uint16
	numberOutputButtonCaps    uint16
	numberOutputValueCaps     uint16
	numberOutputDataIndices   uint16
	numberFeatureButtonCaps   uint16
	numberFeatureValueCaps    uint16
	numberFeatureDataIndices  uint16
}

type overlapped struct {
	internal     uintptr
	internalHigh uintptr
	offset       uint32
	offsetHigh   uint32
	hEvent       uintptr
}

func detailDataCbSize() uint32 {
	// SP_DEVICE_INTERFACE_DETAIL_DATA_W: 4-byte cbSize + WCHAR[1] => 6 bytes on 32-bit, 8 bytes on 64-bit.
	if unsafe.Sizeof(uintptr(0)) == 8 {
		return 8
	}
	return 6
}

func findHIDPaths(vid, pid, usagePage uint16) []string {
	var hidGuid guid
	procHidDGetHidGuid.Call(uintptr(unsafe.Pointer(&hidGuid)))

	devInfo, _, _ := procSetupDiGetClassDevs.Call(uintptr(unsafe.Pointer(&hidGuid)), 0, 0, digcfPresent|digcfDeviceInterface)
	if devInfo == invalidHandle {
		return nil
	}
	defer procSetupDiDestroyInfo.Call(devInfo)

	var paths []string
	var ifData spDeviceInterfaceData
	ifData.cbSize = uint32(unsafe.Sizeof(ifData))

	for idx := uint32(0); ; idx++ {
		ok, _, _ := procSetupDiEnumIfaces.Call(devInfo, 0, uintptr(unsafe.Pointer(&hidGuid)), uintptr(idx), uintptr(unsafe.Pointer(&ifData)))
		if ok == 0 {
			break
		}
		var reqSize uint32
		procSetupDiGetIfaceDet.Call(devInfo, uintptr(unsafe.Pointer(&ifData)), 0, 0, uintptr(unsafe.Pointer(&reqSize)), 0)
		if reqSize < 6 {
			continue
		}
		buf := make([]byte, reqSize)
		*(*uint32)(unsafe.Pointer(&buf[0])) = detailDataCbSize()
		okDet, _, _ := procSetupDiGetIfaceDet.Call(devInfo, uintptr(unsafe.Pointer(&ifData)), uintptr(unsafe.Pointer(&buf[0])), uintptr(reqSize), 0, 0)
		if okDet == 0 {
			continue
		}
		pathPtr := (*uint16)(unsafe.Pointer(&buf[4]))
		path := syscall.UTF16ToString(unsafe.Slice(pathPtr, (len(buf)-4)/2))

		h := openHID(path, true)
		if h == invalidHandle {
			h = openHID(path, false)
		}
		if h == invalidHandle {
			continue
		}
		var attr hiddAttributes
		attr.size = uint32(unsafe.Sizeof(attr))
		okAttr, _, _ := procHidDGetAttributes.Call(h, uintptr(unsafe.Pointer(&attr)))
		var caps hidpCaps
		var preparsed uintptr
		okPP, _, _ := procHidDGetPreparsed.Call(h, uintptr(unsafe.Pointer(&preparsed)))
		if okPP != 0 {
			procHidPGetCaps.Call(preparsed, uintptr(unsafe.Pointer(&caps)))
			procHidDFreePreparsed.Call(preparsed)
		}
		procCloseHandle.Call(h)

		if okAttr != 0 && attr.vendorID == vid && attr.productID == pid && (usagePage == 0 || caps.usagePage == usagePage) {
			paths = append(paths, path)
		}
	}
	return paths
}

func openHID(path string, rw bool) uintptr {
	p, _ := syscall.UTF16PtrFromString(path)
	access := uintptr(0)
	if rw {
		access = genericRead | genericWrite
	}
	h, _, _ := procCreateFileW.Call(
		uintptr(unsafe.Pointer(p)),
		access,
		fileShareRead|fileShareWrite,
		0,
		openExisting,
		fileFlagOverlapped,
		0,
	)
	return h
}

// writeOverlapped writes out to an overlapped HID handle and waits up to timeoutMs.
// On timeout it cancels the specific I/O via CancelIoEx and waits for GetOverlappedResult
// before returning so the driver never writes to freed memory.
func writeOverlapped(h, ev uintptr, out []byte, timeoutMs uint32) error {
	if len(out) == 0 {
		return fmt.Errorf("空 HID 写缓冲区")
	}
	procResetEvent.Call(ev)
	ov := overlapped{hEvent: ev}
	var written uint32
	ok, _, lastErr := procWriteFile.Call(
		h,
		uintptr(unsafe.Pointer(&out[0])),
		uintptr(len(out)),
		uintptr(unsafe.Pointer(&written)),
		uintptr(unsafe.Pointer(&ov)),
	)
	if ok != 0 {
		return nil
	}
	if errno, okErr := lastErr.(syscall.Errno); !okErr || errno != errorIOPending {
		return fmt.Errorf("HID 写入失败: %v", lastErr)
	}
	w, _, _ := procWaitForSingleObject.Call(ev, uintptr(timeoutMs))
	if w != waitObject0 {
		procCancelIoEx.Call(h, uintptr(unsafe.Pointer(&ov)))
		var n uint32
		procGetOverlappedResult.Call(h, uintptr(unsafe.Pointer(&ov)), uintptr(unsafe.Pointer(&n)), 1)
		return fmt.Errorf("HID 写入超时")
	}
	var n uint32
	okRes, _, resErr := procGetOverlappedResult.Call(h, uintptr(unsafe.Pointer(&ov)), uintptr(unsafe.Pointer(&n)), 1)
	if okRes == 0 {
		return fmt.Errorf("HID 写入未完成: %v", resErr)
	}
	return nil
}

// readOverlapped reads into buf from an overlapped HID handle and waits up to timeoutMs.
func readOverlapped(h, ev uintptr, buf []byte, timeoutMs uint32) (int, error) {
	if len(buf) == 0 {
		return 0, fmt.Errorf("空 HID 读缓冲区")
	}
	procResetEvent.Call(ev)
	ov := overlapped{hEvent: ev}
	var readBytes uint32
	ok, _, lastErr := procReadFile.Call(
		h,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&readBytes)),
		uintptr(unsafe.Pointer(&ov)),
	)
	if ok != 0 {
		return int(readBytes), nil
	}
	if errno, okErr := lastErr.(syscall.Errno); !okErr || errno != errorIOPending {
		return 0, fmt.Errorf("HID 读取失败: %v", lastErr)
	}
	w, _, _ := procWaitForSingleObject.Call(ev, uintptr(timeoutMs))
	if w != waitObject0 {
		procCancelIoEx.Call(h, uintptr(unsafe.Pointer(&ov)))
		var n uint32
		procGetOverlappedResult.Call(h, uintptr(unsafe.Pointer(&ov)), uintptr(unsafe.Pointer(&n)), 1)
		return 0, fmt.Errorf("HID 读取超时")
	}
	var n uint32
	okRes, _, resErr := procGetOverlappedResult.Call(h, uintptr(unsafe.Pointer(&ov)), uintptr(unsafe.Pointer(&n)), 1)
	if okRes == 0 {
		return 0, fmt.Errorf("HID 读取未完成: %v", resErr)
	}
	return int(n), nil
}

func exchangeReport(path string, out []byte, inSize int, match func([]byte) bool) ([]byte, error) {
	h := openHID(path, true)
	if h == invalidHandle {
		return nil, fmt.Errorf("打开 HID 设备失败")
	}
	defer procCloseHandle.Call(h)

	evW, _, _ := procCreateEventW.Call(0, 1, 0, 0)
	if evW == 0 {
		return nil, fmt.Errorf("创建写事件句柄失败")
	}
	defer procCloseHandle.Call(evW)

	evR, _, _ := procCreateEventW.Call(0, 1, 0, 0)
	if evR == 0 {
		return nil, fmt.Errorf("创建读事件句柄失败")
	}
	defer procCloseHandle.Call(evR)

	if err := writeOverlapped(h, evW, out, 300); err != nil {
		return nil, err
	}

	inBuf := make([]byte, inSize)
	for attempt := 0; attempt < 6; attempt++ {
		n, err := readOverlapped(h, evR, inBuf, 400)
		if err != nil {
			return nil, err
		}
		if n > 0 && match(inBuf[:n]) {
			res := make([]byte, len(inBuf))
			copy(res, inBuf)
			return res, nil
		}
	}
	return nil, fmt.Errorf("未收到匹配的 HID 响应")
}

func QueryMchoseG87() DeviceStatus {
	g87Mu.Lock()
	defer g87Mu.Unlock()
	st := DeviceStatus{Name: "迈从 G87 键盘", Battery: -1}
	paths := findHIDPaths(MchoseVID, MchoseG87, 0xFF02)
	if len(paths) == 0 {
		return st
	}
	st.Online = true
	req := make([]byte, 20)
	req[0] = 0x13
	req[1] = 0x4A
	req[2] = 0x01
	for _, p := range paths {
		resp, err := exchangeReport(p, req, 20, func(b []byte) bool {
			return len(b) >= 6 && b[0] == 0x13 && b[1] == 0x4A && b[5] <= 100
		})
		if err == nil {
			st.Battery = int(resp[5])
			return st
		}
	}
	return st
}

func QueryG87Performance() (G87Performance, error) {
	g87Mu.Lock()
	defer g87Mu.Unlock()
	var perf G87Performance
	paths := findHIDPaths(MchoseVID, MchoseG87, 0xFF02)
	if len(paths) == 0 {
		return perf, fmt.Errorf("未检测到迈从 G87 键盘")
	}

	req := make([]byte, 20)
	req[0] = 0x13
	req[1] = 0x44
	req[2] = 0x01

	for _, p := range paths {
		h := openHID(p, true)
		if h == invalidHandle {
			continue
		}
		evW, _, _ := procCreateEventW.Call(0, 1, 0, 0)
		evR, _, _ := procCreateEventW.Call(0, 1, 0, 0)
		if evW == 0 || evR == 0 {
			if evW != 0 {
				procCloseHandle.Call(evW)
			}
			if evR != 0 {
				procCloseHandle.Call(evR)
			}
			procCloseHandle.Call(h)
			continue
		}

		var payload []byte
		if err := writeOverlapped(h, evW, req, 300); err == nil {
			inBuf := make([]byte, 20)
			for chunk := 0; chunk < 14; chunk++ {
				n, rErr := readOverlapped(h, evR, inBuf, 500)
				if rErr != nil || n < 5 {
					break
				}
				if inBuf[0] == 0x13 && inBuf[1] == 0x44 {
					total := int(inBuf[2])
					seq := int(inBuf[3])
					clen := int(inBuf[4])
					if clen > 14 {
						clen = 14
					}
					if 5+clen <= len(inBuf) {
						payload = append(payload, inBuf[5:5+clen]...)
					}
					if seq+1 >= total {
						break
					}
				}
			}
		}
		procCloseHandle.Call(evW)
		procCloseHandle.Call(evR)
		procCloseHandle.Call(h)

		if len(payload) >= 128 {
			copy(perf.Raw[:], payload[:128])
			perf.Valid = true
			perf.RateVal = payload[1]
			perf.LatencySwitch = payload[3]
			perf.LightType = payload[9]
			perf.LightMode = payload[10]
			perf.WinKeySwitch = payload[15]
			perf.SleepMinutes = payload[24]
			perf.MacSwitch = payload[27]
			perf.Brightness = payload[58]
			return perf, nil
		}
	}
	return perf, fmt.Errorf("读取迈从 G87 配置失败")
}

func WriteG87Performance(perf G87Performance) error {
	if !perf.Valid {
		return fmt.Errorf("迈从 G87 配置尚未读取")
	}
	g87Mu.Lock()
	defer g87Mu.Unlock()
	perf.Raw[1] = perf.RateVal
	perf.Raw[3] = perf.LatencySwitch
	perf.Raw[9] = perf.LightType
	perf.Raw[10] = perf.LightMode
	perf.Raw[15] = perf.WinKeySwitch
	perf.Raw[24] = perf.SleepMinutes
	perf.Raw[27] = perf.MacSwitch
	perf.Raw[58] = perf.Brightness

	paths := findHIDPaths(MchoseVID, MchoseG87, 0xFF02)
	if len(paths) == 0 {
		return fmt.Errorf("未检测到迈从 G87 键盘")
	}

	const totalChunks = 10
	for _, p := range paths {
		h := openHID(p, true)
		if h == invalidHandle {
			continue
		}
		evW, _, _ := procCreateEventW.Call(0, 1, 0, 0)
		evR, _, _ := procCreateEventW.Call(0, 1, 0, 0)
		if evW == 0 || evR == 0 {
			if evW != 0 {
				procCloseHandle.Call(evW)
			}
			if evR != 0 {
				procCloseHandle.Call(evR)
			}
			procCloseHandle.Call(h)
			continue
		}

		okAll := true
		ackBuf := make([]byte, 20)
		for seq := 0; seq < totalChunks; seq++ {
			start := seq * 14
			end := start + 14
			if end > 128 {
				end = 128
			}
			clen := end - start

			pkt := make([]byte, 20)
			pkt[0] = 0x13
			pkt[1] = 0x04
			pkt[2] = totalChunks
			pkt[3] = byte(seq)
			pkt[4] = byte(clen)
			copy(pkt[5:5+clen], perf.Raw[start:end])

			var sum byte
			for i := 0; i < 19; i++ {
				sum += pkt[i]
			}
			pkt[19] = sum

			if err := writeOverlapped(h, evW, pkt, 300); err != nil {
				okAll = false
				break
			}
			if _, err := readOverlapped(h, evR, ackBuf, 300); err != nil {
				okAll = false
				break
			}
		}

		procCloseHandle.Call(evW)
		procCloseHandle.Call(evR)
		procCloseHandle.Call(h)
		if okAll {
			return nil
		}
	}
	return fmt.Errorf("写入迈从 G87 配置失败")
}

func QueryAtkConfig() (AtkConfig, error) {
	atkMu.Lock()
	defer atkMu.Unlock()
	var cfg AtkConfig
	var paths []string
	for _, pid := range []uint16{AtkA9Wire, AtkA9PID} {
		paths = append(paths, findHIDPaths(AtkVID, pid, 0xFF02)...)
	}
	if len(paths) == 0 {
		return cfg, fmt.Errorf("未检测到 ATK A9 鼠标")
	}

	readReg := func(p string, cmd, addrLo, length byte) ([]byte, error) {
		return exchangeReport(p, makeAtkReq(cmd, 0x00, 0x00, addrLo, length, nil), 17, func(b []byte) bool {
			if len(b) < 6 || b[0] != 0x08 || b[1] != cmd {
				return false
			}
			if cmd == 0x08 && b[4] != addrLo {
				return false
			}
			return true
		})
	}

	for _, p := range paths {
		r0, err := readReg(p, 0x08, 0x00, 0x0A)
		if err != nil || len(r0) < 12 {
			continue
		}
		cfg.PollingCode = r0[6]
		cfg.DpiStages = r0[8]
		cfg.ActiveDpi = r0[10]

		if rA, err := readReg(p, 0x08, 0x0A, 0x04); err == nil && len(rA) >= 8 {
			cfg.Lod = rA[6]
		}
		if rD1, err := readReg(p, 0x08, 0x0C, 0x08); err == nil && len(rD1) >= 14 {
			cfg.DpiValues[0] = DecodeAtkDpi(rD1[6])
			cfg.DpiValues[1] = DecodeAtkDpi(rD1[10])
		}
		if rD2, err := readReg(p, 0x08, 0x14, 0x08); err == nil && len(rD2) >= 14 {
			cfg.DpiValues[2] = DecodeAtkDpi(rD2[6])
			cfg.DpiValues[3] = DecodeAtkDpi(rD2[10])
		}
		if rA9, err := readReg(p, 0x08, 0xA9, 0x0A); err == nil && len(rA9) >= 16 {
			cfg.DebounceMs = rA9[6]
			cfg.MotionSync = rA9[8]
			cfg.SleepUnits = rA9[10]
			cfg.AngleSnap = rA9[12]
			cfg.Ripple = rA9[14]
		}
		if rFw, err := readReg(p, 0x12, 0x00, 0x00); err == nil && len(rFw) >= 8 {
			cfg.Firmware = fmt.Sprintf("V%d.%02x", rFw[6], rFw[7])
		}
		cfg.Valid = true
		return cfg, nil
	}
	return cfg, fmt.Errorf("读取 ATK A9 配置失败")
}

func WriteAtkRegPair(addr uint16, val byte) error {
	atkMu.Lock()
	defer atkMu.Unlock()
	var paths []string
	for _, pid := range []uint16{AtkA9Wire, AtkA9PID} {
		paths = append(paths, findHIDPaths(AtkVID, pid, 0xFF02)...)
	}
	if len(paths) == 0 {
		return fmt.Errorf("未检测到 ATK A9 鼠标")
	}
	addrHi := byte(addr >> 8)
	addrLo := byte(addr & 0xFF)
	req := makeAtkReq(0x07, 0x00, addrHi, addrLo, 0x02, []byte{val, 0x55 - val})
	for _, p := range paths {
		_, err := exchangeReport(p, req, 17, func(b []byte) bool {
			return len(b) >= 5 && b[0] == 0x08 && b[1] == 0x07 && b[2] == 0x00 && b[4] == addrLo
		})
		if err == nil {
			return nil
		}
	}
	return fmt.Errorf("写入 ATK A9 寄存器 0x%04x 失败", addr)
}

func WriteAtkDpiValue(stage byte, dpi int) error {
	if stage >= 4 {
		return fmt.Errorf("无效的 DPI 档位: %d", stage)
	}
	atkMu.Lock()
	defer atkMu.Unlock()
	var paths []string
	for _, pid := range []uint16{AtkA9Wire, AtkA9PID} {
		paths = append(paths, findHIDPaths(AtkVID, pid, 0xFF02)...)
	}
	if len(paths) == 0 {
		return fmt.Errorf("未检测到 ATK A9 鼠标")
	}
	raw := EncodeAtkDpi(dpi)
	chk := byte(0x55 - raw - raw)
	addrLo := byte(0x0C + stage*4)
	req := makeAtkReq(0x07, 0x00, 0x00, addrLo, 0x04, []byte{raw, raw, 0x00, chk})
	for _, p := range paths {
		_, err := exchangeReport(p, req, 17, func(b []byte) bool {
			return len(b) >= 5 && b[0] == 0x08 && b[1] == 0x07 && b[2] == 0x00 && b[4] == addrLo
		})
		if err == nil {
			return nil
		}
	}
	return fmt.Errorf("写入 ATK A9 DPI 失败")
}

func QueryAtkA9() DeviceStatus {
	atkMu.Lock()
	defer atkMu.Unlock()
	st := DeviceStatus{Name: "ATK A9 NK 鼠标", Battery: -1}
	var paths []string
	for _, pid := range []uint16{AtkA9Wire, AtkA9PID} {
		paths = append(paths, findHIDPaths(AtkVID, pid, 0xFF02)...)
	}
	if len(paths) == 0 {
		return st
	}
	st.Online = true
	req := make([]byte, 17)
	req[0] = 0x08
	req[1] = 0x04
	req[16] = 0x49
	for _, p := range paths {
		resp, err := exchangeReport(p, req, 17, func(b []byte) bool {
			return len(b) >= 10 && b[0] == 0x08 && b[1] == 0x04 && b[6] <= 100
		})
		if err == nil {
			st.Battery = int(resp[6])
			st.Charging = resp[7] != 0
			st.VoltageMV = int(binary.BigEndian.Uint16(resp[8:10]))
			return st
		}
	}
	return st
}
