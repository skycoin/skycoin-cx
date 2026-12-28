package cx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
	llvm "github.com/skycoin/skycoin-cx/t3-cx-compiler-llvm"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	lower "github.com/skycoin/skycoin-cx/t4-cx-compiler-lower"
)

// TestFunctionalLlvmOpcodeFacts checks that the generated table of the LLVM target
// describes every scalar image opcode.
func TestFunctionalLlvmOpcodeFacts(t *testing.T) {
	inline, fallback := 0, 0
	for op := ir.OpcodeBoolNot; op < ir.OpcodeCount; op++ {
		fact := llvm.OpcodeFactOf(op)
		if fact.OpcodeFactName == "" {
			t.Errorf("image opcode %d has no row in the LLVM opcode table", op)
		}
		if fact.OpcodeFactTemplate != "" {
			inline++
		} else {
			fallback++
		}
	}
	for op := ir.OpcodeInvalid; op < ir.OpcodeBoolNot; op++ {
		if fact := llvm.OpcodeFactOf(op); fact.OpcodeFactName != "" {
			t.Errorf("image opcode %d is not scalar but has the row %q", op, fact.OpcodeFactName)
		}
	}
	t.Logf("scalar opcodes: %d inline by a template, %d call their runtime function", inline, fallback)
}

// llvmTestClang returns the C compiler the native tests use, CC or clang,
// and skips the test without one.
func llvmTestClang(t *testing.T) string {
	cc := os.Getenv("CC")
	if cc == "" {
		cc = "clang"
	}
	path, err := exec.LookPath(cc)
	if err != nil {
		t.Skipf("no %s to compile LLVM IR: %v", cc, err)
	}
	return path
}

// llvmTestValues are the operands each scalar opcode is run on.
func llvmTestValues(code valuetypes.Code) []uint64 {
	bits := uint64(8 * llvmTestSize(code))
	switch code {
	case valuetypes.BOOL:
		return []uint64{0, 1}
	case valuetypes.I8, valuetypes.I16, valuetypes.I32, valuetypes.I64:
		min := uint64(1) << (bits - 1)
		return []uint64{0, 1, ^uint64(0), 7, ^uint64(6), 3, min, min - 1, bits - 1, bits, bits + 1}
	case valuetypes.UI8, valuetypes.UI16, valuetypes.UI32, valuetypes.UI64:
		max := ^uint64(0) >> (64 - bits)
		return []uint64{0, 1, 2, 7, max, max - 1, bits - 1, bits}
	case valuetypes.F32:
		var list []uint64
		for _, v := range []float32{0, float32(math.Copysign(0, -1)), 1.5, -2.25, 3, 100.75, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 1e30, 1e-7} {
			list = append(list, uint64(math.Float32bits(v)))
		}
		return list
	}
	var list []uint64
	for _, v := range []float64{0, math.Copysign(0, -1), 1.5, -2.25, 3, 100.75, math.NaN(), math.Inf(1), math.Inf(-1), 1e300, 1e-300} {
		list = append(list, math.Float64bits(v))
	}
	return list
}

func llvmTestSize(code valuetypes.Code) uint32 {
	switch code {
	case valuetypes.BOOL, valuetypes.I8, valuetypes.UI8:
		return 1
	case valuetypes.I16, valuetypes.UI16:
		return 2
	case valuetypes.I32, valuetypes.UI32, valuetypes.F32:
		return 4
	}
	return 8
}

// llvmTestLibraryMath lists the f64 math the native code takes from the C
// library. Go's math package is not correctly rounded, so the two can
// differ in the last bit of a finite nonzero result (math.Pow(100.75, 1.5)).
var llvmTestLibraryMath = map[llvm.OpcodeOperationName]bool{
	"pow": true, "acos": true, "cos": true, "asin": true, "sin": true, "log": true, "log2": true, "log10": true,
	"exp": true, "tan": true, "atan": true, "atan2": true, "tanh": true,
}

// llvmTestFiniteNonzero reports whether the f64 bits are finite and not zero.
func llvmTestFiniteNonzero(bits uint64) bool {
	v := math.Float64frombits(bits)
	return v != 0 && !math.IsInf(v, 0) && !math.IsNaN(v)
}

