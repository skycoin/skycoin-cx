//go:build !nocxos

package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// reflectHeapSource reads and writes fields through the type table while the
// heap grows and collects.
const reflectHeapSource = `package main

import "sys/reflect"
import "sys/serialize"
import "sys/string"

type Record struct {
	count  i32
	label  str
	points [3]f32
	pairs  []i32
}

func main() {
	var record Record
	var kept []str
	var buffer [128]ui8
	var field [16]ui8
	var total i32
	for i := 0; i < 400; i++ {
		record.count = i
		record.label = sprintf("label %d", i)
		record.points[1] = i32.f32(i)
		record.pairs = append(record.pairs, i)
		if i % 16 == 0 {
			var none []i32
			record.pairs = none
			kept = append(kept, record.label)
		}
		var t i64 = reflect.CxTypeOfValueGet(record)
		total = total + reflect.CxStructFieldCountGet(t) + reflect.CxStructFieldValueRead(record, t, 0, field)
		field[1] = 0UB
		total = total + reflect.CxStructFieldValueWrite(record, t, 0, field) + record.count
		total = total + serialize.CxSerializeValueEncode(record, t, buffer)
		record.count = 0
		record.label = ""
		total = total + serialize.CxSerializeValueDecode(buffer, record, t) + record.count
		var last i32 = len(kept) - 1
		kept[last] = string.Concatenation(record.label, "!")
	}
	var name [16]ui8
	var length i32 = reflect.CxStringPoolTextRead(reflect.CxTypeNameGet(reflect.CxTypeOfValueGet(record)), name)
	printf("%d %d %s %s %d %d %v\n", total, len(kept), kept[0], kept[24], length, name[0], record.pairs)
}
`

// reflectHeapMetaSource adds types to the table, which lies after the heap,
// between allocations.
const reflectHeapMetaSource = `package main

import "sys/meta"
import "sys/reflect"

type Seed struct {
	left  i32
	right i64
}

func main() {
	var seed Seed
	var types []i64
	var words []str
	var element i64 = reflect.CxStructFieldTypeGet(reflect.CxTypeOfValueGet(seed), 1)
	for i := 1; i < 20; i++ {
		types = append(types, meta.CxArrayTypeCreate(element, i))
		types = append(types, meta.CxSliceTypeCreate(element))
		words = append(words, sprintf("%d:%d", i, reflect.CxTypeSizeInBytesGet(types[len(types) - 2])))
	}
	for i := 0; i < len(words); i++ {
		printf("%s %d\n", words[i], reflect.CxTypeKindGet(types[2 * i + 1]))
	}
}
`

// reflectHeapSaveSource saves and loads as a game does: a struct of arrays of
// structs goes through a byte array and a slice to a file and back.
const reflectHeapSaveSource = `package main

import "sys/os"
import "sys/reflect"
import "sys/serialize"

type Walker struct {
	x      f32
	z      f32
	health i32
	alive  bool
}

type Area struct {
	walkers [64]Walker
	seed    ui64
}

type Save struct {
	area      Area
	inventory [15]i32
	choice    i32
}

type State struct {
	area      Area
	save      Save
	saveBytes [2048]ui8
	loaded    bool
	frames    []i32
}

var state State

func StateSave() {
	global state
	state.save.area = state.area
	var count i32 = serialize.CxSerializeValueEncode(state.save, reflect.CxTypeOfValueGet(state.save), state.saveBytes)
	var bytes []ui8
	for k := 0; k < count; k++ {
		bytes = append(bytes, state.saveBytes[k])
	}
	var file i32 = os.Create("save.bin")
	var written bool = os.WriteUI8Slice(file, bytes)
	var closed bool = os.Close(file)
	printf("saved %d %v\n", count, written && closed)
}

func StateLoad() {
	global state
	state.loaded = false
	var file i32 = os.Open("save.bin")
	if file < 0 {
		printf("no save\n")
		return
	}
	var t i64 = reflect.CxTypeOfValueGet(state.save)
	var size i32 = serialize.CxSerializeEncodedSizeInBytesGet(t)
	var bytes []ui8
	var read bool
	bytes, read = os.ReadUI8Slice(file, bytes, i32.ui64(size))
	var closed bool = os.Close(file)
	if !read || !closed || len(bytes) != size {
		return
	}
	for k := 0; k < size; k++ {
		state.saveBytes[k] = bytes[k]
	}
	state.loaded = serialize.CxSerializeValueDecode(state.saveBytes, state.save, t) == size
	state.area = state.save.area
}

func main() {
	global state
	StateLoad()
	for round := 0; round < 3; round++ {
		for i := 0; i < 64; i++ {
			state.area.walkers[i].x = i32.f32(i * round) * 0.25
			state.area.walkers[i].z = 0.0 - i32.f32(i)
			state.area.walkers[i].health = 100 - i
			state.area.walkers[i].alive = i % 3 == round
			state.frames = append(state.frames, i)
		}
		state.area.seed = 99UL
		state.save.inventory[3] = round
		StateSave()
		var empty Area
		var blank Save
		state.area = empty
		state.save = blank
		StateLoad()
		printf("%v %v %v %v %d %d\n", state.loaded, state.area.walkers[63], state.area.walkers[2], state.area.seed, state.save.inventory[3], len(state.frames))
	}
	printf("%v\n", os.Remove("save.bin"))
}
`

