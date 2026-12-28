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
