package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-runtime-sandbox"
)

// programRunFileHoldSource opens the file held and prints the handle, waits
// for the file held.go, then writes mark through the handle it still holds,
// prints its new position and ends with the file open.
func programRunFileHoldSource(mark int) string {
	return fmt.Sprintf(`package main

import "sys/os"

func main() {
	var file i32 = os.Create("held")
	printf("handle %%d\n", file)
	var text str
	var found bool
	for !found {
		text, found = os.ReadAllText("held.go")
	}
	var written bool = os.WriteStr(file, "mark%d")
	var position i64 = os.Seek(file, 0L, 1)
	printf("mark %%d %%v\n", position, written)
}
`, mark)
}

// programRunFileIntruderSource uses the handles 0 to 3, which it never opened,
// and the file name of another sandbox.
func programRunFileIntruderSource(name string) string {
	return fmt.Sprintf(`package main

import "sys/os"

func main() {
	var handle i32
	var used bool
	for handle = 0; handle < 4; handle++ {
		used = os.WriteStr(handle, "x") || os.Close(handle) || os.Seek(handle, 0L, 0) >= 0L
		if used {
			printf("reached the handle %%d\n", handle)
		}
	}
	var text str
	var found bool
	text, found = os.ReadAllText("%s")
	printf("found %%v\n", found)
}
`, name)
}

// programRunFileGo lets the program that holds a file in dir go on.
func programRunFileGo(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "held.go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Two programs hold a file under the same handle at the same time, each in a
// sandbox of its own, and a third reaches neither the handles nor the paths.
func TestIntegrationProgramRunFileTwoPrograms(t *testing.T) {
	for _, executors := range [][2]string{{"old", "old"}, {"vm", "vm"}, {"old", "auto"}} {
		t.Run(executors[0]+"-"+executors[1], func(t *testing.T) {
			var dirs [2]string
			var programs [2]*programRunNetProcess
			for index, executor := range executors {
				dirs[index] = t.TempDir()
				programs[index] = programRunFileProcessStart(t, executor, dirs[index], nil, programRunFileHoldSource(100+index))
				if line := programs[index].programRunNetProcessLine(t); line != "handle 0" {
					t.Fatalf("program %d printed %q, want handle 0", index, line)
				}
			}
			intruder := programRunFileProcessStart(t, executors[1], t.TempDir(), nil, programRunFileIntruderSource("held"))
			if line := intruder.programRunNetProcessLine(t); line != "found false" {
				t.Errorf("a program without files printed %q", line)
			}
			intruder.programRunNetProcessEnd(t, valuetypes.CXSuccess)
			for index := range programs {
				programRunFileGo(t, dirs[index])
				if line, want := programs[index].programRunNetProcessLine(t), "mark 15 true"; line != want {
					t.Errorf("program %d printed %q, want %q", index, line, want)
				}
				programs[index].programRunNetProcessEnd(t, valuetypes.CXSuccess)
				if content, err := os.ReadFile(filepath.Join(dirs[index], "held")); err != nil || !strings.HasSuffix(string(content), fmt.Sprint("mark", 100+index)) {
					t.Errorf("the file of program %d holds %v, %v", index, content, err)
				}
			}
		})
	}
}

// The stop of a program closes the file it left open and no file of another
// program, and so does its end.
func TestIntegrationProgramRunFileStopOneProgram(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			var counters [2]programRunFileCounter
			var programs [2]*programRunNetProcess
			for index := range programs {
				counters[index].FileSystemMemory = sandbox.FileSystemMemoryMake()
				programs[index] = programRunFileProcessStart(t, executor, t.TempDir(), &counters[index], programRunFileHoldSource(100+index))
				if line := programs[index].programRunNetProcessLine(t); line != "handle 0" {
					t.Fatalf("program %d printed %q, want handle 0", index, line)
				}
			}
			programs[0].programRunNetProcessStop()
			programs[0].programRunNetProcessEnd(t, valuetypes.CXRuntimeStopped)
			if stopped, running := counters[0].programRunFileCounterOpen.Load(), counters[1].programRunFileCounterOpen.Load(); stopped != 0 || running != 1 {
				t.Errorf("the stopped program has %d open files, want 0, and the other %d, want 1", stopped, running)
			}
			file, err := counters[1].FileSystemMemory.FileSystemFileOpen("held.go", os.O_RDWR|os.O_CREATE)
			if err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			if line := programs[1].programRunNetProcessLine(t); line != "mark 15 true" {
				t.Errorf("the program beside the stopped one printed %q", line)
			}
			programs[1].programRunNetProcessEnd(t, valuetypes.CXSuccess)
			if ended := counters[1].programRunFileCounterOpen.Load(); ended != 0 {
				t.Errorf("the ended program has %d open files, want 0", ended)
			}
		})
	}
}

