# The state of a run

A run is one CX program that runs, from its first instruction to its last.
A server can have many runs in one process, some of them at the same time.
Two runs must not share anything that changes.
[ObjectModel.md](ObjectModel.md) gives the rules for the program as the
compiler sees it. This page gives the same rules for the program as it runs.

## The four parts

* **One state struct.** `CxRunState` in `t2-cx-core-runstate` owns everything
  that a run makes. `CXProgram` holds it, and the old loop and the vm use the
  same one. No package variable holds state of a run.
* **One manager for each type of object.** `HashStateMng` owns every
  `HashState` of a run. Only its manager makes or releases an object.
* **An object struct.** `HashState` in `hash-state_def.go` holds data only.
* **A gid.** `HashStateGid` names one object. It holds the number of the type,
  the slot of the object and how often that slot was used before. A pointer to
  an object is not kept over a call. The gid is kept.

A gid that is too old, or that belongs to another type, finds nothing.
`HashStateGidFault` then gives an error that names the gid, the type and the
slot, such as `HashState gid 0x2400000100000000 is too old, slot 0 is at
generation 2`.

`t0-cx-tools-objmodelgen` writes the managers from the table
`objmodelgenRunObjects`, as it writes those of the compiler. A manager of a
run differs in two ways. It has a fixed number of slots, so a run cannot take
memory without end. A bad gid gives nil and no failed assert, because a CX
program can pass any number. Some opcodes give a program an `i32` and not a
gid. `HashStateGidOfIndex` turns that number into the gid of the live object.

## The state of a library

A package of the core cannot name a library, so `CxRunStateLibraries` has one
place for the state struct of each system library. The library makes its state
at first use. `CxRunStatePackages` is the same for a package without a library
number. `CxRunStateRelease` calls `LibraryStateRelease` of each one, which
releases its objects through its managers.

| State | Owner | Package |
| --- | --- | --- |
| hashes of the cipher library | `HashStateMng`, `HashTable` | `t1-cx-core-cipherstate`, `t4-cx-library-cipher` |
| processes of `osproc.RunStart` | `CommandRunMng` | `t1-cx-library-osprocstate` |
| where the net library reads from | `NetSource` | `t2-cx-core-runstate` |
| types that reflect, serialize and meta read | `ReflectTableRunState` | `t3-cx-core-ast` |
| images of the cxir library | `LibraryState` | `t4-cx-library-cxiropcodes` |
| compiled regular expressions | `CompiledMng`, `LibraryState` | `t4-cx-library-regexp` |
| Go objects that a program holds by number | `objectReferenceTable` | `t5-cx-library-gostd` |
| windows, events, fonts, pictures and callbacks | `RunState` | `t5-cx-library-graphics` |

The tables of the graphics library are not made by the generator yet. One text
buffer for the GL calls still belongs to the process.
The compiler library, the JavaScript library and the shell also have one state
for the process. No other such program runs before a program that calls one of
them ends.

## What a run does

`CxRunState.CxRunStateCodeRead` says what a run does now. It is one number with one
name, not a state and a reason, so two values cannot disagree. Both loops write
the same field. Any goroutine may read it while the program runs. A host of
`ProgramRun` gives a `ProgramRunStateReader` in its options. The program cannot
read the state, as it would differ from run to run.

| Number | Name | The run |
| --- | --- | --- |
| 0 | `not-started` | has not run its first instruction |
| 1 | `instructions-execute` | executes instructions, the normal case |
| 2 | `host-command-execute` | stands while a function of the host works for it |
| 3 | `heap-collect` | stands while the collector works |
| 4 | `image-compile` | stands while the compiler library works |
| 5 | `host-answer-wait` | waits for the network, a process or a promise |
| 6 | `time-wait` | waits until the clock reaches a time |
| 7 | `input-wait` | waits for a line of the input |
| 8 | `screen-frame-wait` | waits until the screen shows the picture |
| 9 | `output-room-wait` | waits until its caller has taken the full output buffer |
| 10 | `output-written-wait` | waits until its output is written |
| 12 | `turn-wait` | waits for the next `RunCompiled` with a number of steps, old loop only |
| 13 | `image-end-wait` | waits for an image that it runs with `sys/cxir` |
| 14 | `library-turn-wait` | waits for another run that uses a library with one state for the process |
| 17 | `test-failure-report` | waits until its caller has printed a failed test |
| 18 | `ended-return` | has ended, `main` returned |
| 19 | `ended-exit` | has ended with `os.Exit` |
| 20 | `ended-fault` | has ended with a runtime error |
| 21 | `ended-assert` | has ended with `panic`, `panicIf` or `panicIfNot` |
| 22 | `ended-stop-request` | was stopped by its host |
| 23 | `ended-limit` | reached a limit of its host, the steps of the old loop |
| 24 | `ended-replay-difference` | asked for something that its record does not hold |
| 25 | `ended-opcode-refused` | used an opcode that is not enabled or that its loop does not run |

A run in a state from 18 on never goes on. Three states are planned and have a
number, but no run enters them yet. They are `ring-room-wait` (11, commands
that overlap), `permission-answer-wait` (15, the host asks before a command)
and `continue-wait` (16, a pause).

The loop never writes the state for an instruction. It writes it when it starts,
when it stops and around a slow operation. A command that only reaches memory,
the clock, random numbers or a drawing call takes about 50 ns, and two
writes would add 7 ns. The run shows such a short command as
`host-command-execute` only after somebody asked. The first read asks, so only
that first read can miss a short command.

An image of `sys/cxir` runs inside the run that started it. The state says
`image-end-wait` for it, or what the image waits for.

### Counts

A profile counts how often a run entered each state and how long it stayed.
`cx --debug-profile N program.cx` prints one line for each state after the time
of the run:

```
run : 665ms
run instructions-execute : 103 times, 543.133ms
run host-command-execute : 100 times, 0.802ms
run host-answer-wait : 1 times, 103.962ms
```

A Go program sets `ProgramRunStateReaderCounted` and calls
`ProgramRunStateReaderCountRead`. The time comes from the clock of the host, read
at each change of the state. It never reaches the program, its record or its
replay. Two clock reads take about 65 ns, so with a profile a short command
takes about twice as long. Without a profile no clock is read.
The clock of Windows can move in steps of half a millisecond, so a short stay may
count as 0 ns there.

## The two asserts

An assert checks something that must be true. There are two, in
`t0-cx-core-assert`, and they share no code that chooses between them.

**`assert.RunInvariantTrue(run, condition, text)`** belongs to one run. `run`
is `CxIrState.CxIrStateRunInvariant` of its program. When the check fails, the
run ends with exit code 3 and an error that names the check. Its sockets,
files and library objects are released, and every other run goes on. The
failure is kept in `run`, and the code unwinds to `assert.RunInvariantCatch`
at the edge of the run.

**`assert.SharedInvariantTrue(condition, text)`** is for what all runs share
and no run can cause, such as a damaged opcode table. It ends the process. It
must never happen.

A check that a CX program or its input can make fail is always the first one.
`make check-assert` counts every use of the second one, with its reason, in
`assert-allowlist.txt`.

## The check

`make check-packagestate` looks for package variables with state in the core,
the runtime and the libraries. It fails on a new one. `package-state-allowlist.txt` lists
those that are left, and the list only gets shorter.