// llvmTestSkip reports operands whose result Go leaves to the platform or
// that stop the run: a division by zero and a float out of the range of the
// integer it converts to, and a finite operand of the f64 math that calls
// the C library.
func llvmTestSkip(fact llvm.OpcodeFact, a, b uint64) bool {
	code := fact.OpcodeFactType
	float := code == valuetypes.F32 || code == valuetypes.F64
	if code == valuetypes.F64 && fact.OpcodeFactTemplate == "" && llvmTestLibraryMath[fact.OpcodeFactOperation] {
		return llvmTestFiniteNonzero(a) && (fact.OpcodeFactInputs == 1 || llvmTestFiniteNonzero(b))
	}
	if !float && code != valuetypes.BOOL && fact.OpcodeFactInputs == 2 && (fact.OpcodeFactOperation == "div" || fact.OpcodeFactOperation == "mod") {
		return b&(^uint64(0)>>(64-8*llvmTestSize(code))) == 0
	}
	result := fact.OpcodeFactResult
	if !float || fact.OpcodeFactOperation != llvm.OpcodeOperationName(result.TypeName()) || result == valuetypes.F32 || result == valuetypes.F64 {
		return false
	}
	v := math.Float64frombits(a)
	if code == valuetypes.F32 {
		v = float64(math.Float32frombits(uint32(a)))
	}
	signed := result == valuetypes.I8 || result == valuetypes.I16 || result == valuetypes.I32 || result == valuetypes.I64
	bits := 8 * llvmTestSize(result)
	low, high := 0.0, math.Ldexp(1, int(bits))
	if signed {
		low, high = -math.Ldexp(1, int(bits)-1), math.Ldexp(1, int(bits)-1)
	}
	return !(v > low-1 && v < high)
}

// llvmTestImage builds an image whose main calls one function per scalar
// opcode. Each runs its opcode on every pair of operands and prints the
// result, or prints the operand for a print opcode. With readOnly set the
// operands are literals of ImageReadOnly, which the target folds.
func llvmTestImage(readOnly bool) *ir.Image {
	const stack = 64
	image := &ir.Image{ImageStackSizeBytes: stack, ImageDataStart: stack, ImageEntryInit: ir.ImageFuncNone}
	data := make([]byte, 16)
	result := uint32(stack)
	offsets := map[valuetypes.Code][]uint32{}
	for code := valuetypes.BOOL; code <= valuetypes.F64; code++ {
		values := llvmTestValues(code)
		for _, v := range values {
			offsets[code] = append(offsets[code], stack+uint32(len(data)))
			data = binary.LittleEndian.AppendUint64(data, v)[:len(data)+int(llvmTestSize(code))]
		}
	}
	image.ImageData = data
	if readOnly {
		image.ImageReadOnly = []ir.Span{{SpanStart: stack + 16, SpanEnd: stack + uint32(len(data))}}
	}
	var text bytes.Buffer
	textOf := func(s string) ir.Instr {
		in := ir.Instr{InstrOpcode: ir.OpcodePrintText, InstrN: uint32(text.Len()), InstrM: uint32(len(s))}
		text.WriteString(s)
		return in
	}
	var mainCode []ir.Instr
	for op := ir.OpcodeBoolNot; op < ir.OpcodeCount; op++ {
		fact := llvm.OpcodeFactOf(op)
		var code []ir.Instr
		as := llvmTestValues(fact.OpcodeFactType)
		bs := []uint64{0}
		if fact.OpcodeFactInputs == 2 {
			bs = as
		}
		for i, a := range as {
			for j, b := range bs {
				if llvmTestSkip(fact, a, b) {
					continue
				}
				code = append(code, textOf(fmt.Sprintf("%s %d %d: ", fact.OpcodeFactName, i, j)))
				in := ir.Instr{InstrOpcode: op, InstrA: offsets[fact.OpcodeFactType][i], InstrB: offsets[fact.OpcodeFactType][j], InstrC: result}
				code = append(code, in)
				if fact.OpcodeFactResult != valuetypes.UNDEFINED {
					code = append(code, ir.Instr{InstrOpcode: ir.OpcodePrintValue, InstrA: result, InstrM: uint32(fact.OpcodeFactResult), InstrN: 'v'})
					code = append(code, textOf("\n"))
				}
			}
		}
		code = append(code, ir.Instr{InstrOpcode: ir.OpcodeReturn})
		id := uint32(len(image.ImageFuncs))
		image.ImageFuncs = append(image.ImageFuncs, ir.Func{FuncCode: code})
		image.ImageFuncNames = append(image.ImageFuncNames, ir.ImageNameText(strings.ReplaceAll(string(fact.OpcodeFactName), ".", "_")))
		mainCode = append(mainCode, ir.Instr{InstrOpcode: ir.OpcodeCallFrame}, ir.Instr{InstrOpcode: ir.OpcodeCall, InstrM: id})
	}
	mainCode = append(mainCode, ir.Instr{InstrOpcode: ir.OpcodeReturn})
	image.ImageEntryMain = uint32(len(image.ImageFuncs))
	image.ImageFuncs = append(image.ImageFuncs, ir.Func{FuncCode: mainCode})
	image.ImageFuncNames = append(image.ImageFuncNames, "main")
	image.ImageText = text.Bytes()
	return image
}

