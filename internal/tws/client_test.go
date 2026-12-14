package tws

import "testing"

func TestBuildFrame(t *testing.T) {
	got := BuildFrame(3, VendorVivo, 0x0130, []byte{0x02, 0x03})
	want := []byte{0xFF, 0x03, 0x00, 0x02, 0x00, 0x1B, 0x01, 0x30, 0x02, 0x03}
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("byte %d: got 0x%02x, want 0x%02x", i, got[i], want[i])
		}
	}
}

func TestConsumeBufferAndState(t *testing.T) {
	c := NewClient(nil)
	frames := append(
		BuildFrame(4, VendorVivo, 0x8207, []byte{0x00, 21, 20, 0xFF, 0x01}),
		BuildFrame(3, VendorVivo, 0x821C, []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x09, 0x0C})...,
	)
	frames = append(frames, BuildFrame(3, VendorVivo, 0x820D, []byte{0x00, 0x0C})...)
	rem := c.consumeBuffer(frames)
	if len(rem) != 0 {
		t.Fatalf("expected empty remainder, got %d bytes", len(rem))
	}
	s := c.GetState()
	if s.LeftBattery != 21 || s.RightBattery != 20 || s.CaseBattery != -1 || !s.LeftCharging {
		t.Fatalf("unexpected battery state: %+v", s)
	}
	if s.Firmware != "2.5.9" {
		t.Fatalf("unexpected firmware: %q", s.Firmware)
	}
	if !s.LeftInEar || !s.RightInEar {
		t.Fatalf("expected both ears in-ear, got %+v", s)
	}
}
