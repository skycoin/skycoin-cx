package ir

import (
	"testing"
	"unsafe"
)

func TestFunctionalInstrSize(t *testing.T) {
	if size := unsafe.Sizeof(Instr{}); size != InstrSizeBytes {
		t.Fatalf("Instr is %d bytes, want %d", size, InstrSizeBytes)
	}
}
