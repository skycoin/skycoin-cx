package cx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// hostAbiOperandsProgram takes the inputs of commands from array elements, fields
// and pointers and gives the outputs to them. The last commands write an index
// that another output uses, and one variable three times.
const hostAbiOperandsProgram = `package main

import "sys/cx_host_abi"

type Pair struct {
	first i64
	last  i64
}

var globalPair Pair

func main() {
	global globalPair
	var numbers [4]i64
	var pairs [3]Pair
	var pointer *i64
	var sum i64
	var product i64
	var error i64
	var i i64
	var k i32 = 1

	numbers[1] = 5L
	pairs[2].last = 7L
	sum, product, error = cx_host_abi.test_sum_product(numbers[k], pairs[k + 1].last)
	printf("%d %d %d\n", sum, product, error)
	pointer = &numbers[1]
	sum, product, error = cx_host_abi.test_sum_product(*pointer, 11L)
	printf("%d %d %d\n", sum, product, error)
	globalPair.last, numbers[k], error = cx_host_abi.test_sum_product(20L, 2L)
	printf("%d %d %d\n", globalPair.last, numbers[1], error)
	*pointer, pairs[0].first, numbers[2] = cx_host_abi.test_sum_product(numbers[1], numbers[1])
	printf("%d %d %d\n", numbers[1], pairs[0].first, numbers[2])

	i = 2L
	i, numbers[i], error = cx_host_abi.test_sum_product(1L, 6L)
	printf("%d %d %d\n", i, numbers[2], numbers[3])
	i = 3L
	numbers[i], i, error = cx_host_abi.test_sum_product(4L, 5L)
	printf("%d %d %d\n", i, numbers[2], numbers[3])
	numbers[k], numbers[1], sum = cx_host_abi.test_sum_product(4L, 5L)
	printf("%d\n", numbers[1])
	sum, sum, sum = cx_host_abi.test_sum_product(4L, 5L)
	printf("%d\n", sum)
	numbers[k + 9], sum, error = cx_host_abi.test_sum_product(4L, 5L)
}
`

