# Where CX still uses the computer directly

This page lists every place in the core, the compiler, the runtime and the
libraries of CX that uses the computer directly, and explains why each one has
to go. The tables are generated from [host-codes.txt](../host-codes.txt), so
they always match the code. [HostSeparation.md](HostSeparation.md) describes
the check behind the list.

* [What the host is](#what-the-host-is)
* [Why this matters](#why-this-matters)
* [The kinds of defect](#the-kinds-of-defect)
* [The state of the work](#the-state-of-the-work)
* [All places](#all-places)

## What the host is

A CX program computes with numbers and memory. For everything else, such as a
file, the time, a network connection or a window, it has to ask the computer it
runs on. The part of CX that talks to the computer is the **host**.

The plan is that there is one door between the two. A program sends a command,
such as "read these bytes of this file", and the host answers it. The commands
are the [host ABI](CxHostAbi.md). The rest of CX then knows nothing about files
or clocks. It only knows commands.

Today many parts of CX still go around the door. They open a file or read the
clock themselves. Each such place is a defect. It has a number, such as
`HOST-107`, and a comment with that number stands above it in the source.

## Why this matters

A place that goes around the door can break three things.

* **Equal runs.** The same program with the same input should do the same thing
  every time, on every computer. A place that reads the clock or depends on the
  computer can make two runs differ.
* **Replay.** A run can be recorded and played again, to find an error or to
  prove a result. The record holds the answers of the host. What did not come
  through the door is missing in the record.
* **Limits.** The person who starts a program says what it may use. The rule is
  checked once, at the door. A place beside the door needs a check of its own.

Some places break none of the three. They are still in the list, because the
code sits in the wrong part of CX.

## The kinds of defect

### State

**What is wrong.** State is what a run remembers, such as its open windows or
its started processes. Some of it is kept in one variable for the whole cx
process, and some of it is kept in the program although it belongs to the host.
Two programs in one process then share it, and one changes what the other sees.

**Example.** `HOST-121`. The processes that `osproc.RunStart` starts were kept in
one table of 16 rows. When one program filled it, another could start none.
Each run now has a table of its own.

**Repair.** Each run has one state struct that owns everything of the run, see
[RunState.md](RunState.md). What
belongs to the host moves into the host.

### Files

**What is wrong.** The code opens, reads or lists files itself. In the compiler
and in the tools for developers this only means that the code is in the wrong
place. In the runtime a record of the run does not hold what was read.

**Example.** `HOST-088`. Textures and sounds are opened beside the file commands,
so a replay needs the original files.

**Repair.** Programs use the file commands of the host ABI. The compiler gets
the source text from the caller and opens nothing.

### Clock

**What is wrong.** The time is different in every run. When a program reads it
directly, the run cannot be repeated.

**Example.** `HOST-109`. `time.Sleep` waits on the clock of the computer, and a
replay waits as long as the first run did.

**Repair.** The program asks with a clock command. The host answers with the
real time, with the recorded time, or with a fixed time in a test.

### Random numbers

**What is wrong.** Without a given start value, the random numbers come from the
computer and are different in every run.

**Example.** `HOST-113`, now removed. `ui64.rand` took its number from the
random source of the cx process. It asks the host now.

**Repair.** The random command of the host ABI. The host notes the numbers or
makes them from a start value that the caller gives.

### Network

**What is wrong.** The core opens connections and reads them in the background.
What arrives, and when, is different in every run. The part of CX that should
only compute holds the sockets.

**Example.** `HOST-051`. The network code of the core has two background tasks
for each connection.

**Repair.** The network code moves into the host. Programs use the socket
commands, and the allowed addresses are checked in front of the host.

### Terminal, input and output

**What is wrong.** The code writes to the terminal or reads the keyboard of the
cx process, and not the output and input that belong to the run. Text of two
programs is mixed, and a record misses it.

**Example.** `HOST-114`. The report of a failed test goes to the output of the
cx process and not to the output of the run.

**Repair.** Each run gets its input and output from the caller, and later from
commands of the host ABI.

### Processes and the end of a run

**What is wrong.** Some code starts another process, and some code ends the
whole cx process. When two programs run in one process, an error in one of them
ends both.

**Example.** `HOST-106`. `os.Exit` of a CX program ended the process that ran it.
It now ends only the run.

**Repair.** An error ends the run only. The caller gets the error and the exit
code. Starting another process becomes a command that the caller has to allow.

### Graphics and sound

**What is wrong.** The code calls the graphics, window and sound libraries of
the computer directly. Most of this code is right in itself and only has to move
into the host. The rest depends on the screen or on the time of the computer.

**Example.** `HOST-125`. Each graphics opcode calls OpenGL itself.

**Repair.** The window code moves into the host. The drawing calls become
commands, and mouse and keyboard events reach the program in one fixed order.

### Environment

**What is wrong.** The code looks at a property of the computer, such as its
operating system or an environment variable, and behaves differently.

**Example.** `HOST-118`. The separator in a path is `\` on Windows and `/` on all
other systems, so the same program prints two results.

**Repair.** Programs see one fixed value everywhere. What must differ is given by
the caller.

### Float functions

**What is wrong.** Functions such as `sin` and `pow` may round the last digit
differently on another kind of processor. For most programs this does not
matter. For a result that has to be equal on every computer it does.

**Example.** `HOST-095`. The virtual machine calls `sin` of the Go library, which
has its own version for some processors. That the results differ was not
measured here.

**Repair.** CX gets its own version of these functions, which uses only basic
arithmetic.

### Goroutines

**What is wrong.** A goroutine is a task of Go that runs beside the program. The
computer decides which task is first, so the order of the results can change.

**Example.** `HOST-041`. Network data is taken in the order in which the
background tasks deliver it.

**Repair.** The core does one thing after the other. Tasks that have to wait for
the computer live in the host.

### Order of a table

**What is wrong.** A Go map returns its entries in a different order each time.
A result made in that order differs between runs.

**Example.** `HOST-143`. The list of package names came in a different order in
each run.

**Repair.** The entries are used in the order in which they were added.

<!-- generated by t0-cx-tools-hostseparation -->

## The state of the work

A layer is a part of CX. "Only has to move" is code that is right and sits in
the wrong part.

| layer | places | open | only has to move | stays | removed |
|---|---|---|---|---|---|
| core | 54 | 40 | 3 | 3 | 8 |
| compiler | 17 | 3 | 0 | 0 | 14 |
| runtime | 30 | 24 | 0 | 2 | 4 |
| library | 47 | 19 | 22 | 0 | 6 |
| all | 148 | 86 | 25 | 5 | 32 |

## All places

The text of a removed place says what was wrong before.

### Places: State

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-009 | `t0-cx-library-driver/t0-cx-core-hostpath/path-base-table.go` `baseTable` | one table of host paths for all programs, it reads the working directory and warns on stderr | equal runs | open |
| HOST-043 | `t1-cx-core-networkbatch/net-batch-state.go` `NetRunMode` | one record or replay mode for all programs of the process | replay | removed |
| HOST-070 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramFileSystem` | the program holds the files of the host | replay, limits | open |
| HOST-071 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramHostProvider` | the program holds the old command layer beside the ABI | replay, limits | open |
| HOST-072 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramOsprocRun` | the program holds a function that starts a process | equal runs, replay, limits | open |
| HOST-073 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramStdoutWriter` | the program holds the output streams of the host | replay | open |
| HOST-074 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramExitHaltEnabled` | a setting of the host decides if os.Exit ends the process, it must always end only the run | limits | removed |
| HOST-075 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramStopRequested` | another goroutine stops the run at a step that differs by run, needs that step in the record | equal runs | open |
| HOST-076 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramOsprocTraceSink` | the program holds the trace of the host | none | open |
| HOST-077 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.programFileProvider` | the program holds the old command layer beside the ABI | replay, limits | open |
| HOST-078 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramStdin` | the program holds the stdin of the host | equal runs, replay | open |
| HOST-079 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramTerminal` | the program holds the terminal of the host | equal runs, replay | open |
| HOST-080 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramNet` | the program holds the sockets of the host | equal runs, replay | open |
| HOST-081 | `t3-cx-core-ast/cx-program_def.go` `CXProgram.ProgramRandomSource` | the program holds a random source, and without one the numbers cannot be repeated | equal runs, replay | removed |
| HOST-082 | `t3-cx-core-ast/os-library-state.go` | the state of the file opcodes holds commands of the old layer | replay | open |
| HOST-083 | `t3-cx-core-ast/program-file-state.go` | the program holds the open files and the file log | replay, limits | open |
| HOST-084 | `t3-cx-core-ast/program-file-state_nocxcorelibraryfile.go` | the program holds the open files and the file log | none | open |
| HOST-085 | `t3-cx-core-ast/program-net-state.go` | the program holds the sockets of the host | equal runs, replay | open |
| HOST-091 | `t3-cx-runtime-vm/file-opcode-run_nocxos.go` | the executor names the old command layer | none | open |
| HOST-092 | `t3-cx-runtime-vm/image-runner.go` `ImageRunner.ImageRunnerRun` | gives an image a terminal state of the host | none | open |
| HOST-093 | `t3-cx-runtime-vm/machine-file-state.go` | the machine holds the open files and the file log | replay, limits | open |
| HOST-096 | `t3-cx-runtime-vm/machine-net-state.go` | the machine holds the sockets of the host | equal runs, replay | open |
| HOST-099 | `t3-cx-runtime-vm/vm-machine.go` `Machine.MachineHostProvider` | the machine holds the old command layer beside the ABI | replay, limits | open |
| HOST-100 | `t3-cx-runtime-vm/vm-machine.go` `Machine.machineCommand` | the machine holds a command of the old layer | none | open |
| HOST-101 | `t3-cx-runtime-vm/vm-machine.go` `Machine.machineCommandResult` | the machine holds a result of the old layer | none | open |
| HOST-102 | `t3-cx-runtime-vm/vm-machine.go` `Machine.MachineStopRequested` | another goroutine stops the run at a step that differs by run, needs that step in the record | equal runs | open |
| HOST-103 | `t3-cx-runtime-vm/vm-machine.go` `Machine.MachineTerminal` | the machine holds the terminal of the host | equal runs, replay | open |
| HOST-104 | `t3-cx-runtime-vm/vm-machine.go` `Machine.MachineProgramRun` | the machine holds a function that starts a process | equal runs, replay, limits | open |
| HOST-105 | `t3-cx-runtime-vm/vm-machine.go` `MachineNew` | makes a terminal state of the host for every machine | none | open |
| HOST-121 | `t5-cx-library-fileopcodes/osproc-library-state.go` `osprocCommandRunSlots` | one table of processes for all programs of the process | equal runs, limits | removed |
| HOST-126 | `t5-cx-library-graphics/cxfx-state.go` `cxfxState` | one text buffer for the GL calls of all programs of the process | equal runs | open |
| HOST-127 | `t5-cx-library-graphics/event-queue.go` `events` | one queue of window events for all programs of the process | equal runs, replay | removed |
| HOST-147 | `t2-cx-core-runstate/net-source.go` `NetSource` | the state of a run names the record file of the host | replay | open |

### Places: Files

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-001 | `t0-cx-compiler-packagestore/bolt-database.go` | the compiler keeps packages in a database file of the host | none | removed |
| HOST-002 | `t0-cx-compiler-sourceargs/source-argument-parse.go` | the compiler opens and lists source files itself | limits | removed |
| HOST-004 | `t0-cx-core-objmodelgen/object-model-manager-generate.go` | a program for developers sits in the core and writes files | none | removed |
| HOST-005 | `t0-cx-core-objmodelgen/object-model-site-counts.go` | a program for developers sits in the core and reads files | none | removed |
| HOST-010 | `t0-cx-library-driver/t0-cx-core-hostpath/workspace-root-resolve.go` `WorkspaceRootResolve` | resolves a path from the working directory of the host | equal runs | open |
| HOST-011 | `t0-cx-library-driver/t1-cx-core-sandbox/file-system-local-storage_js.go` | the files of a browser page | none | open, only has to move |
| HOST-012 | `t0-cx-library-driver/t1-cx-core-sandbox/file-system-memory.go` `FileSystemMemory.FileSystemFileOpen` | takes the open flags of the host, whose numbers differ by system | none | open |
| HOST-014 | `t0-cx-library-driver/t1-cx-core-sandbox/path-file-operation.go` | passes the open flags of the host, whose numbers differ by system | none | open |
| HOST-015 | `t0-cx-library-driver/t1-cx-core-sandbox/root-directory.go` | the files of the real computer | none | open, only has to move |
| HOST-016 | `t0-cx-library-driver/t1-cx-core-sandbox/root-directory_tinygo.go` | the files of the real computer without os.Root, D130 | limits | open, only has to move |
| HOST-037 | `t0-cx-runtime-filelog/file-log-open.go` | opens files outside the sandbox for the cx command and keeps one switch per process | none | open |
| HOST-038 | `t1-cx-compiler-packageloader/program-load.go` | the compiler reads source files itself | limits | removed |
| HOST-039 | `t1-cx-core-gidtaggen/gid-tag-generate.go` | a program for developers sits in the core and writes files | none | removed |
| HOST-044 | `t1-cx-core-networkbatch/net-record-writer.go` | creates the record file outside the sandbox | none | open |
| HOST-045 | `t1-cx-core-networkbatch/net-replay.go` | reads the record file outside the sandbox | none | open |
| HOST-062 | `t2-cx-core-opcodegen/opcode-table-generate.go` | a program for developers sits in the core and writes files | none | open |
| HOST-063 | `t2-cx-library-cxshell/shell-run.go` | a shell uses the file system directly, needs the file commands (T55j) | replay | open |
| HOST-088 | `t3-cx-core-ast/program-sandbox-file-open.go` | opens textures and sounds beside the command layer, so no record holds them | replay | open |
| HOST-090 | `t3-cx-runtime-vm/file-opcode-run.go` | the executor makes and runs commands of the old layer | replay | open |
| HOST-138 | `t6-cx-compiler-parsing/preliminary-stage.go` `preliminaryImportSourceFilesOpen` | the compiler takes open files of the host | limits | removed |
| HOST-139 | `t6-cx-compiler-parsing/preliminary-stage.go` `preliminaryImport` | the compiler takes open files of the host | limits | removed |
| HOST-140 | `t6-cx-compiler-parsing/preliminary-stage.go` `preliminaryImportPath` | the working directory of the host decides which package an import finds | equal runs | removed |

### Places: Clock

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-040 | `t1-cx-core-hosttrace/trace-provider.go` `TraceProvider.ProviderCommandRun` | reads the clock of the host to time a command | none | open |
| HOST-042 | `t1-cx-core-networkbatch/net-batch-state.go` | reads the clock and waits on a timer and a channel | equal runs, replay | open |
| HOST-094 | `t3-cx-runtime-vm/machine-host-call.go` `Machine.timeRead` | reads the clock of the host in the executor | equal runs, replay | removed |
| HOST-107 | `t4-cx-library-osopcodes/time-opcodes.go` `makeTimestamp` | reads the clock of the host | equal runs, replay | removed |
| HOST-108 | `t4-cx-library-osopcodes/time-opcodes.go` `OpTimeUnixNano` | reads the clock of the host | equal runs, replay | removed |
| HOST-109 | `t4-cx-library-osopcodes/time-opcodes.go` `OpTimeSleep` | sleeps in the process of the host | equal runs, replay | open |
| HOST-124 | `t5-cx-library-gostd/gotime-bindings_gen.go` | time.Parse compares an offset or a zone name with the time zone of the host, needs time.ParseInLocation with UTC | equal runs | removed |
| HOST-130 | `t5-cx-library-graphics/graphics-event.go` | reads the clock of the host for an event | equal runs, replay | open |
| HOST-137 | `t6-cx-compiler-parsing/preliminary-stage.go` `Preliminarystage` | the compiler starts profile timers of the process | none | removed |
| HOST-141 | `t6-cx-compiler-parsing/source-strings-parse.go` `parseSourceStrings` | the compiler starts profile timers of the process | none | removed |
| HOST-145 | `t2-cx-library-hostabilive/clock-commands.go` | the live host reads the clocks of the real computer | equal runs, replay | open, only has to move |

### Places: Random numbers

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-112 | `t4-cx-runtime-opcodes/random-number.go` `randomBelow` | takes the random source of the process | equal runs, replay | removed |
| HOST-113 | `t4-cx-runtime-opcodes/random-number.go` `randomUint64` | takes the random source of the process | equal runs, replay | removed |
| HOST-146 | `t2-cx-library-hostabilive/random-commands.go` | the live host takes the random source of the process | equal runs, replay | open, only has to move |

### Places: Network

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-046 | `t1-cx-core-networkbatch/net-socket-errno_js.go` | the socket error numbers of the host | equal runs | open |
| HOST-047 | `t1-cx-core-networkbatch/net-socket-errno_unix.go` | the socket error numbers of the host | equal runs | open |
| HOST-048 | `t1-cx-core-networkbatch/net-socket-errno_windows.go` | the socket error numbers of the host | equal runs | open |
| HOST-049 | `t1-cx-core-networkbatch/net-socket-open.go` | opens sockets of the host, no permission limits the address | equal runs, replay, limits | open |
| HOST-050 | `t1-cx-core-networkbatch/net-socket-open_js.go` | opens sockets of the page or its virtual network and reads an environment variable at start | equal runs, replay, limits | open |
| HOST-051 | `t1-cx-core-networkbatch/net-socket.go` | reads and writes sockets of the host in goroutines | equal runs, replay | open |
| HOST-052 | `t1-cx-core-networkbatch/net-state.go` | the sockets, the timer and the channel of the host in the state of the core | equal runs, replay | open |
| HOST-053 | `t1-cx-core-networkbatch/net-vnet-listener_js.go` | accepts connections of the virtual network of a page | equal runs, replay | open |
| HOST-097 | `t3-cx-runtime-vm/net-opcode-run.go` | the executor calls the sockets of the host itself | equal runs, replay | open |

### Places: Terminal, input and output

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-007 | `t0-cx-core-terminal/screen-stdout.go` `ScreenStdoutWrite` | writes to the stdout of the host | equal runs, replay, limits | open |
| HOST-008 | `t0-cx-core-terminal/terminal-argument-input.go` `ProgramState.InputLineRead` | reads the stdin of the host | equal runs, replay | open |
| HOST-054 | `t1-cx-library-terminalos/screen-raw-terminal.go` | the terminal of the host and a goroutine that reads its keys | equal runs, replay | open, only has to move |
| HOST-064 | `t3-cx-compiler-llvm/runtime.c.txt` | the C runtime calls files, sockets, the clock, threads and stdin of the host itself | equal runs, replay, limits | open |
| HOST-069 | `t3-cx-core-ast/cx-ir-state.go` `cxIrStateGrowWarn` | writes a warning to the stderr of the host, needs a writer that the caller gives | none | removed |
| HOST-086 | `t3-cx-core-ast/program-output-writer.go` `CXProgram.ProgramStdoutWriterOf` | falls back to the stdout of the host | replay | open |
| HOST-087 | `t3-cx-core-ast/program-output-writer.go` `CXProgram.ProgramStderrWriterOf` | falls back to the stderr of the host | replay | open |
| HOST-098 | `t3-cx-runtime-vm/terminal-opcode-run.go` | the executor calls the terminal of the host itself | equal runs, replay | open |
| HOST-114 | `t4-cx-runtime-printer/vm-stop-print.go` `VmTestFailurePrint` | writes to the stdout of the host and not to the writer of the run | replay | removed |

### Places: Processes and the end of a run

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-003 | `t0-cx-core-assert/shared-invariant.go` `SharedInvariantTrue` | ends the process only for what no run can cause, the check of a run is RunInvariantTrue and ends only that run | limits | stays |
| HOST-055 | `t1-cx-runtime-profiling/profile-cpu-rate.go` | starts the CPU profile of the process | none | open |
| HOST-056 | `t1-cx-runtime-profiling/profile-cpu-rate_tinygo.go` | starts the CPU profile of the process | none | open |
| HOST-057 | `t1-cx-runtime-profiling/profile-descriptor-replace_linux.go` | replaces a file descriptor of the process | none | open |
| HOST-058 | `t1-cx-runtime-profiling/profile-descriptor-replace_unix.go` | replaces a file descriptor of the process | none | open |
| HOST-059 | `t1-cx-runtime-profiling/profile-start-stop.go` | reads the clock, writes profiles, ends the process and keeps its state per process | none | open |
| HOST-060 | `t1-cx-runtime-profiling/profile-stderr-mute_unix.go` | replaces the stderr of the process with a pipe | none | open |
| HOST-068 | `t3-cx-core-ast/compile-error-list.go` `CXProgram.CXProgramCompileErrorExit` | a compile error ends the process, needs an error that the caller gets | limits | removed |
| HOST-106 | `t4-cx-library-osopcodes/os-exit-opcode.go` `OpOsExit` | os.Exit ends the process, needs the exit code in the result of the run | limits | removed |
| HOST-116 | `t1-cx-library-osprocstate/command-run_def.go` | holds a process of the host and its channels | equal runs, replay, limits | open |
| HOST-119 | `t5-cx-library-fileopcodes/osproc-command-run.go` | starts processes of the host, waits in goroutines and measures time | equal runs, replay, limits | open |
| HOST-122 | `t5-cx-library-fileopcodes/osproc-run-opcode.go` | starts a process of the host and waits for it in goroutines | equal runs, replay, limits | open |
| HOST-134 | `t5-cx-library-javascript/javascript-library_js.go` | runs JavaScript of the page without a limit once enabled | equal runs, replay, limits | open |
| HOST-135 | `t5-cx-library-javascript/value-reference-table_js.go` | holds objects of the page | equal runs, replay, limits | open |

### Places: Graphics and sound

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-017 | `t0-cx-library-glfw/glfw-action-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-018 | `t0-cx-library-glfw/glfw-functions-desktop.go` | the windows and the time of the GLFW library | equal runs, replay | open, only has to move |
| HOST-019 | `t0-cx-library-glfw/glfw-functions_js.go` | the time and the events of a browser page | equal runs, replay | open, only has to move |
| HOST-020 | `t0-cx-library-glfw/glfw-hint-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-021 | `t0-cx-library-glfw/glfw-input-mode-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-022 | `t0-cx-library-glfw/glfw-key-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-023 | `t0-cx-library-glfw/glfw-modifier-key-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-024 | `t0-cx-library-glfw/glfw-monitor_js.go` | the size of the screen of a browser page | equal runs | open, only has to move |
| HOST-025 | `t0-cx-library-glfw/glfw-mouse-button-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-026 | `t0-cx-library-glfw/glfw-window-desktop.go` | a type of the GLFW library | none | open, only has to move |
| HOST-027 | `t0-cx-library-glfw/glfw-window_js.go` | the canvas, the keyboard and the mouse of a browser page | equal runs, replay | open, only has to move |
| HOST-028 | `t0-cx-library-webgl/context-object_js.go` | the WebGL context of a browser page | none | open, only has to move |
| HOST-029 | `t0-cx-library-webgl/context-state_js.go` | the WebGL context of a browser page | none | open, only has to move |
| HOST-030 | `t0-cx-library-webgl/fixed-function-pipeline_js.go` | the WebGL context of a browser page | none | open, only has to move |
| HOST-031 | `t0-cx-library-webgl/gpu-compute-calls_js.go` | the WebGL context of a browser page | equal runs, replay | open, only has to move |
| HOST-033 | `t0-cx-library-webgl/name-table_js.go` | the WebGL objects of a browser page | none | open, only has to move |
| HOST-034 | `t0-cx-library-webgl/opengl-calls_js.go` | the WebGL calls of a browser page | equal runs, replay | open, only has to move |
| HOST-035 | `t0-cx-library-webgl/staging-buffer_js.go` | the memory that a browser page shares with WebGL | none | open, only has to move |
| HOST-125 | `t5-cx-library-graphics/cxfx-opcode-dispatch_gen.go` | calls OpenGL from the switch over the opcodes | equal runs, replay | open |
| HOST-128 | `t5-cx-library-graphics/font-gltext.go` | draws text with a library that calls OpenGL | none | open |
| HOST-129 | `t5-cx-library-graphics/gl-desktop-binding.go` | names the constants and functions of OpenGL | none | open |
| HOST-131 | `t5-cx-library-graphics/graphics-state.go` | pins memory of CX for the graphics processor | none | open |
| HOST-132 | `t5-cx-library-graphics/openal-opcodes.go` | calls the OpenAL library | none | open |
| HOST-133 | `t5-cx-library-graphics/opengl-opcodes.go` | calls OpenGL with addresses of memory of CX | equal runs, replay | open |

### Places: Environment

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-013 | `t0-cx-library-driver/t1-cx-core-sandbox/file-system-os.go` `FileSystemOs.FileSystemWorkingDirectoryRead` | gives the program the path of the working directory of the host, needs the fixed path / | equal runs, replay, limits | open |
| HOST-036 | `t0-cx-runtime-buildversion/build-version-record.go` | reads the version that the Go tool wrote into the binary, no program sees it | none | stays |
| HOST-065 | `t3-cx-compiler-llvm/runtime.c.txt` `stackBudgetDefault` | the stack limit of the host decides where a program overflows, needs a fixed size in the image | equal runs | removed |
| HOST-067 | `t3-cx-compiler-llvm/runtime.c.txt` `netStart` | an environment variable of the host turns replay on | replay | open |
| HOST-089 | `t3-cx-core-ast/runtime-error-record.go` `runtimeErrorRecordSet` | gives the Go stack to the writer of the run for --debug, no program sees it | none | stays |
| HOST-115 | `t4-cx-runtime-printer/vm-stop-print.go` `VmErrorPrint` | gives the Go stack to the writer of the run for --debug, no program sees it | none | stays |
| HOST-117 | `t5-cx-library-fileopcodes/os-file-opcodes.go` `OpOsGetWorkingDirectory` | adds the path separator of the host, needs always a slash | equal runs | open |
| HOST-118 | `t5-cx-library-fileopcodes/os-file-opcodes.go` `osPathSeparator` | gives the program the path separator of the host, needs always a slash | equal runs | open |
| HOST-120 | `t5-cx-library-fileopcodes/osproc-command-run.go` `OpOsprocEnvironmentVariableRead` | reads any environment variable of the host once osproc is enabled | equal runs, replay, limits | open |
| HOST-136 | `t6-cx-compiler-parsing/compile-time-if-reader.go` `compileTimeIfReader.builtinRead` | the system of the host chooses the code that is compiled, needs a target that the caller gives | equal runs | removed |
| HOST-148 | `t0-cx-core-assert/violation-location.go` | names the Go line and stack of a failed check in its error text, no program sees them | none | stays |

### Places: Float functions

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-032 | `t0-cx-library-webgl/matrix-column-major_js.go` | sin and cos of the matrix that goes to the graphics processor | none | open, only has to move |
| HOST-066 | `t3-cx-compiler-llvm/runtime.c.txt` `CX_FLOAT_MATH` | sin, pow and others come from the C library and differ in the last bit, needs one own implementation | equal runs, replay | open |
| HOST-095 | `t3-cx-runtime-vm/machine-loop.go` `Machine.slow` | sin, pow and others of Go differ by processor in the last bit, needs one own implementation | equal runs, replay | open |
| HOST-110 | `t4-cx-runtime-opcodes/f32-opcodes.go` | sin, pow and others of Go differ by processor in the last bit, needs one own implementation | equal runs, replay | open |
| HOST-111 | `t4-cx-runtime-opcodes/f64-opcodes.go` | sin, pow and others of Go differ by processor in the last bit, needs one own implementation | equal runs, replay | open |
| HOST-123 | `t5-cx-library-gostd/gomath-bindings_gen.go` | the functions of Go math differ by processor in the last bit, needs one own implementation | equal runs, replay | open |

### Places: Goroutines

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-006 | `t0-cx-core-output/ring-buffer-thread.go` | the output buffer of the core starts a goroutine that writes | none | open |
| HOST-041 | `t1-cx-core-networkbatch/net-arrival.go` | takes arrivals from goroutines in the order they come | equal runs, replay | open |
| HOST-061 | `t2-cx-compiler-declarationextractor/declaration-extract.go` | the order of the result and the first error depend on which goroutine ends first, needs one pass in source order | equal runs | removed |

### Places: Order of a table

| code | file and function | what it does | breaks | status |
|---|---|---|---|---|
| HOST-142 | `t7-cx-compiler-astapi/argument-add.go` `FunctionAccessibleArgsByTypeGet` | the order of the arguments follows a Go map, needs the order of the packages | equal runs | removed |
| HOST-143 | `t7-cx-compiler-astapi/package-add-list.go` `PackagesNameListGet` | the order of the names follows a Go map, needs the order of the packages | equal runs | removed |
| HOST-144 | `t7-cx-compiler-astapi/package-function-find.go` `FunctionFind` | a Go map decides which of two functions with one name is found, needs the order of the packages | equal runs | removed |

<!-- end of the generated part -->
