package valuetypes

import (
	"bytes"
	"math"
	"testing"
)

// TestLiteralBytes checks the bytes the encoder of skycoin wrote for each
// literal type.
func TestLiteralBytes(t *testing.T) {
	cases := []struct {
		got  []byte
		want []byte
	}{
		{LiteralBytes(true), []byte{1}},
		{LiteralBytes(false), []byte{0}},
		{LiteralBytes(int8(-2)), []byte{0xfe}},
		{LiteralBytes(uint8(200)), []byte{200}},
		{LiteralBytes(int16(-2)), []byte{0xfe, 0xff}},
		{LiteralBytes(uint16(0x1234)), []byte{0x34, 0x12}},
		{LiteralBytes(int32(-2)), []byte{0xfe, 0xff, 0xff, 0xff}},
		{LiteralBytes(uint32(0x12345678)), []byte{0x78, 0x56, 0x34, 0x12}},
		{LiteralBytes(int64(-2)), []byte{0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
		{LiteralBytes(uint64(math.MaxUint64)), []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
		{LiteralBytes(float32(1.5)), []byte{0, 0, 0xc0, 0x3f}},
		{LiteralBytes(-0.5), []byte{0, 0, 0, 0, 0, 0, 0xe0, 0xbf}},
	}
	for index, c := range cases {
		if !bytes.Equal(c.got, c.want) {
			t.Errorf("case %d: %x, want %x", index, c.got, c.want)
		}
	}
}
