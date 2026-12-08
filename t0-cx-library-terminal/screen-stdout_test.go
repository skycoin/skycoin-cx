package terminal

import "testing"

// The cores keep ScreenStdout, which has no size, raw mode or keys.
func TestScreenStdout(t *testing.T) {
	ScreenSet(ScreenStdout{})
	if columns, rows := ScreenSizeGet(); columns != 0 || rows != 0 || ScreenRawSet(true) || ScreenKeyRead() != KeyNone {
		t.Fatal("standard output has a size, raw mode or keys")
	}
}
