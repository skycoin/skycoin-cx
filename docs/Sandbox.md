# The CX execution environment

This document scopes the CX sandbox, which the project lead calls the
execution environment (task T55, decision D196). CX stays a minimal
language. Everything a program does outside its own memory, files, network,
processes, the shell, the terminal, graphics, input, the clock and
randomness, goes through one layer. The layer runs each action as a typed
command, allows only the subset of commands a program's policy names, and
can record every command and its result so a run replays without the host.

Standard terms that are close to this, though none corresponds exactly, are
capability-based sandboxing, system call interposition, the command pattern,
deterministic record and replay (as in rr), and WASI host functions.

This is a design. The command encoding and the record of sections 2 and 4
are built (T55a), and so are the provider interface and the file provider,
which every file opcode now goes through (T55b, section 2, "File commands").
Section 1 lists what exists today, sections 2 to 8 are the design, section 9 holds the open questions and
section 10 the implementation tasks.

## 1. What exists today

### Libraries, flags and build tags

A system library is a group of opcodes that reach the host. Its rows are in
`LibraryTable` of `t1-cx-core-opcodetable/library-table.go`. The run enables
libraries or single operations with `cx --enable=` and `--disable=`, which
become `CXProgram.ProgramLibrariesEnabled` and the opcode bit set
`CXProgram.ProgramOperationsEnabled` (`opcodetable.OpcodeSet`). A program
that uses an operation that is not enabled is refused at load with
`CX_RUNTIME_LIBRARY_DISABLED`, and the run loop never checks (decision D119).
`osproc.Run`, the one remaining `LibraryCall`, is checked at run time.

| library | number | default | opcodes | build tag that links it into a `cx build` core |
|---|---|---|---|---|
| `file` | 1 | off | 820 to 875, 975 to 977 | `cxcorelibraryfile` |
| `net` | 2 | off | 805 to 819 | `cxcorelibrarynet` |
| `osproc` | 3 | off | 978 to 983 and `LibraryCall` 795 | `cxcorelibraryosproc` |
| `cipher` | 4 | off | 796 to 804 | `cxcorelibrarycipher`, `nocipher` drops it |
| `terminal` | 5 | on | 876 to 878, 1007 to 1013 | every core |
| `reflect`, `serialize`, `meta`, `cxir` | 6 to 9 | off | 880 to 957 | every core |
| `compiler` | 10 | off | 958 to 974 | none |
| `cxshell` | 11 | off | `cxshell.Run` | none, `cx build` refuses it |
| `clock` | 12 | off | `sys/time`, 135 to 137 | every core |
| `random` | 13 | off | `i8.rand` to `f64.rand`, 343 to 558 | every core |
| `graphics` | 14 | off | the `cxfx` opcodes of `sys/gl`, `sys/glfw`, `sys/gltext` and `sys/al` | none, needs the `cxfx` build of cx |
| `js` | registered | off | `sys/js`, see JavascriptLibrary.md | none, cx for js/wasm only |

`nocxos` drops the os opcodes entirely. The graphics opcodes of
`t5-cx-library-graphics` are linked only with the `cxfx` tag and need cgo.
`clock`, `random` and `graphics` always ran until #822. They are gated
because they break the determinism and self-containment of a program, and
are discouraged. `clock` reads the host clock, so a program should take the
time as an argument. `random` draws from `math/rand` unless the run seeds
it, so a program should carry its own generator from a seed argument, and
chain mode seeds it from the state and allows it. `graphics` opens host
windows, and the `terminal` library draws a text interface instead. A
`random` or `graphics` operation keeps its package in its name,
`--enable=random.i32.rand` or `--enable=graphics.gl.Clear`.

