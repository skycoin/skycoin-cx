package terminal

import (
	"bytes"
	"testing"
)

// screenFake is a terminal of a given size that records what is written and
// hands out the input bytes in the chunks given.
type screenFake struct {
	screenFakeWritten bytes.Buffer
	screenFakeRaw     bool
	screenFakeInput   [][]byte
}

func (fake *screenFake) ScreenSizeGet() (int32, int32) { return 80, 24 }
func (fake *screenFake) ScreenWrite(sequence []byte)   { fake.screenFakeWritten.Write(sequence) }
func (fake *screenFake) ScreenRawSet(raw bool) bool {
	fake.screenFakeRaw = raw
	return true
}
func (fake *screenFake) ScreenInputRead(buffer []byte) int {
	if len(fake.screenFakeInput) == 0 {
		return 0
	}
	count := copy(buffer, fake.screenFakeInput[0])
	fake.screenFakeInput = fake.screenFakeInput[1:]
	return count
}

func TestScreenSequences(t *testing.T) {
	fake := &screenFake{}
	ScreenSet(fake)
	defer ScreenSet(ScreenStdout{})
	if columns, rows := ScreenSizeGet(); columns != 80 || rows != 24 {
		t.Fatalf("size %d %d", columns, rows)
	}
	ScreenClear()
	ScreenCursorMove(0, 0)
	ScreenCursorMove(79, 23)
	ScreenCursorMove(-3, -1)
	ScreenCursorVisibleSet(false)
	ScreenCursorVisibleSet(true)
	ScreenStyleSet(-1, -1, 0)
	ScreenStyleSet(196, 21, StyleBold|StyleUnderline|StyleReverse)
	ScreenStyleSet(256, 7, StyleDim|StyleItalic|StyleBlink)
	want := "\x1b[2J\x1b[H\x1b[1;1H\x1b[24;80H\x1b[1;1H\x1b[?25l\x1b[?25h\x1b[0m\x1b[0;1;4;7;38;5;196;48;5;21m\x1b[0;2;3;5;48;5;7m"
	if got := fake.screenFakeWritten.String(); got != want {
		t.Fatalf("written %q, want %q", got, want)
	}
	if !ScreenRawSet(true) || !fake.screenFakeRaw || !ScreenRawSet(false) || fake.screenFakeRaw {
		t.Fatal("raw mode is not passed to the backing")
	}
}

func TestScreenKeyRead(t *testing.T) {
	fake := &screenFake{screenFakeInput: [][]byte{
		[]byte("a\x1b[A\x1b[B\x1bOC\x1b[D"),
		[]byte("\x1b[3~\x1b[5~\x1b[6~\x1b[H\x1b[4~\x1bOP\x1b[15~\x1b[24~\x1b[1;5A"),
		[]byte("\x1b"),
		[]byte("\x1b[9z\r\x7f"),
	}}
	ScreenSet(fake)
	defer ScreenSet(ScreenStdout{})
	want := []int32{'a', KeyUp, KeyDown, KeyRight, KeyLeft, KeyDelete, KeyPageUp, KeyPageDown, KeyHome, KeyEnd, KeyFunction1, KeyFunction1 + 4, KeyFunction1 + 11, KeyUp, 0x1b, 0x1b, '[', '9', 'z', '\r', 0x7f, KeyNone, KeyNone}
	for index, key := range want {
		if got := ScreenKeyRead(); got != key {
			t.Fatalf("key %d is %d, want %d", index, got, key)
		}
	}
}

func TestScreenStdout(t *testing.T) {
	ScreenSet(ScreenStdout{})
	if columns, rows := ScreenSizeGet(); columns != 0 || rows != 0 || ScreenRawSet(true) || ScreenKeyRead() != KeyNone {
		t.Fatal("standard output has a size, raw mode or keys")
	}
}