// llvmTestVm runs image on vm and returns its output.
func llvmTestVm(t *testing.T, image *ir.Image) []byte {
	machine := vm.MachineNew(image, 1<<20)
	stop := machine.Run(image.ImageEntryMain, 0)
	if stop != vm.StopReturn {
		t.Fatalf("vm stopped with %d", stop)
	}
	return machine.MachineOutput
}

// llvmTestNative compiles image with clang and returns what it prints.
func llvmTestNative(t *testing.T, cc string, image *ir.Image, options llvm.Options) []byte {
	module, _, err := llvm.Emit(image, options)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ll, runtime, exe := filepath.Join(dir, "test.ll"), filepath.Join(dir, llvm.RuntimeFileName), filepath.Join(dir, "test.exe")
	if err := os.WriteFile(ll, module, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runtime, llvm.RuntimeC, 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-O2", "-w", "-o", exe, ll, runtime}
	if goruntime.GOOS != "windows" {
		args = append(args, "-lm")
	}
	if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", cc, err, out)
	}
	out, err := exec.Command(exe).Output()
	if err != nil {
		t.Fatalf("native run: %v", err)
	}
	return out
}

// TestIntegrationLlvmScalarOpcodes runs every scalar opcode on edge operands on vm and
// as native code, with the operands in memory and as folded literals, by its
// template and by its runtime function, and checks that all print the same.
// It needs clang.
func TestIntegrationLlvmScalarOpcodes(t *testing.T) {
	cc := llvmTestClang(t)
	for _, variant := range []struct{ readOnly, fallbackOnly bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		t.Run(fmt.Sprintf("readonly=%v,fallback=%v", variant.readOnly, variant.fallbackOnly), func(t *testing.T) {
			t.Parallel()
			image := llvmTestImage(variant.readOnly)
			want := llvmTestVm(t, image)
			options := buildLlvmOptions()
			options.FallbackOnly = variant.fallbackOnly
			got := llvmTestNative(t, cc, image, options)
			if !bytes.Equal(got, want) {
				line, gotLine, wantLine := executionRecordFirstDifference(got, want)
				t.Errorf("native differs from vm at line %d: %q, vm %q", line, gotLine, wantLine)
			}
		})
	}
}

