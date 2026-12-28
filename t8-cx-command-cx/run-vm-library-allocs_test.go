//go:build !nocxos

package cx

import (
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// runVmLibraryLoopAllocs compiles source with COUNT replaced by count and
// the file and terminal libraries enabled, runs it on vm over a memory file system with
// standard input read from stdinText, and returns the allocations per run.
func runVmLibraryLoopAllocs(t *testing.T, source string, count int, stdinText string) float64 {
	t.Helper()
	compileRunProgram(t, runBenchProgram{name: "loop", source: strings.ReplaceAll(source, "COUNT", strconv.Itoa(count))})
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeTerminal] = true
	core.LibrariesEnabledResolve(astbuild.AST)
	astbuild.AST.ProgramFileSystem = sandbox.FileSystemMemoryMake()
	astbuild.AST.ProgramStdinInit(strings.NewReader(stdinText))
	image, _, outside := programrun.ExecutorLower(astbuild.AST)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.MachineNew(&image, programrun.ExecutorOutputSizeBytes)
	return testing.AllocsPerRun(3, func() {
		if code := programrun.ExecutorVmRunMachine(astbuild.AST, machine); code != valuetypes.CXSuccess {
			t.Fatalf("count %d: code %d", count, code)
		}
	})
}

const runVmFileSyncSeekLoopSource = `package main

import "sys/os"

func main() {
	var file i32 = os.Create("allocs.txt")
	var i i32
	var synced bool
	var position i64
	for i = 0; i < COUNT; i++ {
		synced = os.Sync(file)
		position = os.Seek(file, 0L, 0)
		synced = os.Sync(-1)
	}
	var closed bool = os.Close(file)
}
`

const runVmInputLineReadLoopSource = `package main

import "sys/os"

func main() {
	var line [16]ui8
	var length i32
	var i i32
	for i = 0; i < COUNT; i++ {
		length = os.InputLineRead(line)
	}
}
`

// TestFunctionalRunVmLibraryLoopAllocs runs os.Sync and os.Seek on an open
// and an unknown handle, and os.InputLineRead, once and a thousand times
// on vm. Both runs allocate the same, so the calls in the loop allocate
// nothing (VMALLOC-018).
func TestFunctionalRunVmLibraryLoopAllocs(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram()
	discardStdout(t)
	stdinText := strings.Repeat("12345\n", 5000)
	for name, source := range map[string]string{"sync and seek": runVmFileSyncSeekLoopSource, "input line read": runVmInputLineReadLoopSource} {
		once := runVmLibraryLoopAllocs(t, source, 1, stdinText)
		thousand := runVmLibraryLoopAllocs(t, source, 1000, stdinText)
		if thousand != once {
			t.Errorf("%s: %.0f allocations a run with 1000 calls, %.0f with 1", name, thousand, once)
		}
	}
}
