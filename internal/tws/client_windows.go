//go:build windows

package tws

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	afBth          = 32
	sockStream     = 1
	bthProtoRfcomm = 3
	solSocket      = 0xFFFF
	soRcvTimeo     = 0x1006
	soSndTimeo     = 0x1005
	invalidSocket  = ^uintptr(0)
	wsaETimedOut   = 10060
	wsaEAddrInUse  = 10048

	hkeyLocalMachine = 0x80000002
	keyRead          = 0x20019
)

var (
	ws2_32          = syscall.NewLazyDLL("ws2_32.dll")
	procWSAStartup  = ws2_32.NewProc("WSAStartup")
	procSocket      = ws2_32.NewProc("socket")
	procSetSockOpt  = ws2_32.NewProc("setsockopt")
	procConnect     = ws2_32.NewProc("connect")
	procSend        = ws2_32.NewProc("send")
	procRecv        = ws2_32.NewProc("recv")
	procShutdown    = ws2_32.NewProc("shutdown")
	procCloseSocket = ws2_32.NewProc("closesocket")
	procWSAGetErr   = ws2_32.NewProc("WSAGetLastError")

	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyEx = advapi32.NewProc("RegOpenKeyExW")
	procRegEnumKeyEx = advapi32.NewProc("RegEnumKeyExW")
	procRegQueryVal  = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKey  = advapi32.NewProc("RegCloseKey")
)

func packSockAddrBth(mac uint64) [30]byte {
	var buf [30]byte
	binary.LittleEndian.PutUint16(buf[0:2], afBth)
	binary.LittleEndian.PutUint64(buf[2:10], mac)
	// UUID 00000837-d102-11e1-9b23-00025b00a5a5
	binary.LittleEndian.PutUint32(buf[10:14], 0x00000837)
	binary.LittleEndian.PutUint16(buf[14:16], 0xd102)
	binary.LittleEndian.PutUint16(buf[16:18], 0x11e1)
	copy(buf[18:26], []byte{0x9b, 0x23, 0x00, 0x02, 0x5b, 0x00, 0xa5, 0xa5})
	binary.LittleEndian.PutUint32(buf[26:30], 0)
	return buf
}

// FindVivoTWSMAC looks up a paired Bluetooth device matching keyword in the Windows registry.
func FindVivoTWSMAC(keyword string) string {
	subkey, _ := syscall.UTF16PtrFromString(`SYSTEM\CurrentControlSet\Services\BTHPORT\Parameters\Devices`)
	var hKey uintptr
	r0, _, _ := procRegOpenKeyEx.Call(hkeyLocalMachine, uintptr(unsafe.Pointer(subkey)), 0, keyRead, uintptr(unsafe.Pointer(&hKey)))
	if r0 != 0 {
		return ""
	}
	defer procRegCloseKey.Call(hKey)

	valName, _ := syscall.UTF16PtrFromString("Name")
	for idx := uint32(0); ; idx++ {
		var nameBuf [64]uint16
		nameLen := uint32(len(nameBuf))
		r, _, _ := procRegEnumKeyEx.Call(hKey, uintptr(idx), uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(unsafe.Pointer(&nameLen)), 0, 0, 0, 0)
		if r != 0 {
			break
		}
		devHex := syscall.UTF16ToString(nameBuf[:nameLen])
		if len(devHex) != 12 {
			continue
		}
		devPtr, _ := syscall.UTF16PtrFromString(devHex)
		var devKey uintptr
		if rOpen, _, _ := procRegOpenKeyEx.Call(hKey, uintptr(unsafe.Pointer(devPtr)), 0, keyRead, uintptr(unsafe.Pointer(&devKey))); rOpen == 0 {
			var raw [256]byte
			rawLen := uint32(len(raw))
			var valType uint32
			rQ, _, _ := procRegQueryVal.Call(devKey, uintptr(unsafe.Pointer(valName)), 0, uintptr(unsafe.Pointer(&valType)), uintptr(unsafe.Pointer(&raw[0])), uintptr(unsafe.Pointer(&rawLen)))
			procRegCloseKey.Call(devKey)
			if rQ == 0 && rawLen > 0 {
				devName := strings.TrimRight(string(raw[:rawLen]), "\x00")
				if strings.Contains(strings.ToLower(devName), strings.ToLower(keyword)) {
					return strings.ToUpper(fmt.Sprintf("%s:%s:%s:%s:%s:%s",
						devHex[0:2], devHex[2:4], devHex[4:6], devHex[6:8], devHex[8:10], devHex[10:12]))
				}
			}
		}
	}
	return ""
}

func (c *Client) ensureWSA() error {
	if c.wsaReady {
		return nil
	}
	var wsaData [512]byte
	r, _, _ := procWSAStartup.Call(0x0202, uintptr(unsafe.Pointer(&wsaData[0])))
	if r != 0 {
		return fmt.Errorf("WSAStartup failed: %d", r)
	}
	c.wsaReady = true
	return nil
}

func wsaErrCode(lastErr error) uintptr {
	if errno, ok := lastErr.(syscall.Errno); ok && errno != 0 {
		return uintptr(errno)
	}
	return 0
}