// TestIntegrationLlvmDebug builds a program with debug information and checks that it
// names the variables from ImageLocals and runs as vm does. It needs clang.
func TestIntegrationLlvmDebug(t *testing.T) {
	cc := llvmTestClang(t)
	initProgram()
	compileRunSources(t, []string{"debug.cx"}, []string{`package main

func add(a i32, b i32) (c i32) {
	var twice i32
	twice = a * 2
	c = twice + b
}

func main() {
	var total i32
	var ratio f64
	total = add(20, 2)
	ratio = 1.5D
	i32.print(total)
	f64.print(ratio)
}
`})
	image, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	options := buildLlvmOptions()
	options.Debug = true
	module, _, err := llvm.Emit(&image, options)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`!DILocalVariable(name: "total"`, `!DILocalVariable(name: "ratio"`, `!DISubprogram(name: "add"`, `!DIBasicType(name: "f64", size: 64, encoding: DW_ATE_float)`} {
		if !bytes.Contains(module, []byte(want)) {
			t.Errorf("module has no %s", want)
		}
	}
	if got, want := llvmTestNative(t, cc, &image, options), llvmTestVm(t, &image); !bytes.Equal(got, want) {
		t.Errorf("native prints %q, vm %q", got, want)
	}
}

// TestFunctionalLlvmIndexChecks checks that an index of a power of two array gets the
// mask check and any other the unsigned compare, each with its comment
// (optimizations 0006 and 0007).
func TestFunctionalLlvmIndexChecks(t *testing.T) {
	initProgram()
	compileRunSources(t, []string{"index.cx"}, []string{`package main

func store(i i32) {
	var p [128]i32
	var q [100]i32
	p[i] = 1
	q[i] = 2
	i32.print(p[i] + q[i])
}

func main() {
	store(3)
}
`})
	image, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	module, _, err := llvm.Emit(&image, buildLlvmOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"; index check, fast path: index AND NOT(128 - 1), mask 0xffffff80\n",
		", -128\n",
		"; index check, slow path: unsigned index < length 100\n",
		"icmp uge i32 ",
	} {
		if !bytes.Contains(module, []byte(want)) {
			t.Errorf("module has no %q", want)
		}
	}
}

