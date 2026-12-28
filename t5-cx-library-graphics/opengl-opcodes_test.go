//go:build cxfx

package graphics

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// decodeTestFile writes data to a file in a temporary directory and opens it.
func decodeTestFile(t *testing.T, data []byte) *os.File {
	path := filepath.Join(t.TempDir(), "image")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file
}

func TestDecodeHdr(t *testing.T) {
	header := "#?RADIANCE\n# made by a test\nFORMAT=32-bit_rle_rgbe\n\n-Y 2 +X 3\n"
	pixels := []byte{128, 64, 32, 129, 0, 0, 0, 128, 255, 255, 255, 120, 1, 2, 3, 130, 64, 64, 64, 127, 200, 100, 50, 128}
	data, width, height := decodeHdr(decodeTestFile(t, append([]byte(header), pixels...)))
	if width != 3 || height != 2 || len(data) != 3*2*3*4 {
		t.Fatalf("width %d height %d with %d bytes", width, height, len(data))
	}
	want := []float32{1, 0.5, 0.25, 0, 0, 0}
	for i, value := range want {
		if got := valuetypes.F32Read(data, valuetypes.Pointer(i*4)); got != value {
			t.Errorf("channel %d is %v, want %v", i, got, value)
		}
	}
	if got := valuetypes.F32Read(data, 3*3*4); got != 4.0/256 {
		t.Errorf("the second row starts at %v", got)
	}
	for _, bad := range []string{
		"#?RADIANCE\n\n-Y 2 +X 3\n",
		"#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n+Y 2 +X 3\n",
		"#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n-Y 2 +X\n",
	} {
		if data, _, _ := decodeHdr(decodeTestFile(t, []byte(bad))); data != nil {
			t.Errorf("%q decoded", bad)
		}
	}
}