// reflectHeapFilesSource calls the file operators that have no vm form.
const reflectHeapFilesSource = `package main

import "sys/os"
import "sys/string"

func main() {
	printf("%v %v\n", os.DirectoryCreate("made/deep"), string.ByteLength(os.GetWorkingDirectory()) > 0)
	var file i32 = os.OpenReadWrite("made/data")
	var floats []f32
	for i := 0; i < 5; i++ {
		floats = append(floats, i32.f32(i) * 1.5)
	}
	printf("%v %v %v %v\n", os.WriteI32(file, -7), os.WriteStr(file, "held"), os.WriteBOOL(file, true), os.WriteF32Slice(file, floats))
	printf("%d\n", os.Seek(file, 0L, 0))
	var number i32
	var word str
	var flag bool
	var back []f32
	var ok bool
	number, ok = os.ReadI32(file)
	printf("%d %v\n", number, ok)
	word, ok = os.ReadStr(file)
	printf("%s %v\n", word, ok)
	flag, ok = os.ReadBOOL(file)
	printf("%v %v\n", flag, ok)
	back, ok = os.ReadF32Slice(file, back, 5UL)
	printf("%v %v\n", back, ok)
	number, ok = os.ReadI32(file)
	printf("%d %v %v\n", number, ok, os.Close(file))
	var names str
	names, ok = os.DirectoryList("made")
	printf("%s%v\n", names, ok)
	printf("%d %d\n", os.Open("made/none"), os.Open("../outside"))
	printf("%v\n", os.DirectoryRemove("made"))
}
`

// reflectHeapFileLogSource prints between file operations that write the file
// log, which must stay in the order of the program.
const reflectHeapFileLogSource = `package main

import "sys/os"

func main() {
	os.LogFile(true)
	printf("create %d\n", os.Create("none/file"))
	var text str
	var ok bool
	text, ok = os.ReadAllText("none")
	printf("read %v %v\n", text, ok)
	printf("remove %v\n", os.Remove("none"))
	printf("open %d\n", os.Open("none"))
	os.LogFile(false)
	printf("remove %v\n", os.Remove("none"))
}
`

// reflectHeapStrDecodeSource decodes a str at every third address past the
// stack and counts those that name an object, which must be the ones of the
// data segment and the heap, not the type table or the scratch.
const reflectHeapStrDecodeSource = `package main

import "sys/reflect"
import "sys/serialize"

type Named struct {
	label str
}

func main() {
	var named Named
	var words []str
	for i := 0; i < 50; i++ {
		words = append(words, i32.str(i))
	}
	var t i64 = reflect.CxTypeOfValueGet(named)
	var buffer [8]ui8
	var found i32
	var sum i32
	for address := 65536; address < 200000; address = address + 1 {
		buffer[0] = i32.ui8(address % 256)
		buffer[1] = i32.ui8((address / 256) % 256)
		buffer[2] = i32.ui8(address / 65536)
		if serialize.CxSerializeValueDecode(buffer, named, t) == 8 {
			found++
			sum = (sum * 31 + address) % 1000003
		}
	}
	printf("%d %d %d\n", found, sum, len(words))
}
`

// reflectHeapCompilerSource compiles a program and reads a struct of it, whose
// types the library adds to the table after the heap.
const reflectHeapCompilerSource = `package main

import "sys/compiler"
import "sys/cxir"
import "sys/reflect"
import "sys/string"

type Own struct {
	left i32
	next *Own
}

func main() {
	var own Own
	var text []ui8 = string.BytesOfString("package main\ntype P struct {\n\tnext *P\n\tcount i32\n}\nfunc main() {\n}\n")
	var source [256]ui8
	for i := 0; i < len(text); i++ {
		source[i] = text[i]
	}
	var file i32 = compiler.CxCompilerSourceFileAppend(cxir.CxStringPoolTextAppend([4]ui8{97UB, 46UB, 99UB, 120UB}, 4), source, len(text))
	var parsed i64 = compiler.CxCompilerSourceParse()
	var first i64 = compiler.CxAstPackageStructGet(parsed, 0, 0)
	printf("%d %d %d %v\n", file, compiler.CxCompilerProgramTypeCheck(parsed), reflect.CxStructFieldCountGet(first), reflect.CxPointerElementTypeGet(reflect.CxStructFieldTypeGet(first, 0)) == first)
	printf("%d\n", reflect.CxStructFieldCountGet(reflect.CxTypeOfValueGet(own)))
}
`

