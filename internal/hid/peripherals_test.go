package hid

import "testing"

func TestAtkDpiCodec(t *testing.T) {
	cases := []struct {
		raw byte
		dpi int
	}{
		{0x09, 400},
		{0x12, 800},
		{0x25, 1600},
		{0x4B, 3200},
	}
	for _, tc := range cases {
		if got := DecodeAtkDpi(tc.raw); got != tc.dpi {
			t.Fatalf("decode(0x%02x) = %d, want %d", tc.raw, got, tc.dpi)
		}
		if got := EncodeAtkDpi(tc.dpi); got != tc.raw {
			t.Fatalf("encode(%d) = 0x%02x, want 0x%02x", tc.dpi, got, tc.raw)
		}
	}
}

func TestMakeAtkReqChecksum(t *testing.T) {
	req := makeAtkReq(0x07, 0x00, 0x00, 0x04, 0x02, []byte{0x01, 0x54})
	var sum byte
	for _, b := range req {
		sum += b
	}
	if sum != 0x55 {
		t.Fatalf("checksum mismatch: got 0x%02x, want 0x55", sum)
	}
}