CX does not load external libraries. There is no plugin, `dlopen` or
foreign function call. Each library is wrapped by hand, as a built-in
library of `LibraryTable` or as a Go module registered into a cx binary
(docs/Wrappinggolanglibraries.md), and gated with `--enable`. An `--unsafe`
flag to load outside code is not planned (#822).

Today three things decide what a program can do, and they are separate.
Build tags decide what is linked. `--enable` decides what is allowed. The
host decides where a call goes, such as `--file-system` for files. The
design keeps all three and puts one command layer between the opcodes and
the host.

### File system (T31, D171)

`sandbox.FileSystem` in `t0-cx-library-driver/t1-cx-core-sandbox/file-system.go` is the one
interception point of every file opcode, set by the host as
`CXProgram.ProgramFileSystem`. Backings are `os` (a host directory opened
with `os.Root`, `--sandbox` names it), `memory` (a ram disk that starts
empty) and `localstorage` (the ram disk kept in browser localStorage under
js/wasm). `sandbox.PathClean` rejects absolute paths and paths that leave the
virtual root. `FileSystemEntry` carries no size, mode or time, so no backing
leaks them. `TestIntegrationFileSystemBackingsDeterministic` checks the same results on every
backing. Under TinyGo there is no `os.Root`, so `t2-cx-host-sandboxfiles/root-directory_tinygo.go` checks the
path in Go (D130), and CI runs the `TestIntegrationProgramSandbox` tests of t8-cx-command-cx with the TinyGo cx. Since T55b every file opcode issues a file command to the
provider of section 2, which runs it on this backing. Nothing records file
results yet (T55c). A program on the `os` backing depends on what the
directory holds when it starts.

### Networking (#508, D48 to D53, D82, D86)

`t1-cx-core-networkbatch` reads every socket in the background. The
program only sees a fixed batch made by `net.Update`, and nothing it sees
changes between two updates. `net.Clock` is the monotonic clock read once
per update (D51). `--net-record` writes every batch to a text sections replay
record, and `--net-replay` runs from it and opens no socket (D53). A replay
discards what the program sends (D82). Built programs and LLVM executables
read `CX_NET_REPLAY`. The record is part of the input hash of the execution
records. Under js/wasm, TCP on loopback uses the `vnet` virtual loopback of
bottle. The network batch is already a command pattern in all but name. One
update is one command whose result is the batch.

### Processes (`sys/osproc`, D170, D171)

`osproc.Run`, `RunOutputSplit`, `RunStart`, `RunPoll`, `RunKill`, `RunWait`
and `EnvironmentVariableRead` start real host processes without a shell. A
handle is a `CommandRun` library resource handle, at most 16 live. There is
an output size cap and a timeout. Under js/wasm and wasip1 a start returns
`RUN_UNSUPPORTED`. Nothing is recorded and nothing is confined. A host
process has every right of the user that runs cx.

### Shell (cxshell, D172, #687)

`t2-cx-library-cxshell` runs a shell script inside the executor with the
0magnet/sh interpreter and the in-process applets of websh. Every file goes
through the run's `sandbox.FileSystem`. `date` reads a clock given in
`Options.OptionsClock`, and `sleep` moves that clock instead of waiting. The
host environment and user database are never read, so `ls -l` shows the
owner and group `cx`. `&`, jobs, `kill`, `$RANDOM`, `$$` and process
substitution are refused. A command budget and a 16 MiB output limit
stop runaway scripts. CX calls it as `cxshell.Run(script)`, and `cx shell`
runs a script from the command line.

### Terminal (D142, #679)

`os.ArgCount`, `os.ArgRead`, `os.InputLineRead` and the screen functions
1007 to 1013 (`os.TerminalSizeGet` to `os.TerminalKeyRead`) are the
`terminal` library. Prints reach the terminal in the output mode bound at
load, `batch`, `instant` or `thread`. A host that embeds CX gives its own
screen to `ProgramRunOptionsScreen` of `cx.ProgramRun`. Arguments and stdin are the input of an
execution record. Keys and terminal size are not recorded.

### Graphics and input (cxfx)

`t5-cx-library-graphics` binds go-gl, glfw and OpenAL. Input arrives as glfw
callbacks that call a CX function through the interpreter's `Callback`
(`event-queue.go`, event types `AppKeyboard` to `AppPaint`). Nothing is recorded,
and the order of events depends on the window system.

### Time, randomness and the environment

`time.UnixMilli`, `time.UnixNano` and `time.Sleep` are the `clock` library. The
first two ask the host with the command `clock-wall_nanoseconds-read` of the
host ABI and `time.Sleep` with `clock-monotonic_nanoseconds-wait`, so a record
holds them and a replay does not wait. The rand opcodes are the `random` library and ask with
`random_i64-generate`. A host that needs the same numbers on every run gives
`CXProgram.ProgramHostAbiHost` a host with a seeded source and sets
`ProgramRandomSeeded`, and the program may then draw without
`--enable=random`. `CXProgram.ProgramStepCount`
and `ProgramStepLimit` count old-loop steps, and only chains set a limit.
`osproc.EnvironmentVariableRead` is the one way to read the host
environment. `t2-cx-core-environment/globals.go` still reads `CXPATH` at
init, and it is being removed.

### Chain mode (D179 to D181, D194)

`cx-chain.state/mode-refusal.go` of [cx-chain](https://github.com/skycoin/cx-chain) refuses, before a chain program runs, every
system library, every opcode outside the core and regexp groups (so
`sys/time`, `sys/os` and graphics), host-dependent float functions in spec
version 1, every float in spec version 2, and recursion. It clears the
enabled libraries so the state image does not depend on flags, seeds rand
with ChaCha8, and caps steps. The chain log is a hash chain of entries, each
signed with secp256k1 over the sequence, both hashes, the step count and the
call.

## 2. The command layer

### The idea

A program never touches the host. A host opcode builds a command value,
hands it to the provider bound at load, and reads the result. The provider
is the only code that touches the host. A recording provider wraps any
provider and appends each command and result to a record. A replay provider
answers from the record. The opcode cannot tell them apart.

```
CX program -> host opcode -> Command -> policy check -> Provider -> host
                                              |
                                  Recorder (optional) -> record file
```

### Types

The layer is two packages below the opcodes. `t0-cx-core-hostcommand`
holds the kinds, `Command`, `CommandResult`, their encoding and `Provider`,
and imports nothing of the module, so the vm and every core can import it.
`t2-cx-core-fileprovider` runs the file kinds on
`t0-cx-library-driver/t1-cx-core-sandbox`.

```go
// CommandKind numbers a command. Numbers follow the rules of opcode
// numbers: fixed for life, never reused, stored in records.
type CommandKind uint16

// Command is one action a program asks of its host. It has one fixed shape
// for every kind, so an opcode fills a Command the program keeps and the vm
// allocates nothing.
type Command struct {
	CommandKind     CommandKind
	CommandResource int64    // library resource handle, 0 when none
	CommandIntegers [4]int64 // flags, sizes, ports, timeouts, coordinates
	CommandBytes    []byte   // path, payload, script, host name
}

// CommandResult is what the provider answers.
type CommandResult struct {
	CommandResultCode     int32    // 0 or the error code of the kind
	CommandResultResource int64
	CommandResultIntegers [4]int64
	CommandResultBytes    []byte
}

// Provider runs commands against one host.
type Provider interface {
	ProviderName() string
	// ProviderCommandClass is the class of section 4 a kind has on this
	// provider, which a recorder needs: a file kind is host state on the
	// os backing and pure on the ram disk.
	ProviderCommandClass(kind CommandKind) CommandClass
	// ProviderCommandRun sets every field of result. CommandResultBytes
	// may point into the provider until its next command.
	ProviderCommandRun(command *Command, result *CommandResult)
}
```

Each kind has a constructor that names its fields, such as
`CommandFileOpenMake(path []byte, mode int64)`, and a row in
`CommandKindTable` with its name, its class (section 4), its policy scope
(section 3) and the library operation it belongs to. The provider is a field
of the program, `CXProgram.ProgramHostProvider`, set by the host before the
run like `ProgramFileSystem`. When it is nil, `CXProgram.ProgramHostProviderOf`
gives the file provider over `ProgramFileSystem`, so a host that only sets
the file system, such as the Android playground, keeps working. That nil
check is in the library call, not in the vm loop, so the hot path gains no
conditional (D149). Recording is a wrapping provider chosen at
load, as the output mode is (D142).

### Command kinds

The kinds are numbered by group in blocks of 100, file from 101, net from
201, program from 301, shell 401, terminal from 501, graphics from 601,
input 701, clock from 801, random 901 and environment 1001, in the order of
this table. `CommandKindTable` of `t0-cx-core-hostcommand` holds the
numbers, which are stored in records and never change. Names go from the
general to the specific so related kinds sort together. The process kinds
are named `Program*`, because the naming check refuses the word process.

| group | kinds |
|---|---|
| file | `FileOpen`, `FileClose`, `FileRead`, `FileWrite`, `FileSeek`, `FileSync`, `FileRemove`, `DirectoryTreeCreate`, `DirectoryTreeRemove`, `DirectoryEntriesRead`, `WorkingDirectoryRead` |
| net | `NetUpdate` (result: the batch), `NetTCPListen`, `NetTCPDial`, `NetUDPListen`, `NetUDPDial`, `NetWrite`, `NetUDPWriteTo`, `NetClose`, `NetTimeoutSet`, `NetUDPPeerResolve` |
| program | `ProgramStart`, `ProgramStatus`, `ProgramKill`, `ProgramWait`, `ProgramOutputRead` |
| shell | `ShellRun` |
| terminal | `TerminalArgumentRead`, `TerminalInputLineRead`, `TerminalOutputWrite`, `TerminalSizeGet`, `TerminalRawSet`, `TerminalKeyRead`, `TerminalControlWrite` |
| graphics | `GraphicsWindowOpen`, `GraphicsWindowClose`, `GraphicsFrameBegin`, `GraphicsDraw`, `GraphicsFramePresent` |
| input | `InputPoll` (result: the events since the last poll) |
| clock | `ClockNow`, `ClockSleep` |
| random | `RandomSeedRead` |
| environment | `EnvironmentVariableRead` |

A file read is one command per call of `os.Read*`, not per byte. A net send
stays a queue inside the batch runtime and the queue is handed over at
`NetUpdate`, as today, so the batch design of #508 is the model the others
follow. `InputPoll` does for keys, mouse and window events what `NetUpdate`
does for sockets. Events pile up in the provider and the program takes them
as one fixed batch. That replaces the glfw callbacks, which run at times the
program does not choose.

### Encoding

A command and a result have one stable byte encoding. A command is the
kind as little endian `u16`, the resource as little endian `i64`, one byte
counting the integers up to the last nonzero one, those integers as zigzag
varints, and the bytes with a uvarint length. A result is the code as a
zigzag varint and then the same four parts. A decoder accepts only this one
encoding, so a varint longer than its value needs or a count that ends in
a zero integer is refused. The encoding is what the record
holds, what a remote provider sends, and what the C runtime of the LLVM
target reads, so it must stay simple enough to write in C (see
`t3-cx-compiler-llvm/runtime.c.txt`, which already reads the net record).

### File commands (T55b)

The file opcodes of `t5-cx-library-fileopcodes` and the three file opcodes
of the vm build a file command, hand it to the provider and read the result.
What a program sees did not change: the execution records, the cxshell
determinism hashes and `TestIntegrationFileSystemBackingsDeterministic` are the same.
The opcode cleans the program path with `sandbox.PathClean` first, so a
refused path issues no command and the command holds the cleaned path. The
provider checks the path again, so it never trusts the bytes it gets.
`CommandResultCode` is 0 or a `sandbox.FileErrorCode`, with 1008
`FileErrorCodeResourceNotOpen`, 1009 `FileErrorCodeCommandInvalid` and 1010
`FileErrorCodeEndOfFile` added for commands.

| kind | command | result |
|---|---|---|
| `FileOpen` | path, integer 0 the mode: 1 read, 2 create or empty, 3 read and write keeping the content | resource, the file handle |
| `FileClose` | resource | code |
| `FileRead` | resource and integer 0 the count, read exactly as `binary.Read` did, into `CommandTarget` when that has room for exactly the count, a field that is not encoded; or the path and no resource, the whole file as `os.ReadAllText` | bytes, integer 0 the count read |
| `FileWrite` | resource, the bytes | integer 0 the count written |
| `FileSeek` | resource, integer 0 the offset, integer 1 the `io.Seek*` whence | integer 0 the new offset |
| `FileSync` | resource | code |
| `FileRemove`, `DirectoryTreeCreate`, `DirectoryTreeRemove` | path | code |
| `DirectoryEntriesRead` | path | bytes, the sorted names one per line, a directory with `/` |
| `WorkingDirectoryRead` | nothing | bytes, empty on the ram disk |

The modes are fixed numbers because the `os.O_*` flags differ between
hosts. A typed read or write such as `os.ReadI32` is one `FileRead` or
`FileWrite` of its little endian bytes, and `os.ReadStr` and `os.WriteStr`
are two, the length and then the bytes, as the two `binary` calls were.
`fileprovider.FileSystemProvider` runs every kind on any backing. Its name
is `host` on `os`, `memory` on the ram disk, `localstorage` under js/wasm
and `none` without a backing, and its file kinds are pure on `memory` and
`none` and host state otherwise. The open files and the file log switch are
`CXProgram.ProgramFiles`, by handle, which the old loop, the vm and an image
the program runs share. `cx.ProgramRun` runs programs that use the file
library at the same time. Each opens its first file as handle 0, reaches only
its own handles and sandbox, and has its files closed when it ends or is
stopped. A command allocates nothing once the provider's buffers have
grown: a typed read or write used to allocate twice in `binary`. Three file
operations stay outside the layer: `os.StartProfile` and `os.StopProfile`,
whose file pprof writes, the texture loads of the graphics library (T55k),
and cxshell, which uses the backing directly until T55j.

## 3. Capabilities and policy

### The manifest

A policy names the commands a program may issue, the scope of each, and the
resource limits. It is a text sections file, as the chain spec and the
execution records are.

```
# CX policy, see docs/Sandbox.md
[policy] key value
format 1
profile test

[allow] group scope
file backing=memory root=work
terminal
shell
clock virtual start=1764633600

[limits] key value
steps 100000000
heap_max 67108864
handles 64
output_bytes 16777216
record_bytes 268435456
wall_milliseconds 60000
```

Anything the policy does not name is refused. A scope narrows a group, such
as `net host=127.0.0.1 port=8000-8100`, `process command=go,git` or
`file backing=os root=. readonly`.

### How it maps onto what exists

The policy compiles into the same `ProgramLibrariesEnabled` and
`OpcodeSet` that `--enable` fills today, so the load-time refusal of D119
stays the main gate and costs nothing at run time. Scopes that depend on an
argument, such as a host name or a path, are checked by the policy step in
front of the provider, which runs only on host commands. `--enable` and
`--disable` remain, and apply after the policy as they apply after the
defaults now. Build tags keep deciding what is linked. A policy that allows
a group the binary did not link is refused at load with the missing tag
named, such as `cxcorelibrarynet` or `cxfx`.

### Profiles

| profile | file | net | process | shell | terminal | graphics and input | clock | random |
|---|---|---|---|---|---|---|---|---|
| `chain` | none | none | none | none | none | none | none | ChaCha8 from the previous state hash |
| `test` | `memory` | replay or vnet loopback | CX processes only | yes | args and stdin from the record | headless | virtual, fixed start | ChaCha8 from the policy seed |
| `desktop` | `os` at `--sandbox` | yes | CX and host processes | yes | yes | cxfx | wall | host entropy, written to the record |

`chain` is what chain mode does today, written as a policy. Today's default
for `cx program.cx` is `desktop` with every library but `terminal` off, so
nothing changes for existing command lines.

## 4. Determinism and replay

### Classes

Every kind has one class in `CommandKindTable`.

| class | meaning | recorded | kinds |
|---|---|---|---|
| pure | result follows from earlier commands of the run | no, only its hash for divergence checks | file kinds on `memory`, `ShellRun` on `memory`, clock kinds in `virtual` mode, `RandomSeedRead` with a policy seed |
| host state | result follows from host state at the start | yes | file kinds on `os` and `localstorage` |
| external | result comes from outside the run | yes | `NetUpdate`, process kinds, `TerminalInputLineRead`, `TerminalKeyRead`, `TerminalSizeGet`, `InputPoll`, clock kinds in `wall` mode, `EnvironmentVariableRead`, `RandomSeedRead` from entropy |
| output | has no result the program reads | its hash only | `TerminalOutputWrite`, `NetWrite`, `GraphicsDraw`, `GraphicsFramePresent` |

### The record

Removed, #753. The host command record, a hash chained and optionally signed
file that started with `CXRECORD`, its package `t1-cx-runtime-hostrecord`, the
replay provider built on it and `cx record print` are deleted. Nothing
produced a record, only tests wrote one.

### The recorder seam (for T55c)

T55c needs no change to an opcode. A recorder is a `hostcommand.Provider`
that wraps another, and the host installs it before the run:

```go
inner := prgrm.ProgramHostProviderOf() // the file provider over ProgramFileSystem
prgrm.ProgramHostProvider = recorder   // wraps inner
```

`ExecutorVmRunMachine` copies `ProgramHostProviderOf()` into
`vm.Machine.MachineHostProvider`, so the old loop and the vm both reach the
recorder. In `ProviderCommandRun` the recorder runs `inner` and asks
`inner.ProviderCommandClass(command.CommandKind)` for the class, and then
appends the entry, as the removed record writer did (#753), of
`(prgrm.ProgramStepCount, class, command, result)`. It must write
the entry before it returns, because `CommandResultBytes` may point into
the inner provider until the next command, and `CommandBytes` into program
memory. A replay provider
answers each command from the next entry, resource numbers included, so
the opcodes never touch `filetable` or a backing on replay. For a pure
entry it runs the command on a fresh `FileSystemProvider` over
`sandbox.FileSystemMemoryMake()` and compares the result hash.
`TestFunctionalFileSyncVm` in `t8-cx-command-cx` shows the vm file opcodes
answering from the backing the run chose.

### The trace provider (T57)

`t1-cx-core-hosttrace` uses the same seam to show a run to a person
rather than replay it. `hosttrace.TraceProviderMake(inner, sink)` wraps the
provider of the run and hands every command, its result and its time to a
`TraceSink`. For a file the run creates or writes it reads the content
before the open and after the close, so a viewer can show the change. The
osproc library hands each `osproc.Run` and `osproc.RunOutputSplit` to the
same sink through `CXProgram.ProgramOsprocTraceSink`, so each program
of the process traces to its own sink.

`cx --trace=FILE` installs both and appends the text form of
`hosttrace.TraceTextHeader` to FILE, one line per entry, fields separated
by tabs and escaped as in the agent tapes. Without the flag nothing is
wrapped and the sink stays nil, so an untraced run does no trace work
(requirement 14). The trace holds typed records, not JSON; the NDJSON form
the agent viewer reads is made on the host side, in skycoin-cx-agents.

### The net replay record and the chain log

The net record becomes a special case. A `NetUpdate` entry holds the batch,
which is exactly one `u` line and its `e` lines today. The recommendation
(question 3) is to replace the `.netreplay` format with the execution
record, convert the committed net records once, and rename `--net-record`
and `--net-replay` to `--record` and `--replay`. The difference from D82 is
that sends are now compared by hash.

The chain log stays a separate layer above the record. A chain entry is a
call, signed by the publisher, and a chain program issues no recorded
command, since the chain profile allows only pure ones. If question 4 allows
a per-call ram disk, the chain entry adds the head hash of the call's record
so a node checks the call's file effects too.

The execution records harness of `t8-cx-command-cx` keeps its tuple. The
record joins the input hash where the net record is now (D53).

## 5. Providers

| provider | runs commands on | notes |
|---|---|---|
| `host` | the OS of cx | the `os` backing, `networkbatch`, osproc, the terminal of the process, cxfx |
| `memory` | nothing outside the process | the ram disk, a virtual clock, vnet-style loopback, headless graphics, a scripted input queue |
| `browser` | a js/wasm page | `localstorage`, `vnet` or a WebSocket relay, xterm, a canvas, DOM events |
| `remote` | another executor over skywire or dmsg | sends each encoded command as one message and waits for the result |
| `recorder` | another provider | appends to the record |
| `replay` | a record | touches no host |

A provider set is chosen per group, so a run can take files from `memory`,
the network from `host` and input from `replay`. The `remote` provider lets
a phone or a browser run a program whose files or processes live on a visor
it reaches over dmsg. The skywire visor serves the commands that its policy
allows, over the existing dmsg client.

### cxshell and the MCP tool layer

cxshell becomes a client of the same layer. Its websh `backingfs` sits on a
`sandbox.FileSystem` adapter that issues file commands to the run's
provider, and its `date` and `sleep` use `ClockNow` and `ClockSleep`. A
`ShellRun` command then expands into the file commands it caused, recorded
with the `ShellRun` sequence number as their parent.

The MCP tool server of T49 (D187) maps each tool call to commands.
`read_file`, `write_file` and `list_directory` are file commands, `shell` is
`ShellRun`, and `run_cx` is `ProgramStart` of a CX program. The tool log of
an agent session is then a record, which can be replayed against the same
model tape.

## 6. Processes

A sandbox process is a CX program run by the same executor, with its own
`CXProgram`, heap, stack, step budget and handle table. `ProgramStart` names
a program image or source on the run's file system and its arguments, and
returns a process handle. `ProgramStatus` returns running, exit code and
steps used. `ProgramKill` stops it at its next step. `ProgramOutputRead`
reads its stdout from a bounded buffer. The executor runs processes in turn,
a fixed quantum of steps each, in handle order, so the interleaving is the
same on every host and needs no recording. Process start and output are
pure.

Host processes stay in `osproc`, which in this design is the `host`
provider of the process kinds with `ProgramStart` scoped by a command
allowlist. They are external and recorded. Only the `desktop` profile allows
them, because a host process is not confined by anything in cx.

Limits are per process and in the policy: `steps`, `heap_max`, `handles`,
`output_bytes`, `wall_milliseconds` and the process count. A process that
passes a limit ends with the runtime error of that limit, such as
`CX_RUNTIME_STEP_LIMIT`.

Running several programs in one executor needs the package-level state of
the old loop to move into `CXProgram`. Today `cxfxState` and
`ast.NativeFunctionHost` are package
globals. Task T55h lists them.

## 7. Graphics and input

Graphics commands are a small set a program issues per frame:
`GraphicsWindowOpen` with a size, `GraphicsFrameBegin`, `GraphicsDraw` with
a draw list in a program-owned buffer (rectangles, glyph runs, images by
handle), and `GraphicsFramePresent`. A draw is output, recorded as a hash,
so a replay can check frames without a screen. `InputPoll` returns the key,
mouse, focus and resize events since the last poll as one batch, and that
batch is recorded.

The `host` provider draws with cxfx, the `browser` provider with a canvas,
and the `memory` provider with a software rasterizer, which is the headless
renderer of cxterm (D184). The existing `sys/gl` and `sys/glfw` opcodes stay
a desktop-only library behind `cxfx`, outside the command layer, unless
question 8 decides otherwise.

## 8. Security

- Path escape. Every file command passes `sandbox.PathClean` before the
  provider sees it, and the `os` backing resolves names in an `os.Root`, so
  `..`, absolute paths and symlinks out are refused (`TestFunctionalSandboxEscape`).
  Under TinyGo the check is in Go and has a race between the check and the
  open (D130), so the `os` backing under TinyGo must be marked as weaker or
  refused in the `test` profile.
- Resource exhaustion. Steps, heap, handles, output, record size and wall
  time are policy limits. The ram disk has no size cap today and needs
  `file_bytes`. The net runtime is already fixed in size (D83).
- Host processes. A host process escapes every check, so only `desktop`
  allows `osproc` and only for the commands the scope names.
- Side channels. The wall clock, the terminal size, environment variables
  and file metadata reveal the host. The clock and environment are commands
  the policy can deny, `FileSystemEntry` already hides metadata, and
  `FileSystemName` reaches only the file log. Step counts and timing of
  `NetUpdate` remain observable to a peer, which the design does not hide.
- Records. A record holds everything the program read, so it can hold
  secrets. It is written only where the policy names, and it never holds
  host paths.
- Chain mode refuses every command of the host state and external classes,
  every output command, the clock, entropy, graphics, input and processes,
  plus floats (D194) and recursion, as today.

## 9. Open questions

Each question stands alone. The recommended option is built unless the lead
chooses another.

1. `HostCommandRepresentationDecision`. How is a command represented in Go?
   (a) One fixed-shape `hostcommand.Command` with a `CommandKind` number,
   integer slots and one byte slice, filled in place by the opcode. (b) One
   Go struct per kind behind an interface, such as `CommandFileOpen`. (c) No
   new type: the record holds the opcode number and its operands.
   Recommended (a), because the vm must not allocate and the C runtime of the
   LLVM target must read the same layout.
2. `HostCommandRecordEncodingDecision`. How is the record stored? (a) Binary,
   as in the removed record (#753). (b) Text
   sections like the net record and the chain log, payloads quoted. (c) Text
   sections, with large payloads such as frames stored by hash beside it.
   Recommended (a), because graphics and file payloads make text records
   large and the C runtime parses binary more simply.
3. `HostCommandNetReplayUnifyDecision`. What happens to `.netreplay`? (a) The
   execution record replaces it, the committed records are converted once,
   and `--net-record` and `--net-replay` become `--record` and `--replay`.
   (b) It stays, and the execution record refers to it by hash. (c) Both stay
   independent. Recommended (a), one record format and no second path to
   keep.
4. `HostCommandChainRecordDecision`. How does the record relate to the chain
   log? (a) The chain log stays above, and a chain call may use a ram disk
   that starts empty for each call, with the record head hash in the signed
   entry. (b) The chain log becomes a kind of record. (c) Chain mode issues
   no command at all, as today. Recommended (c) now and (a) when a chain
   program needs scratch files, since chains work waits on the lead (D189).
5. `HostCommandProcessModelDecision`. What is a sandbox process? (a) A CX
   program in the same executor, stepped round robin by a fixed step
   quantum, with `osproc` host processes allowed only in `desktop`. (b) A CX
   program in its own goroutine, with the interleaving recorded. (c) Only
   host processes through `osproc`, always recorded. Recommended (a),
   because the interleaving is then deterministic without a record.
6. `HostCommandClockDecision`. `sys/time` reads the wall clock and is
   ungated. (a) `time.UnixMilli`, `time.UnixNano` and `time.Sleep` become the
   `ClockNow` and `ClockSleep` commands, virtual in `test`, recorded in
   `desktop`. (b) `sys/time` stays as it is and a new gated clock library is
   added. (c) `sys/time` becomes a system library behind `--enable`.
   Recommended (a), because a program that reads the clock cannot replay
   otherwise.
7. `HostCommandRandomSeedDecision`. Without a seed the rand opcodes take the
   random numbers of the live host. (a) Every run seeds its host with
   ChaCha8, from the policy seed or from host entropy written to the record
   header. (b) Only the `test` profile seeds. (c) Leave it. Recommended (a),
   one code path and every run replays.
8. `HostCommandGraphicsDecision`. How does graphics enter the layer? (a) A
   small frame-based command set over cxfx, canvas and a software
   rasterizer, with the GL opcodes kept as a desktop-only library. (b) Every
   existing `sys/gl` and `sys/glfw` opcode becomes a command. (c) Only input
   is recorded and graphics stays outside. Recommended (a), since 72 GL
   commands are hard to provide in a browser or headless.
9. `HostCommandPolicyLocationDecision`. Where does a policy live? (a) A
   `.cxpolicy` file named with `--policy`, which `cx build` stores in the
   image as it stores the operation set. (b) A declaration in the CX source.
   (c) Flags only. Recommended (a), the program text stays free of host
   concerns.
10. `HostCommandRecordSigningDecision`. What is signed? (a) Every entry is
    hash chained, and only the head is signed, at the end and at
    checkpoints. (b) Every entry is signed, as in the chain log. (c) Nothing
    is signed. Recommended (a), one signature per run is enough to prove a
    record, and a chain call already signs its own entry.
11. `HostCommandRemoteTransportDecision`. How does the `remote` provider
    reach another executor? (a) A dmsg stream through the Go dmsg client of
    skywire. (b) dmsg written in CX by skywire-cx. (c) HTTP or a WebSocket.
    Recommended (a) now, and (b) once skywire-cx carries streams.

## 10. Implementation tasks

Each task is one pull request with its acceptance test. The order is the
build order. The `make check` vm comparison must stay at 0 mismatches and the
vm at 0 allocations after every task.

- T55a, done. `t0-cx-core-hostcommand`: `CommandKind` table, `Command`,
  `CommandResult` and encoding. The record writer and reader with the hash chain were
  moved to `t1-cx-runtime-hostrecord` in T55b and deleted in #753.
  Accepted when encode and decode round trip for every kind.
- T55b, done. The provider interface and the `host` and `memory` providers for file
  kinds, with every file opcode going through `ProgramHostProvider` over the
  T31 backings. Accepted when the execution records and
  `TestIntegrationFileSystemBackingsDeterministic` are unchanged and the vm still allocates 0.
- T55c The `recorder` and `replay` providers and `cx --record` and
  `--replay`. Accepted when a file program on the `os` backing replays with
  no backing at all and gives the same stdout, and a changed program stops
  with a divergence error naming the entry.
- T55d The policy file, the `chain`, `test` and `desktop` profiles, and
  `--policy` and `--profile`, compiled into `OpcodeSet`. Accepted when the
  chain tests pass with the `chain` profile in place of `modeLibrariesClear`,
  and a policy naming an unlinked group is refused with the tag named.
- T55e Clock and random through commands (questions 6 and 7). Accepted when
  a program printing `time.UnixMilli` and `i32.rand` gives the same output
  twice under `test` and under replay of a `desktop` run.
- T55f Net on commands: `NetUpdate` as a command, the committed
  `.netreplay` files converted, the old flags renamed (question 3). Accepted
  when the net execution records give the same output and a changed send is
  caught.
- T55g Terminal and input kinds, args, stdin and keys recorded. Accepted
  when a raw-key program replays from its record.
- T55h Package-level state of the old loop moved into `CXProgram`
  (`cxfxState`, the terminal screen, `NativeFunctionHost`), so two programs
  run in one executor. Accepted when two programs run interleaved give the
  outputs they give alone.
- T55i Sandbox processes, the process kinds and the step quantum scheduler,
  and `osproc` as the `host` provider of them. Accepted when a parent starts,
  polls and kills a child CX program with the same output on native and
  cx.wasm, and a policy without `process` refuses it at load.
- T55j cxshell on commands, its file system adapter and clock. Accepted when
  `TestFunctionalDeterministicBackings` of cxshell keeps its hashes and a `ShellRun` replays from
  the record.
- T55k Graphics and input commands, the headless `memory` provider and the
  cxfx provider (question 8). Accepted when a headless run gives the same
  frame hashes as a recorded cxfx run of the same program.
- T55l The MCP tool server of T49 on commands. Accepted when an agent session
  is replayed from its tape and record with no host access.
- T55m The `browser` provider for js/wasm. Accepted when the same record
  replays under Node and in the playground page.
- T55n The `remote` provider over dmsg (question 11). Accepted when a
  program on one machine reads files of a second through its policy, and
  the record replays without either.
- T55o The record in the C runtime of the LLVM target and in the vm.
  Accepted when the native and vm forms replay the records of T55c and T55f.