// Both loops read every kind of operand of a command and write its outputs in
// order, each to the address it had before the command.
func TestIntegrationHostAbiOperands(t *testing.T) {
	const want = "12 35 0\n16 55 0\n22 40 0\n80 1600 0\n7 6 0\n20 6 9\n20\n0\n"
	path := filepath.Join(t.TempDir(), "operands.cx")
	if err := os.WriteFile(path, []byte(hostAbiOperandsProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, executor := range []string{"old", "vm"} {
		out, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=cx-host-abi", "--executor="+executor)
		if len(out) < len(want) || out[:len(want)] != want || code != valuetypes.CXRuntimeSliceIndexOutOfRange {
			t.Errorf("%s: exit %d, output %q, want %q and an index out of range", executor, code, out, want)
		}
	}
}

// hostAbiOperandsImage is an image that ImageCheck passes: main runs one
// test_sum-product on its frame.
func hostAbiOperandsImage() ir.Image {
	image := ir.Image{
		ImageFuncs: []ir.Func{{FuncCode: []ir.Instr{
			{InstrOpcode: ir.OpcodeHostAbiTestSumProduct, InstrN: 5},
			{InstrOpcode: ir.OpcodeCallArg, InstrA: 0, InstrC: hostabi.TestSumProductFirstNumberOffset, InstrN: 8, InstrMode: ir.InstrModeFrameA},
			{InstrOpcode: ir.OpcodeCallArg, InstrA: 8, InstrC: hostabi.TestSumProductSecondNumberOffset, InstrN: 8, InstrMode: ir.InstrModeFrameA},
			{InstrOpcode: ir.OpcodeCallResult, InstrA: hostabi.TestSumProductSumOffset, InstrC: 16, InstrN: 8, InstrMode: ir.InstrModeFrameC},
			{InstrOpcode: ir.OpcodeCallResult, InstrA: hostabi.TestSumProductProductOffset, InstrC: 24, InstrN: 8, InstrMode: ir.InstrModeFrameC},
			{InstrOpcode: ir.OpcodeCallResult, InstrA: hostabi.CommandErrorOffset, InstrC: 32, InstrN: 8, InstrMode: ir.InstrModeFrameC},
			{InstrOpcode: ir.OpcodeJump, InstrM: 7},
			{InstrOpcode: ir.OpcodeReturn},
		}, FuncFrameSizeBytes: 40}},
		ImageStackSizeBytes: 64, ImageDataStart: 64, ImageData: make([]byte, 16),
		ImageEntryMain: 0, ImageEntryInit: ir.ImageFuncNone,
	}
	image.ImageOperationsEnabled.OpcodeSetAdd(ir.OpcodeLibraryOperation(ir.OpcodeHostAbiTestSumProduct))
	return image
}

// ImageCheck refuses a command whose operands leave its struct, its function or
// the frame, miss an input, or can be entered by a jump.
func TestFunctionalHostAbiOperandsImageCheck(t *testing.T) {
	for _, broken := range []struct {
		name   string
		mutate func(image *ir.Image, code []ir.Instr)
		want   ir.ImageCheckProblem
	}{
		{"valid", func(*ir.Image, []ir.Instr) {}, ir.ImageCheckProblemNone},
		{"fewer outputs", func(_ *ir.Image, code []ir.Instr) {
			code[0].InstrN, code[4], code[5] = 3, ir.Instr{InstrOpcode: ir.OpcodeReturn}, ir.Instr{InstrOpcode: ir.OpcodeReturn}
		}, ir.ImageCheckProblemNone},
		{"not enabled", func(image *ir.Image, _ []ir.Instr) { image.ImageOperationsEnabled = ir.Image{}.ImageOperationsEnabled }, ir.ImageCheckProblemOperation},
		{"operands past the function", func(_ *ir.Image, code []ir.Instr) { code[0].InstrN = 8 }, ir.ImageCheckProblemCall},
		{"a count that wraps", func(_ *ir.Image, code []ir.Instr) { code[0].InstrN = 1<<32 - 1 }, ir.ImageCheckProblemCall},
		{"no operands", func(_ *ir.Image, code []ir.Instr) { code[0].InstrN = 0 }, ir.ImageCheckProblemCall},
		{"an input missing", func(_ *ir.Image, code []ir.Instr) { code[2] = code[3] }, ir.ImageCheckProblemCall},
		{"an input twice", func(_ *ir.Image, code []ir.Instr) { code[2] = code[1] }, ir.ImageCheckProblemCall},
		{"an input too many", func(_ *ir.Image, code []ir.Instr) { code[3] = code[2] }, ir.ImageCheckProblemCall},
		{"an input of 4 bytes", func(_ *ir.Image, code []ir.Instr) { code[1].InstrN = 4 }, ir.ImageCheckProblemCall},
		{"an output past the struct", func(_ *ir.Image, code []ir.Instr) { code[3].InstrA = 48 }, ir.ImageCheckProblemCall},
		{"an output inside a field", func(_ *ir.Image, code []ir.Instr) { code[3].InstrA = 36 }, ir.ImageCheckProblemCall},
		{"an input as an output", func(_ *ir.Image, code []ir.Instr) { code[3].InstrA = 16 }, ir.ImageCheckProblemCall},
		{"the length as an output", func(_ *ir.Image, code []ir.Instr) { code[3].InstrA = 0 }, ir.ImageCheckProblemCall},
		{"an input outside the frame", func(_ *ir.Image, code []ir.Instr) { code[1].InstrA = 40 }, ir.ImageCheckProblemOperand},
		{"an output outside the frame", func(_ *ir.Image, code []ir.Instr) { code[5].InstrC = 40 }, ir.ImageCheckProblemOperand},
		{"an output outside the memory", func(_ *ir.Image, code []ir.Instr) { code[5].InstrC, code[5].InstrMode = 1<<32-8, 0 }, ir.ImageCheckProblemOperand},
		{"a jump to an operand", func(_ *ir.Image, code []ir.Instr) { code[6].InstrM = 3 }, ir.ImageCheckProblemCall},
		{"an operand without a command", func(_ *ir.Image, code []ir.Instr) { code[0] = ir.Instr{InstrOpcode: ir.OpcodeZero} }, ir.ImageCheckProblemCall},
		{"a rand opcode", func(_ *ir.Image, code []ir.Instr) {
			code[0] = ir.Instr{InstrOpcode: ir.OpcodeHostAbiRandomI64Generate, InstrM: uint32(valuetypes.UI64)}
		}, ir.ImageCheckProblemOperation},
		{"a command with the type of a rand opcode", func(_ *ir.Image, code []ir.Instr) { code[0].InstrM = uint32(valuetypes.UI64) }, ir.ImageCheckProblemCall},
		{"a command with bytes without its block", func(image *ir.Image, code []ir.Instr) {
			code[0].InstrOpcode = ir.OpcodeHostAbiStringCreate
			image.ImageOperationsEnabled.OpcodeSetAdd(ir.OpcodeLibraryOperation(ir.OpcodeHostAbiStringCreate))
		}, ir.ImageCheckProblemCall},
	} {
		image := hostAbiOperandsImage()
		broken.mutate(&image, image.ImageFuncs[0].FuncCode)
		if problem := ir.ImageCheck(&image, make([]uint64, ir.ImageCheckLabelWords(&image))); problem != broken.want {
			t.Errorf("%s: %q, want %q", broken.name, ir.ImageCheckProblemMessages[problem], ir.ImageCheckProblemMessages[broken.want])
		}
	}
}
