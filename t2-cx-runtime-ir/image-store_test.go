package ir

import (
	"testing"
)

// TestImageCheckLabelScratch checks that ImageCheck works in the label scratch
// it is given: it allocates nothing and refuses a function longer than it.
func TestImageCheckLabelScratch(t *testing.T) {
	valid := func() Image {
		return Image{
			ImageFuncs: []Func{
				{FuncCode: []Instr{
					{InstrOpcode: OpcodeCallFrame, InstrN: 8},
					{InstrOpcode: OpcodeCallArg, InstrA: 0, InstrC: 0, InstrN: 4, InstrMode: InstrModeFrameA},
					{InstrOpcode: OpcodeCall, InstrM: 1},
					{InstrOpcode: OpcodeCallResult, InstrA: 4, InstrC: 4, InstrN: 4, InstrMode: InstrModeFrameC},
					{InstrOpcode: OpcodeJumpIf, InstrA: 0, InstrM: 5, InstrN: 5, InstrMode: InstrModeFrameA},
					{InstrOpcode: OpcodeReturn},
				}, FuncFrameSizeBytes: 8},
				{FuncCode: []Instr{{InstrOpcode: OpcodeReturn}}, FuncFrameSizeBytes: 8},
			},
			ImageStackSizeBytes: 64, ImageDataStart: 64, ImageData: make([]byte, 16),
			ImageEntryMain: 0, ImageEntryInit: ImageFuncNone,
		}
	}
	labels := make([]uint64, 1)
	image := valid()
	if problem := ImageCheck(&image, labels); problem != ImageCheckProblemNone {
		t.Fatalf("the valid image is refused: %s", ImageCheckProblemMessages[problem])
	}
	if allocs := testing.AllocsPerRun(10, func() { ImageCheck(&image, labels) }); allocs != 0 {
		t.Errorf("ImageCheck allocates %.0f times", allocs)
	}
	long := valid()
	long.ImageFuncs[0].FuncCode = append(make([]Instr, 64), long.ImageFuncs[0].FuncCode...)
	if problem := ImageCheck(&long, labels); problem != ImageCheckProblemSize {
		t.Errorf("a function longer than the labels: problem %d", problem)
	}
}
