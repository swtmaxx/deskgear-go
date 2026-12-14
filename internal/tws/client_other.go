//go:build !windows

package tws

import "errors"

const invalidSocket = ^uintptr(0)

// FindVivoTWSMAC returns an empty string on non-Windows hosts.
func FindVivoTWSMAC(string) string { return "" }

// Connect is unsupported on non-Windows hosts.
func (c *Client) Connect(string) error {
	return errors.New("vivo TWS RFCOMM 控制仅支持 Windows 系统")
}

// Disconnect resets connection state on non-Windows hosts.
func (c *Client) Disconnect() {
	c.mu.Lock()
	c.state.Connected = false
	c.mu.Unlock()
	c.emit()
}

// SendCmd is unsupported on non-Windows hosts.
func (c *Client) SendCmd(byte, uint16, uint16, []byte) error {
	return errors.New("尚未连接耳机")
}