// reflectHeapCallbackSource reads and extends the type table in a callback the
// old loop runs, and reads the added type on vm after it.
const reflectHeapCallbackSource = `package main

import "sys/gostrings"
import "sys/meta"
import "sys/reflect"

type Seed struct {
	left  i32
	right i64
}

var made []i64

func onRune(letter i32) (mapped i32) {
	global made
	var seed Seed
	var t i64 = reflect.CxTypeOfValueGet(seed)
	made = append(made, meta.CxArrayTypeCreate(reflect.CxStructFieldTypeGet(t, 1), len(made) + 2))
	mapped = letter + reflect.CxStructFieldCountGet(t)
}

func main() {
	global made
	var words []str
	for i := 0; i < 3; i++ {
		words = append(words, gostrings.Map(onRune, "abc"))
	}
	for i := 0; i < len(made); i++ {
		printf("%d ", reflect.CxTypeSizeInBytesGet(made[i]))
	}
	printf("%v\n", words)
}
`

// A program that uses the type table and the heap, or a file operator without
// a vm form, runs on vm and gives the output and exit code of the old loop.
func TestFunctionalReflectHeapVmMatchesOldLoop(t *testing.T) {
	for _, program := range []struct {
		name   string
		source string
		args   []string
	}{
		{"heap", reflectHeapSource, []string{"--enable=reflect,serialize"}},
		{"heap collected at every allocation", reflectHeapSource, []string{"--enable=reflect,serialize", "--heap-initial=0"}},
		{"meta", reflectHeapMetaSource, []string{"--enable=reflect,meta", "--heap-initial=0"}},
		{"save", reflectHeapSaveSource, []string{"--enable=reflect,serialize,file"}},
		{"save collected at every allocation", reflectHeapSaveSource, []string{"--enable=reflect,serialize,file", "--heap-initial=0"}},
		{"files", reflectHeapFilesSource, []string{"--enable=file", "--heap-initial=0"}},
		{"file log", reflectHeapFileLogSource, []string{"--enable=file"}},
		{"str decode", reflectHeapStrDecodeSource, []string{"--enable=reflect,serialize", "--stack-size=65536", "--heap-initial=4096", "--heap-max=65536"}},
		{"compiler", reflectHeapCompilerSource, []string{"--enable=reflect,compiler,cxir"}},
		{"callback", reflectHeapCallbackSource, []string{"--enable=reflect,meta"}},
	} {
		oldCode, oldOutput, vmCode, vmOutput := oldLoopOperatorTestRun(t, program.source, program.args)
		if oldCode != int(valuetypes.CXSuccess) {
			t.Errorf("%s: the old loop exits %d, output %q", program.name, oldCode, oldOutput)
		}
		if strings.Contains(vmOutput, "cannot run on vm") || vmCode != oldCode || vmOutput != oldOutput {
			t.Errorf("%s: vm exit %d, output %q, old loop exit %d, output %q", program.name, vmCode, vmOutput, oldCode, oldOutput)
		}
	}
}

// The stack, the data segment and the heap hold the same bytes after vm and
// after the old loop, so the type table takes no address the old loop uses.
func TestFunctionalReflectHeapVmMemoryMatchesOldLoop(t *testing.T) {
	heapSizeInit := opcodetable.HeapSizeInit
	defer func() { opcodetable.HeapSizeInit = heapSizeInit }()
	for _, initial := range []valuetypes.Pointer{heapSizeInit, 0} {
		for name, source := range map[string]string{"heap": reflectHeapSource, "meta": reflectHeapMetaSource} {
			opcodetable.HeapSizeInit = initial
			initProgram()
			compileRunProgram(t, runBenchProgram{name: name, source: source})
			prgrm := astbuild.AST
			for _, library := range []int{opcodetable.LibraryCodeReflect, opcodetable.LibraryCodeSerialize, opcodetable.LibraryCodeMeta} {
				prgrm.ProgramLibrariesEnabled[library] = true
			}
			core.LibrariesEnabledResolve(prgrm)
			image, _, outside := programrun.ExecutorLower(prgrm)
			if outside != "" {
				t.Fatalf("%s does not lower: %s", name, outside)
			}
			if len(image.ImageTypeTable) == 0 {
				t.Fatalf("%s has no type table after its heap", name)
			}
			machine := vm.MachineNew(&image, programrun.ExecutorOutputSizeBytes)
			vmOutput := lowerCompareCaptureStdout(t, func() {
				if code := programrun.ExecutorVmRunMachine(prgrm, machine); code != valuetypes.CXSuccess {
					t.Errorf("%s: vm exits %d", name, code)
				}
			})
			oldOutput := lowerCompareCaptureStdout(t, func() {
				programrun.LibrariesPrepare(prgrm)
				if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
					t.Error(err)
				}
			})
			if string(vmOutput) != string(oldOutput) {
				t.Errorf("%s, initial heap %d: vm printed %q, the old loop %q", name, initial, vmOutput, oldOutput)
			}
			// vm runs a library operator on a block above the frame of main.
			clear(machine.MachineMemory[machine.MachineStackPointer:image.ImageStackSizeBytes])
			clear(prgrm.Memory[machine.MachineStackPointer:image.ImageStackSizeBytes])
			if difference := lowerCompareDiff(prgrm, machine); difference != "" {
				t.Errorf("%s, initial heap %d: %s", name, initial, difference)
			}
		}
	}
}
