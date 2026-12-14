package tws

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	VendorGAIA uint16 = 0x000A
	VendorVivo uint16 = 0x001B
)

type Option struct {
	ID   byte
	Name string
}

var AncModes = []Option{
	{0x00, "降噪开启"},
	{0x01, "关闭"},
	{0x02, "通透模式"},
}

var EqModes = []Option{
	{0x00, "标准"},
	{0x01, "清澈人声"},
	{0x02, "超重低音"},
	{0x03, "清亮高音"},
	{0x05, "悠扬听书"},
}

var DoubleTapActions = []Option{
	{0x00, "语音助手"},
	{0x01, "播放 / 暂停"},
	{0x02, "上一首"},
	{0x03, "下一首"},
	{0x05, "翻译"},
	{0x06, "无"},
}

var AncCycleModes = []Option{
	{0x0B, "降噪 + 通透 + 关闭"},
	{0x0A, "降噪 + 通透"},
	{0x08, "降噪 + 关闭"},
	{0x09, "通透 + 关闭"},
	{0xFF, "无"},
}

func lookupName(opts []Option, id int) string {
	for _, m := range opts {
		if int(m.ID) == id {
			return m.Name
		}
	}
	return "--"
}

func AncModeName(id int) string    { return lookupName(AncModes, id) }
func EqModeName(id int) string     { return lookupName(EqModes, id) }
func DoubleTapName(id int) string  { return lookupName(DoubleTapActions, id) }
func AncCycleName(id int) string   { return lookupName(AncCycleModes, id) }

func OptionIDByName(opts []Option, name string, fallback byte) byte {
	for _, m := range opts {
		if m.Name == name {
			return m.ID
		}
	}
	return fallback
}

func OptionNames(opts []Option) []string {
	out := make([]string, len(opts))
	for i, o := range opts {
		out[i] = o.Name
	}
	return out
}

// State holds the latest vivo TWS 3e telemetry and settings.
type State struct {
	Connected         bool
	MAC               string
	Model             string
	Chip              string
	Firmware          string
	Serial            string
	LeftBattery       int // -1 = unknown
	RightBattery      int
	CaseBattery       int
	LeftCharging      bool
	RightCharging     bool
	CaseCharging      bool
	AncMode           int // -1 = unknown
	EqMode            int // -1 = unknown
	WearDetectKnown   bool
	WearDetectEnabled bool
	LeftInCase        bool
	RightInCase       bool
	LeftInEar         bool
	RightInEar        bool
	DoubleTapLeft     int // -1 = unknown
	DoubleTapRight    int
	AncCycleLeft      int // -1 = unknown
	AncCycleRight     int
}

func DefaultState() State {
	return State{
		LeftBattery:    -1,
		RightBattery:   -1,
		CaseBattery:    -1,
		AncMode:        -1,
		EqMode:         -1,
		DoubleTapLeft:  -1,
		DoubleTapRight: -1,
		AncCycleLeft:   -1,
		AncCycleRight:  -1,
	}
}

// BuildFrame builds a GAIA/vivo RFCOMM binary packet.
func BuildFrame(ver byte, vendor, cmd uint16, payload []byte) []byte {
	frame := make([]byte, 8+len(payload))
	frame[0] = 0xFF
	frame[1] = ver
	frame[2] = 0x00
	frame[3] = byte(len(payload))
	binary.BigEndian.PutUint16(frame[4:6], vendor)
	binary.BigEndian.PutUint16(frame[6:8], cmd)
	copy(frame[8:], payload)
	return frame
}

func parseMAC(mac string) (uint64, error) {
	clean := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(mac), ":", ""), "-", "")
	if len(clean) != 12 {
		return 0, fmt.Errorf("无效的蓝牙 MAC 地址: %s", mac)
	}
	return strconv.ParseUint(clean, 16, 64)
}

// Client manages the RFCOMM control channel to vivo TWS 3e earbuds.
type Client struct {
	mu        sync.Mutex
	connectMu sync.Mutex
	sendMu    sync.Mutex
	sock      uintptr
	wsaReady bool
	stopCh   chan struct{}
	doneCh   chan struct{}
	state    State
	onUpdate func(State)
}

// NewClient constructs a TWS client with an optional state-update callback.
func NewClient(onUpdate func(State)) *Client {
	return &Client{
		sock:     invalidSocket,
		state:    DefaultState(),
		onUpdate: onUpdate,
	}
}

