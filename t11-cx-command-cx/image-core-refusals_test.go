package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// imageRefusalsValid is an image that ImageCheck passes: main calls a second
// function and jumps to its return.
func imageRefusalsValid() ir.Image {
	return ir.Image{
		ImageFuncs: []ir.Func{
			{FuncCode: []ir.Instr{
				{InstrOpcode: ir.OpcodeCallFrame, InstrN: 8},
				{InstrOpcode: ir.OpcodeCallArg, InstrA: 0, InstrC: 0, InstrN: 4, InstrMode: ir.InstrModeFrameA},
				{InstrOpcode: ir.OpcodeCall, InstrM: 1},
				{InstrOpcode: ir.OpcodeCallResult, InstrA: 4, InstrC: 4, InstrN: 4, InstrMode: ir.InstrModeFrameC},
				{InstrOpcode: ir.OpcodeJumpIf, InstrA: 0, InstrM: 5, InstrN: 5, InstrMode: ir.InstrModeFrameA},
				{InstrOpcode: ir.OpcodeReturn},
			}, FuncFrameSizeBytes: 8},
			{FuncCode: []ir.Instr{{InstrOpcode: ir.OpcodeReturn}}, FuncFrameSizeBytes: 8},
		},
		ImageStackSizeBytes: 64, ImageDataStart: 64, ImageData: make([]byte, 16),
		ImageEntryMain: 0, ImageEntryInit: ir.ImageFuncNone,
	}
}

// cx-core-image refuses a file that is no image, is cut short, has a byte
// past its end or comes from another version, and an image broken in each
// way ImageCheck finds, with the message of the problem.
func TestIntegrationImageCoreRefusals(t *testing.T) {
	dir := t.TempDir()
	runner := executionRecordImageCore(t, dir)
	path := filepath.Join(dir, "broken.cximage")
	run := func(file []byte) string {
		if err := os.WriteFile(path, file, 0o644); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command(runner, path).CombinedOutput()
		var exitError *exec.ExitError
		if err != nil && !errors.As(err, &exitError) {
			t.Fatal(err)
		}
		return string(output)
	}
	valid := imageRefusalsValid()
	file := ir.ImageFileEncode(&valid)
	if output := run(file); strings.Contains(output, "cx-core-image:") {
		t.Fatalf("the valid image is refused: %s", output)
	}
	refused := func(name string, file []byte, message ir.ImageProblemDescriptionText) {
		t.Helper()
		if output := run(file); output != "cx-core-image: "+string(message)+"\n" {
			t.Errorf("%s: %q, want %q", name, output, message)
		}
	}
	refused("other bytes", []byte("not an image"), ir.ImageFileProblemMessages[ir.ImageFileProblemMagic])
	for size := 8; size < len(file); size++ {
		refused("cut short", file[:size], ir.ImageFileProblemMessages[ir.ImageFileProblemTruncated])
	}
	refused("a byte after the end", append(append([]byte{}, file...), 0), ir.ImageFileProblemMessages[ir.ImageFileProblemTruncated])
	other := append([]byte{}, file...)
	other[8+4]++
	refused("another opcode count", other, ir.ImageFileProblemMessages[ir.ImageFileProblemVersion])
	for _, broken := range []struct {
		name   string
		mutate func(image *ir.Image)
		want   ir.ImageCheckProblem
	}{
		{"data inside the stack", func(image *ir.Image) { image.ImageDataStart = 32 }, ir.ImageCheckProblemLayout},
		{"no main", func(image *ir.Image) { image.ImageEntryMain = 7 }, ir.ImageCheckProblemEntry},
		{"main without code", func(image *ir.Image) { image.ImageFuncs[0].FuncCode = nil }, ir.ImageCheckProblemEntry},
		{"lines outside the table", func(image *ir.Image) { image.ImageFuncs[0].FuncLineCount = 1 }, ir.ImageCheckProblemTables},
		{"a frame larger than the stack", func(image *ir.Image) { image.ImageFuncs[0].FuncFrameSizeBytes = 65 }, ir.ImageCheckProblemTables},
		{"a heap opcode without a heap", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[4] = ir.Instr{InstrOpcode: ir.OpcodeHeapFirst} }, ir.ImageCheckProblemOpcode},
		{"opcode 0", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[4].InstrOpcode = ir.OpcodeInvalid }, ir.ImageCheckProblemOpcode},
		{"an opcode past the last", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[4].InstrOpcode = ir.OpcodeCount }, ir.ImageCheckProblemOpcode},
		{"no return at the end", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[5].InstrOpcode = ir.OpcodeZero }, ir.ImageCheckProblemEnd},
		{"a jump past the end", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[4].InstrN = 6 }, ir.ImageCheckProblemJump},
		{"a call without its frame", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[0].InstrOpcode = ir.OpcodeZero }, ir.ImageCheckProblemCall},
		{"a frame smaller than the callee", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[0].InstrN = 4 }, ir.ImageCheckProblemCall},
		{"a jump into the call", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[4].InstrM = 2 }, ir.ImageCheckProblemCall},
		{"a call of a function without code", func(image *ir.Image) { image.ImageFuncs[1].FuncCode = nil }, ir.ImageCheckProblemCall},
		{"an argument outside the frame of the call", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[1].InstrC = 6 }, ir.ImageCheckProblemCall},
		{"a result outside the frame of the call", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[3].InstrA = 8 }, ir.ImageCheckProblemCall},
		{"an operand outside the frame", func(image *ir.Image) { image.ImageFuncs[0].FuncCode[3].InstrC = 6 }, ir.ImageCheckProblemOperand},
		{"an operand outside the memory", func(image *ir.Image) {
			image.ImageFuncs[0].FuncCode[4].InstrMode, image.ImageFuncs[0].FuncCode[4].InstrA = 0, 80
		}, ir.ImageCheckProblemOperand},
		{"text it does not hold", func(image *ir.Image) {
			image.ImageFuncs[0].FuncCode[4] = ir.Instr{InstrOpcode: ir.OpcodePrintText, InstrN: 0, InstrM: 1}
		}, ir.ImageCheckProblemText},
		{"a library opcode it does not enable", func(image *ir.Image) {
			image.ImageFuncs[0].FuncCode[2].InstrOpcode = ir.OpcodeTerminalArgCount
			image.ImageFuncs[0].FuncCode[3].InstrA = 0
		}, ir.ImageCheckProblemOperation},
		{"a line naming no file", func(image *ir.Image) {
			image.ImageFuncs[0].FuncLineCount = 1
			image.ImageLines = []ir.Line{{LinePc: 0, LineFile: 1}}
			image.ImageFileNames = []ir.ImageNameText{"main.cx"}
		}, ir.ImageCheckProblemTables},
	} {
		image := imageRefusalsValid()
		broken.mutate(&image)
		refused(broken.name, ir.ImageFileEncode(&image), ir.ImageCheckProblemMessages[broken.want])
	}
}