// A program that holds a file runs beside a server program, which answers
// while the file is open and after its program has ended.
func TestIntegrationProgramRunFileBesideNetServer(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			dir := t.TempDir()
			program := programRunFileProcessStart(t, executor, dir, nil, programRunFileHoldSource(7))
			if line := program.programRunNetProcessLine(t); line != "handle 0" {
				t.Fatalf("the file program printed %q, want handle 0", line)
			}
			server := programRunNetProcessStart(t, executor, programRunNetServerSource('s'))
			connection := programRunNetDial(t, server.programRunNetProcessPort(t))
			programRunNetAnswer(t, connection, 's')
			programRunFileGo(t, dir)
			if line := program.programRunNetProcessLine(t); line != "mark 13 true" {
				t.Errorf("the file program printed %q", line)
			}
			program.programRunNetProcessEnd(t, valuetypes.CXSuccess)
			programRunNetAnswer(t, connection, 's')
		})
	}
}

// programRunFileChurnSource writes, reads and lists its own files on a ram disk
// it shares with other programs, with its file log on for the first round.
func programRunFileChurnSource(name string) string {
	return fmt.Sprintf(`package main

import "sys/os"

func main() {
	var round i32
	var file i32
	var ok bool
	var position i64
	var value i32
	var names str
	os.LogFile(true)
	ok = os.DirectoryCreate("%[1]s")
	for round = 0; round < 300; round++ {
		file = os.Create("%[1]s/data")
		os.LogFile(false)
		ok = os.WriteI32(file, round)
		position = os.Seek(file, 0L, 0)
		value, ok = os.ReadI32(file)
		names, ok = os.DirectoryList(".")
		if !os.Close(file) || value != round || !ok {
			printf("round %%d read %%d\n", round, value)
			return
		}
	}
	printf("done\n")
}
`, name)
}

// Programs share one ram disk of the host at the same time, and the file log
// of each has its own calls only and goes to its own output.
func TestIntegrationProgramRunFileSharedRamDisk(t *testing.T) {
	fileSystem := sandbox.FileSystemMemoryMake()
	holder := programRunFileProcessStart(t, "vm", t.TempDir(), fileSystem, programRunFileHoldSource(1))
	if line := holder.programRunNetProcessLine(t); line != "handle 0" {
		t.Fatalf("the holder printed %q", line)
	}
	names := []string{"north", "south", "east", "west"}
	var programs []*programRunNetProcess
	for index, name := range names {
		programs = append(programs, programRunFileProcessStart(t, []string{"old", "auto"}[index%2], t.TempDir(), fileSystem, programRunFileChurnSource(name)))
	}
	for index, name := range names {
		for _, want := range []string{"DirectoryCreate: Creating '" + name + "' in 'memory'", "FileCreate: Creating '" + name + "/data' in 'memory'", "done"} {
			if line := programs[index].programRunNetProcessLine(t); line != want {
				t.Errorf("program %s printed %q, want %q", name, line, want)
			}
		}
		programs[index].programRunNetProcessEnd(t, valuetypes.CXSuccess)
	}
}

// A program that ends while its CPU profile runs stops it, so the next one can
// start its own, and a profile of a program that still runs is refused with
// the reason on the output of the program that asked.
func TestIntegrationProgramRunFileProfile(t *testing.T) {
	source := "package main\n\nfunc main() {\n\tStartCPUProfile(\"cpu.pprof\", 100)\n\tprintf(\"ran\\n\")\n}\n"
	for range 2 {
		program := programRunFileProcessStart(t, "old", t.TempDir(), nil, source)
		if line := program.programRunNetProcessLine(t); line != "ran" {
			t.Errorf("the program printed %q", line)
		}
		program.programRunNetProcessEnd(t, valuetypes.CXSuccess)
	}
	endless := programRunFileProcessStart(t, "old", t.TempDir(), nil, strings.Replace(source, "\\n\")", "\\n\")\n\tfor true {\n\t}", 1))
	if line := endless.programRunNetProcessLine(t); line != "ran" {
		t.Errorf("the endless program printed %q", line)
	}
	refused := programRunFileProcessStart(t, "old", t.TempDir(), nil, source)
	if line := refused.programRunNetProcessLine(t); line != "start CPU profile: cpu profiling already in use" {
		t.Errorf("the second profile printed %q", line)
	}
}