// GetState returns a snapshot of the current TWS state.
func (c *Client) GetState() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// RefreshAll queries battery, ANC, EQ, wear detection, gestures, and device info.
func (c *Client) RefreshAll() error {
	cmds := []struct {
		ver     byte
		cmd     uint16
		payload []byte
	}{
		{4, 0x0207, nil},
		{3, 0x0230, nil},
		{3, 0x0218, nil},
		{3, 0x020D, nil},
		{3, 0x0203, nil},
		{3, 0x0202, nil},
		{3, 0x0231, []byte{0x05}},
		{3, 0x021C, nil},
		{3, 0x021B, nil},
		{3, 0x0215, nil},
	}
	for _, item := range cmds {
		if err := c.SendCmd(item.ver, VendorVivo, item.cmd, item.payload); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) SetAncMode(mode byte) error {
	return c.SendCmd(3, VendorVivo, 0x0130, []byte{mode, 0x03})
}

func (c *Client) SetEqMode(eq byte) error {
	return c.SendCmd(3, VendorVivo, 0x0118, []byte{eq})
}

func (c *Client) SetWearDetection(enabled bool) error {
	b := byte(0x00)
	if enabled {
		b = 0x01
	}
	return c.SendCmd(3, VendorVivo, 0x0103, []byte{b})
}

func (c *Client) SetFindRing(ringing bool) error {
	b := byte(0x00)
	if ringing {
		b = 0x01
	}
	return c.SendCmd(3, VendorVivo, 0x0120, []byte{b})
}

func (c *Client) SetDoubleTap(left, right byte) error {
	return c.SendCmd(3, VendorVivo, 0x0102, []byte{left, right + 0x10})
}

func (c *Client) SetAncCycle(left, right byte) error {
	return c.SendCmd(3, VendorVivo, 0x0131, []byte{0x05, left, right})
}

func (c *Client) emit() {
	if c.onUpdate != nil {
		c.onUpdate(c.GetState())
	}
}

func (c *Client) consumeBuffer(pending []byte) []byte {
	cursor := 0
	for len(pending)-cursor >= 8 {
		if pending[cursor] != 0xFF {
			cursor++
			continue
		}
		flags := pending[cursor+2]
		if flags&0x02 != 0 {
			if len(pending)-cursor < 9 {
				break
			}
			extLen := int(binary.BigEndian.Uint16(pending[cursor+3 : cursor+5]))
			total := 9 + extLen
			if flags&0x01 != 0 {
				total++
			}
			if len(pending)-cursor < total {
				break
			}
			cursor += total
			continue
		}
		length := int(pending[cursor+3])
		vendor := binary.BigEndian.Uint16(pending[cursor+4 : cursor+6])
		cmd := binary.BigEndian.Uint16(pending[cursor+6 : cursor+8])
		total := 8 + length
		if flags&0x01 != 0 {
			total++
		}
		if len(pending)-cursor < total {
			break
		}
		payload := pending[cursor+8 : cursor+8+length]
		cursor += total
		if vendor == VendorVivo {
			c.handleVivoFrame(cmd, payload)
		}
	}
	if cursor == 0 {
		return pending
	}
	rem := len(pending) - cursor
	if rem == 0 {
		return pending[:0]
	}
	copy(pending[:rem], pending[cursor:])
	return pending[:rem]
}

func (c *Client) handleVivoFrame(cmd uint16, payload []byte) {
	updated := false
	c.mu.Lock()
	switch cmd {
	case 0x8207:
		if len(payload) >= 5 && payload[0] == 0x00 {
			if payload[1] <= 100 {
				c.state.LeftBattery = int(payload[1])
			} else {
				c.state.LeftBattery = -1
			}
			if payload[2] <= 100 {
				c.state.RightBattery = int(payload[2])
			} else {
				c.state.RightBattery = -1
			}
			if payload[3] <= 100 {
				c.state.CaseBattery = int(payload[3])
			} else {
				c.state.CaseBattery = -1
			}
			chg := payload[4]
			c.state.LeftCharging = chg&0x01 != 0
			c.state.RightCharging = chg&0x02 != 0
			c.state.CaseCharging = chg&0x04 != 0
			updated = true
		}
	case 0x8230, 0x8130:
		if len(payload) >= 2 && payload[0] == 0x00 {
			c.state.AncMode = int(payload[1])
			updated = true
		}
	case 0x8218, 0x8118:
		if len(payload) >= 2 && payload[0] == 0x00 {
			c.state.EqMode = int(payload[1])
			updated = true
		}
	case 0x8203, 0x8103:
		if len(payload) >= 2 && payload[0] == 0x00 {
			c.state.WearDetectKnown = true
			c.state.WearDetectEnabled = payload[1] != 0
			updated = true
		}
	case 0x8202, 0x8102:
		if len(payload) >= 3 && payload[0] == 0x00 {
			c.state.DoubleTapLeft = int(payload[1])
			if payload[2] >= 0x10 {
				c.state.DoubleTapRight = int(payload[2] - 0x10)
			} else {
				c.state.DoubleTapRight = int(payload[2])
			}
			updated = true
		}
	case 0x8231, 0x8131:
		if len(payload) >= 4 && payload[0] == 0x00 && payload[1] == 0x05 {
			c.state.AncCycleLeft = int(payload[2])
			c.state.AncCycleRight = int(payload[3])
			updated = true
		}
	case 0x820D:
		if len(payload) >= 2 && payload[0] == 0x00 {
			f := payload[1]
			c.state.LeftInCase = f&0x01 != 0
			c.state.RightInCase = f&0x02 != 0
			c.state.LeftInEar = f&0x04 != 0
			c.state.RightInEar = f&0x08 != 0
			updated = true
		}
	case 0x821C:
		if len(payload) >= 7 && payload[0] == 0x00 {
			if payload[2] <= 99 && payload[5] <= 99 && payload[6] <= 99 {
				c.state.Firmware = fmt.Sprintf("%d.%d.%d", payload[2], payload[5], payload[6])
				updated = true
			}
		}
	case 0x821B:
		if len(payload) >= 3 && payload[0] == 0x00 {
			mLen := int(payload[1])
			pos := 2 + mLen
			if pos <= len(payload) {
				c.state.Model = string(payload[2:pos])
				if pos < len(payload) {
					cLen := int(payload[pos])
					if pos+1+cLen <= len(payload) {
						c.state.Chip = string(payload[pos+1 : pos+1+cLen])
					}
				}
				updated = true
			}
		}
	case 0x8215:
		if len(payload) >= 2 && payload[0] == 0x00 {
			c.state.Serial = strings.TrimRight(string(payload[1:]), "\x00")
			updated = true
		}
	}
	c.mu.Unlock()

	if updated {
		c.emit()
	}
}