// TestIntegrationLlvmCompareBenchmarks builds the t0-cx-tools-benchmarks/compare programs with
// cx build --target=llvm and checks that each prints the hash of
// expected.txt and its pass line. It needs clang.
func TestIntegrationLlvmCompareBenchmarks(t *testing.T) {
	llvmTestClang(t)
	if testing.Short() {
		t.Skip("builds the compare benchmarks")
	}
	dir, err := filepath.Abs(filepath.Join("..", "t0-cx-tools-benchmarks", "compare"))
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(filepath.Join(dir, "expected.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(string(expected), "\n") {
		if fields := strings.Fields(line); len(fields) == 3 && fields[1] == "full" {
			want[fields[0]] = fields[2]
		}
	}
	harness := executionRecordHarnessNew(t)
	for _, bench := range []string{"count", "fib", "array", "struct", "memtest", "primes", "ackermann", "digitalroot", "factorialiter", "factorialrec", "structs", "structserialize"} {
		output := filepath.Join(t.TempDir(), bench)
		if goruntime.GOOS == "windows" {
			output += ".exe"
		}
		build := executionRecordProcess(t, harness.executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", buildCommand, "--target="+buildTargetLlvm, filepath.Join("cx", bench+".cx"), "-o", output)
		if build.exitCode != 0 {
			t.Fatalf("%s: cx build exit code %d: %s", bench, build.exitCode, build.stderr)
		}
		run := executionRecordProcess(t, output, nil, dir, "")
		lines := strings.Split(string(run.stdout), "\n")
		if run.exitCode != 0 || len(lines) < 2 || lines[0] != want[bench] || lines[1] != bench+" pass" {
			t.Errorf("%s: exit code %d, output %q, want hash %s and a pass line", bench, run.exitCode, run.stdout, want[bench])
		}
	}
}

// TestIntegrationLlvmFramePointer checks that a function with one result returns the
// value and one with two a struct, and that only a function whose frame
// stays in cx_mem takes fp, unless the stack is too small for the deepest
// call chain (optimizations 0002 and 0003).
func TestIntegrationLlvmFramePointer(t *testing.T) {
	initProgram()
	compileRunSources(t, []string{"framepointer.cx"}, []string{`package main

func fib(n i32) (out i32) {
	if n < 2 {
		out = n
	} else {
		out = fib(n-1) + fib(n-2)
	}
}

func pair(n i32) (a i32, b i64) {
	a = n
	b = i32.i64(n) * 2L
}

func addressed(n i32) (out i32) {
	var x i32
	x = n
	var p *i32
	p = &x
	out = *p + 1
}

func main() {
	var a i32
	var b i64
	a, b = pair(fib(10))
	i32.print(a)
	i64.print(b)
	i32.print(addressed(4))
}
`})
	image, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	small := image
	small.ImageStackSizeBytes = 64
	for _, c := range []struct {
		image *ir.Image
		want  []string
	}{
		{&image, []string{
			`define internal i32 @"cx\.\d+\.[^"]*fib"\(i32 %in0\)`,
			`define internal \{ i32, i64 \} @"cx\.\d+\.[^"]*pair"\(i32 %in0\)`,
			`define internal i32 @"cx\.\d+\.[^"]*addressed"\(i32 %fp, i32 %in0\)`,
		}},
		{&small, []string{
			`define internal i32 @"cx\.\d+\.[^"]*fib"\(i32 %fp, i32 %in0\)`,
			`icmp ugt i64 %t\d+, 64`,
		}},
	} {
		module, _, err := llvm.Emit(c.image, buildLlvmOptions())
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range c.want {
			if !regexp.MustCompile(want).Match(module) {
				t.Errorf("stack %d: module has no %s", c.image.ImageStackSizeBytes, want)
			}
		}
	}
	cc := llvmTestClang(t)
	if got, want := llvmTestNative(t, cc, &image, buildLlvmOptions()), llvmTestVm(t, &image); !bytes.Equal(got, want) {
		t.Errorf("native prints %q, vm %q", got, want)
	}
}

// TestIntegrationLlvmArraysGlobals checks that an array whose address stays in its
// function is an alloca and a global its own LLVM global, while an array or
// global whose address is taken stays in cx_mem (optimization 0005).
func TestIntegrationLlvmArraysGlobals(t *testing.T) {
	initProgram()
	compileRunSources(t, []string{"arrays.cx"}, []string{`package main

var table [8]i32
var count i32
var pointed [4]i32

func fill(n i32) (sum i32) {
	global table
	var local [16]i32
	var i i32
	for i = 0; i < 16; i++ {
		local[i] = i * n
	}
	for i = 0; i < 8; i++ {
		table[i] = local[i+8]
		sum = sum + table[i]
	}
}

func escape(n i32) (out i32) {
	global pointed
	var kept [4]i32
	var p *i32
	p = &kept[1]
	*p = n
	p = &pointed[2]
	*p = n + 1
	out = kept[1] + pointed[2]
}

func main() {
	global count
	count = fill(3)
	i32.print(count)
	i32.print(escape(5))
}
`})
	image, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	module, _, err := llvm.Emit(&image, buildLlvmOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`define internal i32 @"cx\.\d+\.[^"]*fill"\(i32 %in0\)`,
		`%"local\.f\d+" = alloca \[64 x i8\]`,
		`@cx_global\.\d+ = internal global \[32 x i8\] zeroinitializer`,
		`define internal i32 @"cx\.\d+\.[^"]*escape"\(i32 %fp, i32 %in0\)`,
	} {
		if !regexp.MustCompile(want).Match(module) {
			t.Errorf("module has no %s", want)
		}
	}
	if regexp.MustCompile(`@cx_global\.\d+ = internal global \[16 x i8\]`).Match(module) {
		t.Errorf("pointed, whose address is taken, is its own global")
	}
	cc := llvmTestClang(t)
	if got, want := llvmTestNative(t, cc, &image, buildLlvmOptions()), llvmTestVm(t, &image); !bytes.Equal(got, want) {
		t.Errorf("native prints %q, vm %q", got, want)
	}
}

// TestIntegrationLlvmStackGuard checks that only a function in a cycle of calls, or one
// that calls into a cycle, checks the native stack pointer, that no function
// takes a call depth, and that a function that cannot return without
// recursing keeps its calls off the tail (decision D143).
func TestIntegrationLlvmStackGuard(t *testing.T) {
	initProgram()
	compileRunSources(t, []string{"stackguard.cx"}, []string{`package main

func twice(n i32) (out i32) {
	out = n * 2
}

func even(n i32) (out bool) {
	if n <= 0 {
		out = true
	} else {
		out = odd(twice(n) / 2 - 1)
	}
}

func odd(n i32) (out bool) {
	if n <= 0 {
		out = false
	} else {
		out = even(n - 1)
	}
}

func parity(n i32) (out bool) {
	out = even(n)
}

func endless(n i32) {
	endless(n + 1)
}

func main() {
	bool.print(parity(7))
	i32.print(twice(4))
	if twice(1) == 3 {
		endless(0)
	}
}
`})
	image, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	plain, _, err := llvm.Emit(&image, buildLlvmOptions())
	if err != nil {
		t.Fatal(err)
	}
	// Without the guard, the default, recursion compiles like C (requirement 14).
	if bytes.Contains(plain, []byte("llvm.stacksave")) || bytes.Contains(plain, []byte("cx_rt_stack")) || bytes.Contains(plain, []byte("notail")) {
		t.Errorf("the default module checks the stack or keeps a call off the tail")
	}
	guardOptions := buildLlvmOptions()
	guardOptions.StackGuard = true
	module, _, err := llvm.Emit(&image, guardOptions)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`define internal i32 @"cx\.\d+\.[^"]*twice"\(i32 %in0\)`,
		`define internal i8 @"cx\.\d+\.[^"]*even"\(i32 %in0\)`,
		`define internal i8 @"cx\.\d+\.[^"]*odd"\(i32 %in0\)`,
		`define internal i8 @"cx\.\d+\.[^"]*parity"\(i32 %in0\)`,
		`notail call void @"cx\.\d+\.[^"]*endless"`,
		`call void @cx_rt_stack_start\(ptr %stack_base, i64 0\)`,
	} {
		if !regexp.MustCompile(want).Match(module) {
			t.Errorf("module has no %s", want)
		}
	}
	// even, odd, parity, endless and main check, twice does not.
	if guards := bytes.Count(module, []byte("%stack_over = icmp")); guards != 5 {
		t.Errorf("%d stack checks, want 5", guards)
	}
	if bytes.Contains(module, []byte("%depth")) || regexp.MustCompile(`notail call i8`).Match(module) {
		t.Errorf("module counts the call depth or keeps a call of even or odd off the tail")
	}
	cc := llvmTestClang(t)
	if got, want := llvmTestNative(t, cc, &image, guardOptions), llvmTestVm(t, &image); !bytes.Equal(got, want) {
		t.Errorf("native prints %q, vm %q", got, want)
	}
}

// llvmTestAckermann is the recursive Ackermann function of the ackermann
// benchmark and the loop with an explicit stack that gives the same value.
const llvmTestAckermann = `package main

func ackermann(m i32, n i32) (out i32) {
	if m == 0 {
		out = n + 1
	} else {
		if n == 0 {
			out = ackermann(m-1, 1)
		} else {
			out = ackermann(m-1, ackermann(m, n-1))
		}
	}
}

func ackermannLoop(m i32, n i32) (out i32) {
	var stack [8192]i32
	var top i32
	stack[0] = m
	top = 1
	for top > 0 {
		top = top - 1
		m = stack[top]
		if m == 0 {
			n = n + 1
		} else {
			if n == 0 {
				stack[top] = m - 1
				top = top + 1
				n = 1
			} else {
				stack[top] = m - 1
				stack[top+1] = m
				top = top + 2
				n = n - 1
			}
		}
	}
	out = n
}
`

// TestIntegrationLlvmStackGuardAckermann checks that the native recursive Ackermann(3,
// 8), whose calls nest about 2047 deep, past the 1000 frames of vm, gives the
// value vm gives with the loop, while vm stops the recursion with a stack
// overflow (decision D143).
func TestIntegrationLlvmStackGuardAckermann(t *testing.T) {
	cc := llvmTestClang(t)
	initProgram()
	compileRunSources(t, []string{"ackermannloop.cx"}, []string{llvmTestAckermann + `
func main() {
	i32.print(ackermannLoop(3, 8))
}
`})
	loop, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	want := llvmTestVm(t, &loop)
	if string(want) != "2045\n" {
		t.Fatalf("vm loop prints %q, want 2045", want)
	}
	initProgram()
	compileRunSources(t, []string{"ackermann.cx"}, []string{llvmTestAckermann + `
func main() {
	i32.print(ackermann(3, 8))
}
`})
	recursive, failures := lower.Program(astbuild.AST)
	if len(failures) > 0 {
		t.Fatalf("does not lower: %+v", failures)
	}
	guardOptions := buildLlvmOptions()
	guardOptions.StackGuard = true
	for _, options := range []llvm.Options{buildLlvmOptions(), guardOptions} {
		if got := llvmTestNative(t, cc, &recursive, options); !bytes.Equal(got, want) {
			t.Errorf("guard %v: native recursion prints %q, the vm loop %q", options.StackGuard, got, want)
		}
	}
	machine := vm.MachineNew(&recursive, 1<<20)
	if stop := machine.Run(recursive.ImageEntryMain, 0); stop != vm.StopStackOverflow {
		t.Errorf("vm recursion stopped with %d, want the stack overflow %d", stop, vm.StopStackOverflow)
	}
}

// TestIntegrationLlvmStackGuardRunaway builds runaway recursion, a call in tail position
// that never returns and a call that is not, and checks that each stops at
// the native stack guard with the stack overflow exit code and the byte limit
// of --llvm-stack-bytes when built with --llvm-stack-guard, instead of a
// crash or an endless loop.
func TestIntegrationLlvmStackGuardRunaway(t *testing.T) {
	llvmTestClang(t)
	dir := t.TempDir()
	sources := map[string]string{
		"tail.cx": `package main

func recur(n i32) {
	recur(n + 1)
}

func main() {
	i32.print(1)
	recur(1)
}
`,
		"nottail.cx": `package main

func down(n i32) (out i32) {
	if n == 0 {
		out = 0
	} else {
		out = down(n+1)*3 + 1
	}
}

func main() {
	i32.print(1)
	i32.print(down(1))
}
`,
	}
	harness := executionRecordHarnessNew(t)
	for name, source := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, stackBytes := range []string{"", "262144"} {
			output := filepath.Join(dir, strings.TrimSuffix(name, ".cx")+stackBytes)
			if goruntime.GOOS == "windows" {
				output += ".exe"
			}
			args := []string{buildCommand, "--target=" + buildTargetLlvm, "--llvm-stack-guard", name, "-o", output}
			if stackBytes != "" {
				args = append(args, "--llvm-stack-bytes="+stackBytes)
			}
			build := executionRecordProcess(t, harness.executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", args...)
			if build.exitCode != 0 {
				t.Fatalf("%s: cx build exit code %d: %s", name, build.exitCode, build.stderr)
			}
			run := executionRecordProcess(t, output, nil, dir, "")
			limit := regexp.MustCompile(`^1\nerror: ` + regexp.QuoteMeta(name) + `:\d+, CX_RUNTIME_STACK_OVERFLOW_ERROR, stack overflow, native stack limit (\d+) bytes\n$`).FindSubmatch(run.stdout)
			if run.timedOut || run.exitCode != valuetypes.CXRuntimeStackOverflowError || limit == nil {
				t.Errorf("%s %s: exit code %d, timed out %v, output %q", name, stackBytes, run.exitCode, run.timedOut, run.stdout)
				continue
			}
			if stackBytes != "" && string(limit[1]) != stackBytes {
				t.Errorf("%s: limit %s bytes, want %s", name, limit[1], stackBytes)
			}
			if goruntime.GOOS == "windows" {
				continue
			}
			// The soft limit of the shell that starts the program changes nothing.
			for _, shellLimit := range []string{"1024", "16384"} {
				limited := executionRecordProcess(t, "/bin/sh", nil, dir, "", "-c", "ulimit -S -s "+shellLimit+"; exec \"$0\"", output)
				if limited.exitCode != run.exitCode || !bytes.Equal(limited.stdout, run.stdout) {
					t.Errorf("%s: exit code %d and %q with a stack of %s KiB, want %d and %q", name, limited.exitCode, limited.stdout, shellLimit, run.exitCode, run.stdout)
				}
			}
		}
	}
}