// Connect establishes an RFCOMM connection to the vivo TWS 3e earbuds.
func (c *Client) Connect(mac string) error {
	c.connectMu.Lock()
	defer c.connectMu.Unlock()

	if mac == "" {
		mac = FindVivoTWSMAC("vivo TWS")
	}
	if mac == "" {
		return errors.New("未在已配对蓝牙设备中找到 vivo TWS，请先在 Windows 蓝牙中配对并连接耳机。")
	}
	macVal, err := parseMAC(mac)
	if err != nil {
		return err
	}

	c.Disconnect()
	if err := c.ensureWSA(); err != nil {
		return err
	}

	sock, _, lastErr := procSocket.Call(afBth, sockStream, bthProtoRfcomm)
	if sock == invalidSocket {
		return fmt.Errorf("创建蓝牙 Socket 失败 (WSA %d)", wsaErrCode(lastErr))
	}

	timeout := int32(1000)
	procSetSockOpt.Call(sock, solSocket, soRcvTimeo, uintptr(unsafe.Pointer(&timeout)), 4)
	procSetSockOpt.Call(sock, solSocket, soSndTimeo, uintptr(unsafe.Pointer(&timeout)), 4)

	addr := packSockAddrBth(macVal)
	rc, _, lastErr := procConnect.Call(sock, uintptr(unsafe.Pointer(&addr[0])), uintptr(len(addr)))
	if rc != 0 {
		errCode := wsaErrCode(lastErr)
		procCloseSocket.Call(sock)
		if errCode == wsaEAddrInUse {
			return errors.New("蓝牙控制通道已被占用 (WSA 10048)，请先关闭其他控制台窗口再试。")
		}
		return fmt.Errorf("连接耳机失败 (WSA %d)，请确认耳机已开机并与电脑保持蓝牙连接。", errCode)
	}

	c.mu.Lock()
	c.sock = sock
	c.stopCh = make(chan struct{})
	c.doneCh = make(chan struct{})
	c.state = DefaultState()
	c.state.Connected = true
	c.state.MAC = strings.ToUpper(mac)
	stopCh := c.stopCh
	doneCh := c.doneCh
	c.mu.Unlock()
	c.emit()

	go c.readerLoop(sock, stopCh, doneCh)

	_ = c.SendCmd(4, VendorGAIA, 0x0300, nil)
	time.Sleep(50 * time.Millisecond)
	for cmd := uint16(0x0202); cmd <= 0x0206; cmd++ {
		_ = c.SendCmd(4, VendorVivo, cmd, nil)
		time.Sleep(30 * time.Millisecond)
	}
	_ = c.RefreshAll()
	return nil
}

// Disconnect closes the active RFCOMM socket and waits for the reader loop.
func (c *Client) Disconnect() {
	c.mu.Lock()
	sock := c.sock
	stopCh := c.stopCh
	doneCh := c.doneCh
	c.sock = invalidSocket
	c.stopCh = nil
	c.doneCh = nil
	c.state.Connected = false
	c.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if sock != invalidSocket {
		procShutdown.Call(sock, 2) // SD_BOTH unblocks pending send/recv
		c.sendMu.Lock()
		procCloseSocket.Call(sock)
		c.sendMu.Unlock()
	}
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	c.emit()
}

// SendCmd transmits a single GAIA/vivo command frame over RFCOMM.
func (c *Client) SendCmd(ver byte, vendor, cmd uint16, payload []byte) error {
	frame := BuildFrame(ver, vendor, cmd, payload)
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.mu.Lock()
	sock := c.sock
	c.mu.Unlock()
	if sock == invalidSocket {
		return errors.New("尚未连接耳机")
	}

	sent, _, lastErr := procSend.Call(sock, uintptr(unsafe.Pointer(&frame[0])), uintptr(len(frame)), 0)
	if int32(sent) < 0 {
		return fmt.Errorf("发送指令失败 (WSA %d)", wsaErrCode(lastErr))
	}
	return nil
}

func (c *Client) readerLoop(sock uintptr, stopCh <-chan struct{}, doneCh chan<- struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(doneCh)
	buf := make([]byte, 4096)
	var pending []byte

	for {
		select {
		case <-stopCh:
			return
		default:
		}

		nRet, _, lastErr := procRecv.Call(sock, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
		n := int32(nRet)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			pending = c.consumeBuffer(pending)
		} else if n == 0 {
			break
		} else {
			if errno, ok := lastErr.(syscall.Errno); ok && errno == wsaETimedOut {
				continue
			}
			errCode, _, _ := procWSAGetErr.Call()
			if errCode == wsaETimedOut {
				continue
			}
			break
		}
	}

	shouldClose := false
	c.mu.Lock()
	if c.sock == sock {
		c.sock = invalidSocket
		c.state.Connected = false
		shouldClose = true
	}
	c.mu.Unlock()
	if shouldClose {
		c.sendMu.Lock()
		procCloseSocket.Call(sock)
		c.sendMu.Unlock()
	}
	c.emit()
}
