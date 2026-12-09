package ir

import "testing"

// Both callers check ImageCheckLabelWords before ImageCheck, so no image
// reaches it with a function longer than the labels.
func TestUnreachableAssertImageCheckLabelsShort(t *testing.T) {
	image := Image{
		ImageFuncs:          []Func{{FuncCode: append(make([]Instr, 64), Instr{InstrOpcode: OpcodeReturn}), FuncFrameSizeBytes: 8}},
		ImageStackSizeBytes: 64, ImageDataStart: 64, ImageData: make([]byte, 16),
		ImageEntryMain: 0, ImageEntryInit: ImageFuncNone,
	}
	if problem := ImageCheck(&image, make([]uint64, 1)); problem != ImageCheckProblemSize {
		t.Errorf("a function longer than the labels: problem %d", problem)
	}
}
