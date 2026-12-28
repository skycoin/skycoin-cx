# Garbage collector

## Purpose

The interpreter and the IR base must not depend on the garbage collector.
The collector runs as a tick of the main loop and sees only a root table and
the heap. This document lists every place that reaches it, shows how the
packages depend on each other, and describes the tick and its interface.
Each reach carries a two line `GCREACH:` comment in the code, and `make
check-gcreach` fails when a new one appears without it. See #485.

## The collector

The heap is the part of `CXProgram.Memory` after the stack and the data
segment, described by `CXProgram.Heap` (`HeapSegmentStruct` in
t3-cx-core-ast/cx-program-object-access.go). Objects are allocated by bumping `Heap.Pointer`.

`gc.GarbageCollectorCollect` in t2-cx-core-gc is a mark and compact
collector. It marks every object reachable from the roots, gives each live
object a new address, rewrites the references it recorded while marking, and
slides the objects down. It imports t0-cx-core-valuetypes and t1-cx-core-opcodetable only.

### Interface

```go
func GarbageCollectorCollect(memory []byte, heapStartsAt types.Pointer,
	heapPointer types.Pointer, roots *RootTable, state *State) types.Pointer
```

- `memory` and the heap bounds `heapStartsAt` to `heapStartsAt+heapPointer`.
- `roots`, a `RootTable`: the global roots, each a `Root` with an address
  and a `Type`, the live frames, each a `RootFrame` with its frame
  pointer and the roots of its function, and the stack size.
- `state`, the collector's scratch memory. `StatePrepare` allocates it
  once for the heap cap, and a collection allocates nothing, see "The heap
  cap" below.

It returns the new heap pointer. A `Type` says where a value holds
pointers, slices and strs. A nil `*Type` holds none, so values without
references cost nothing to walk.

The collector sees no CX IR, no `CXProgram`, no call stack and no opcode.
t3-cx-core-ast builds the root table: `gcGlobalRoots` and `gcFrameRoots` in
t3-cx-core-ast/garbage-collector-type-cache.go turn the globals and each function's `ListOfSlots` and
`ListOfPointers` into `Root`s, cached in `Heap.Types`.
`GarbageCollectorPrepare` builds them for the globals and every function
before the run. `make
check-gcreach` fails when any package but t3-cx-core-ast imports t2-cx-core-gc.

### The tick

The allocator never collects. `SequenceAllocate` bumps the heap pointer, adds the
bytes to `Heap.Pressure`, and grows the heap when a request does not fit,
leaving `MIN_HEAP_FREE_RATIO` of it free. Past the heap cap it panics with
`RuntimeOutOfMemory`, the runtime error `CX_RUNTIME_HEAP_EXHAUSTED_ERROR`.

The old loop ticks after every step, one expression, in `runLoop` and
`sysInitRun` (t4-cx-runtime-interpreter/program-run.go). Between two steps every root is in a
global or a frame slot, so no Go code holds a heap address.

- `GarbageCollectorCheck` (t3-cx-core-ast/garbage-collector-trigger.go) reports `Heap.Pressure >
  Heap.PressureLimit`, two loads and a compare.
- `GarbageCollectorTrigger` builds the root table from the globals and the
  live frames, runs the collector, resizes the heap to keep between
  `MIN_HEAP_FREE_RATIO` and `MAX_HEAP_FREE_RATIO` of it free, and sets
  `PressureLimit` to the free heap, but to no more than half of what is left
  below the heap cap.

So the collection runs once the program has allocated what was free after
the last one, which is when the inline collector ran before, moved to the end
of the step. Near the cap the limit is lower, so the collection runs before
the heap is full instead of the next allocation failing. A heap whose live
data stays well under the cap collects as before. `-heap-initial 0`
still collects after every step that
allocates while the heap is small, so the `test-gc*.cx` programs stress it as
before.

The loop that `Callback` runs inside a native opcode does not tick, so no
object moves under an opcode in progress. `Heap.Pinned` is gone, as nothing
collects inside `StrAllocateAt`.

The trade-off is a single step that needs more than the room left below
the heap cap. The inline collector could free garbage for it in the middle
of the step. The tick collects only between steps, so such a step is a heap
exhausted error.

### The heap cap

The heap has a fixed cap, `Heap.Max` (D42). It is `MAX_HEAP_SIZE`, 64M,
unless `-heap-max` sets another, and `cx build` stores it in the built
program. `RunPrepare` calls `EnsureMinimumHeapSize`, which allocates once,
before the run:

- `prgrm.Memory` with the capacity of the stack, the data and the cap.
  `MemoryResize` grows the heap by reslicing into it and zeroing the new
  bytes, and shrinks it by reslicing.
- the root table: the roots of the globals and of every function, and
  `RootTableFrames` for a full call stack.
- the scratch, `State`, by `StatePrepare`.

An embedding program that loads programs one after another calls
`ast.ProgramMemoryRelease` on a program it is done with. Its memory and
scratch go to a reserve that the next `EnsureMinimumHeapSize` takes, so the
process allocates them once instead of once per load (D106). The reserve is
not cleared. The heap clears the bytes it grows into, and a collection leaves
the bitmaps clear, so only scratch from a collection that did not finish is
dropped. The REPL, the t8-cx-command-cx tests and the playground release each
program before the next.

| Scratch | Size | Use |
| --- | --- | --- |
| `StateStarts` | a bit per byte of the heap cap, cap/8 bytes | where each object starts, for the object a pointer points into. It replaces the sorted list of object addresses |
| `StateSlots` and `StateSlotWords` | a bit per byte of memory, and a bit per word of that | the references the mark read. Its set bits are the references to update, in address order, so the sort of the old list is gone |
| `StateWork` | cap/1024 entries, at least 256 | objects to walk. The type to walk an object with is in its forwarding address field until the mark ends, which replaces the map of followed pointers |
| `StateViews` | memory/512 entries, at least 256 | pointers into an object, as `&s[1]`, and pointers to an object already queued with another type |

For the default cap of 64M the scratch is about 19 MB of Go memory. Pages
the collection does not touch are not committed on Linux, macOS and Windows.

The mark follows a reference only the first time it reads its slot. CX gives
a memory location one type, so the first read queued everything the
reference leads to, and the slot bitmap ends the walk of a cycle. An object
that does not fit a full `StateWork` is left marked pending, and the mark
scans the heap for pending objects once the queues are empty, so a deep list
needs no more scratch. More pointers into objects than `StateViews` holds
at once grow it, the one Go allocation a collection can make, VMALLOC-011 and
decision D97.

An allocation past the cap is the runtime error
`CX_RUNTIME_HEAP_EXHAUSTED_ERROR` with the message `out of memory: 80017
bytes requested with 4 taken do not fit the heap cap of 65536 bytes, raise it
with -heap-max`. Taken is the heap pointer, garbage included, since the
collector runs only between steps.

### The vm

The vm (t3-cx-runtime-vm) has the heap of the old loop at the same
addresses, for `append`, slice indexes and escaped locals (see "Heap" in
[IR.md](IR.md#heap)). machine-heap-allocate.go repeats `SequenceAllocate`, `MemoryResize`,
the pressure limit and the resize after a collection on the machine fields
`MachineHeapPointer`, `MachineHeapSize`, `MachineHeapPressure` and
`MachineHeapPressureLimit`.

- Its tick is `OpcodeHeapCollect`, which the lowering puts after every
  expression that allocates. The pressure only grows at an allocation, so
  it collects after the same expressions as the tick of the old loop after
  every step. Code that allocates nothing has no tick.
- The collection is a `vm.HeapCollector`, which t6-cx-command-programrun gives
  the machine. `ast.GarbageCollectorVmCollect` builds the root table from
  the globals and the frames of the machine, `MachineFrames[:MachineDepth]`
  and the current function, with the roots `gcFrameRoots` gives the old
  loop, and runs `gc.GarbageCollectorCollect` on the machine memory. vm
  imports neither t3-cx-core-ast nor t2-cx-core-gc.
- `ast.GarbageCollectorRootsPrepare` builds the roots and the collector
  scratch before the run, as `GarbageCollectorPrepare` does for the old
  loop, so a collection allocates nothing.
- A machine without a collector, a nested image of sys/cxir, never
  collects, and its heap grows to the cap. An image file holds no roots, so
  `cx build --target=image` refuses a program with a heap.

## Which packages are GC free

| Package | Imports t3-cx-core-ast | Reaches the GC |
| --- | --- | --- |
| t2-cx-runtime-ir, the IR base | no | no |
| t3-cx-runtime-vm, the vm executor | no | allocation and the tick of its own heap. The collection is the vm.HeapCollector of the host |
| t2-cx-core-gc, the collector | no | it is the collector |
| t4-cx-compiler-lower | yes | no. It reads the program and emits the heap opcodes |
| t4-cx-runtime-interpreter, the old loop | yes | the tick, and allocation through its opcodes |
| t4-cx-runtime-opcodes | yes | allocation, in 17 of its 22 files |
| t5-cx-library-core, the opcode switch | yes | no. It hands the operands to the handlers |
| t6-cx-command-programrun, the executor | yes | through the old loop, and the collector it gives vm |

`make check-gcreach` fails when t2-cx-runtime-ir or t3-cx-runtime-vm imports
t3-cx-core-ast or t2-cx-core-gc.

## Reach list

Lines are as of this document. Regenerate them with `./check-gcreach.sh -l`.

### The tick and the collector

- t4-cx-runtime-interpreter/program-run.go:46 to :47 the tick in `runLoop`, :78 to :79 in
  `sysInitRun`
- t3-cx-core-ast/garbage-collector-trigger.go:14 `GarbageCollectorCheck`, :26 and :29
  `GarbageCollectorPrepare` building the roots before the run, :50 to :63
  `GarbageCollectorTrigger` building the root table and calling the
  collector, :78 and :85 the heap resize after it

### Imports of t3-cx-core-ast by the interpreter and the IR base

- t4-cx-compiler-lower/lower-program.go:20, lower-printf.go:12. Reads only
- t4-cx-runtime-interpreter/program-run.go:11, callback-run.go:9
- t5-cx-library-core/library-opcode-register.go, t6-cx-command-programrun/executor-run.go
- t4-cx-runtime-opcodes, allocating: op_aff.go:11, f32-opcodes.go:10, f64-opcodes.go:10,
  format-print-opcodes.go:11, i8-opcodes.go:9, i16-opcodes.go:9, i32-opcodes.go:9, i64-opcodes.go:9,
  serialize-opcodes.go:8, slice-opcodes.go:8, stdin-read-output-flush.go:10, str-opcodes.go:12,
  assert-panic-opcodes.go:10, ui8-opcodes.go:10, ui16-opcodes.go:10, ui32-opcodes.go:9, ui64-opcodes.go:9
- t4-cx-runtime-opcodes, not allocating: bool-opcodes.go:8, format-buffer.go:8, control-flow-opcodes.go:7,
  opcodes.go:11, opcodes_init.go:8

### Allocation, which adds to the pressure

- t3-cx-core-ast/program-memory-allocate.go `EnsureMinimumHeapSize` starts the pressure, :93
  to :94 `memoryReserveTake` and :120 to :127 `ProgramMemoryRelease` hand
  the collector scratch between programs, :176 to :179 `SequenceAllocate` grows
  the heap and adds to it, :196 `StrAllocate`, :208 `StrAllocateAt`, :218
  `StrBytesAllocateAt`
- t3-cx-core-ast/cx-value-access.go:219 `CXValue.StrSet`, used by the system library
  opcodes, :227 `StrBytesSet` and :235 `StrConcatSet`, the path of every
  other opcode that writes a str
- t3-cx-core-ast/memory-escape-offset.go:57 `EscapedAllocate`, and its caller
  t3-cx-core-ast/cx-call-step-run.go:96 in `stepDeclarationRun`
- t3-cx-core-ast/memory-slice-access.go:104 `SliceResizeEx`, :152 `SliceResize`, :271
  `SliceWrite`
- t4-cx-runtime-interpreter/program-run.go:97 `osArgsWrite`
- t4-cx-runtime-opcodes/op_aff.go, 27 lines in `queryParam`, `QueryExpressions`,
  `getSignatureSlice`, `queryStructsInPackage`, `QueryFunction`,
  `QueryCaller`, `QueryProgram` and `OpAffQuery`
- t4-cx-runtime-opcodes/serialize-opcodes.go:24 `OpSerialize`
- t4-cx-runtime-opcodes/str-opcodes.go:159 `OpStrBytesOfString`
- t4-cx-library-regexp/regexp-opcodes.go:32 `regexpCompile`
- t5-cx-library-graphics/event-queue.go:64, glfw-opcodes.go:237, openal-wav-load.go:47,
  opengl-opcodes.go:464

Through these, every opcode that writes a str or grows a slice allocates.
They are not marked one by one.

### GC root tables

- t3-cx-core-ast/cx-function_def.go:48 `ListOfPointers` and :57 `ListOfSlots`
- t4-cx-compiler-astbuild/garbage-collector-root-declare.go:31 adds to `ListOfSlots`, t4-cx-compiler-astbuild/function-declaration.go:1223
  to :1308 reads and adds to `ListOfPointers`
- t3-cx-core-ast/serialize-program.go:736 to :751 writes and :807 to :831 reads both tables

## Before and after

This section records how the collector was wired before #485 and how it is
wired now, so the change can be reviewed as one structure against another.

### Before

This part describes the structure that PR #488 documented, where the
allocator ran the collector itself.

- `SequenceAllocate` (t3-cx-core-ast/program-memory-allocate.go:65) called `MarkAndCompact`
  (t3-cx-core-ast/garbage_collector.go:14) at line 78 whenever a request did not fit
  in `Heap.Size`, and then grew or shrank the heap.
- Every opcode that allocated could therefore move every heap object while Go
  code in the middle of that opcode held addresses.
- `StrAllocateAt` (t3-cx-core-ast/program-memory-allocate.go:141) protected one such address by
  storing it in `Heap.Pinned` at line 142, and nothing else was protected.
- t0-cx-core-valuetypes held a function variable `Allocator` (t0-cx-core-valuetypes/type-definition-read.go:149), which
  t8-cx-command-cx/program-run.go:94 and t7-cx-command-core/core-run.go:27 set to `ast.SequenceAllocate`,
  so the lowest tier reached the collector through a hook.
- `MarkAndCompact` took the whole `*CXProgram`. It read the globals through
  `gcGlobalRoots` (t3-cx-core-ast/garbage-collector-type-cache.go:276), walked `CallStack` and each
  function's `ListOfSlots` and `ListOfPointers` (t3-cx-core-ast/cx-function_def.go:57
  and :48) through `gcFrameRoots` (t3-cx-core-ast/garbage-collector-type-cache.go:241), and kept its
  scratch memory in `HeapSegmentStruct` (t3-cx-core-ast/cx-program-object-access.go:31).
- The old loop (t4-cx-runtime-interpreter), t4-cx-runtime-opcodes, t5-cx-library-fileopcodes, t4-cx-library-regexp, t4-cx-library-netopcodes, t5-cx-library-graphics
  and t6-cx-command-programrun all reached the collector through allocation. The vm
  (t3-cx-runtime-vm) and the IR base (t2-cx-runtime-ir) did not.

```
t8-cx-command-cx, t7-cx-command-core ----- set types.Allocator = ast.SequenceAllocate
        |
t6-cx-command-programrun --> t5-cx-library-core
   |            \
   |             t4-cx-compiler-lower --> t2-cx-runtime-ir   (GC free)
   |                                           ^
   |             t3-cx-runtime-vm -------------+             (GC free)
   |
t4-cx-runtime-interpreter (old loop) --> t4-cx-runtime-opcodes, t5-*, t5-cx-library-graphics
   |                          |
   +--------------------------+--> t3-cx-core-ast
                                     SequenceAllocate --> MarkAndCompact(*CXProgram)
                                                        |
                                      gcGlobalRoots, gcFrameRoots, CallStack
                                      ListOfSlots, ListOfPointers
                                      Heap.Types, Heap.Pinned, Heap.Visited ...
t0-cx-core-valuetypes: Allocator hook --> SequenceAllocate (through the function variable)
```

### After

This part describes the structure of this change, where the main loop runs
the collector between steps.

- `SequenceAllocate` (t3-cx-core-ast/program-memory-allocate.go:74) never collects. It grows the heap at
  line 84 when a request does not fit, adds the bytes to `Heap.Pressure` at
  line 87, and panics with `HEAP_EXHAUSTED_ERROR` past `MAX_HEAP_SIZE`.
- `runLoop` (t4-cx-runtime-interpreter/program-run.go:27) calls `GarbageCollectorCheck` after
  every step at line 46, and `sysInitRun` (t4-cx-runtime-interpreter/program-run.go:56) does
  the same at line 78. The loop that `Callback` nests inside a native opcode
  does not tick, because `gcTick` at line 31 is false there.
- `GarbageCollectorCheck` (t3-cx-core-ast/garbage-collector-trigger.go:13) compares `Heap.Pressure` with
  `Heap.PressureLimit`, which costs two loads and a compare.
- `GarbageCollectorTrigger` (t3-cx-core-ast/garbage-collector-trigger.go:23) builds a `RootTable` from
  `gcGlobalRoots` (t3-cx-core-ast/garbage-collector-type-cache.go:232) and, for each live call, the call's
  `FramePointer` and `gcFrameRoots` (t3-cx-core-ast/garbage-collector-type-cache.go:197). It then calls the
  collector and resizes the heap with `heapFreeRatioKeep`
  (t3-cx-core-ast/garbage-collector-trigger.go:48).
- `GarbageCollectorCollect` (t2-cx-core-gc/garbage-collector.go:108) receives the memory,
  the heap bounds, the `RootTable` (t2-cx-core-gc/garbage-collector.go:68) and its own
  `State` (t2-cx-core-gc/garbage-collector.go:82). It imports only t0-cx-core-valuetypes and
  t1-cx-core-opcodetable and sees no CX IR, no `CXProgram` and no call stack.
- `Heap.Pinned`, the `types.Allocator` hook, `types.Write_obj`,
  `types.Write_str`, `types.AllocWrite_obj_data` and
  `types.AllocWrite_str_data` are removed. The unused `DisplaceReferences` is
  removed with the old collector file.
- Only t3-cx-core-ast may import t2-cx-core-gc. The old loop, t4-cx-runtime-opcodes, t5-cx-library-fileopcodes,
  t4-cx-library-regexp, t4-cx-library-netopcodes and t5-cx-library-graphics still allocate through t3-cx-core-ast, which adds to
  the pressure but never collects. The vm and the IR base still reach nothing,
  and `make check-gcreach` enforces both rules.

```
t8-cx-command-cx, t7-cx-command-core
        |
t6-cx-command-programrun --> t5-cx-library-core
   |            \
   |             t4-cx-compiler-lower --> t2-cx-runtime-ir   (GC free)
   |                                           ^
   |             t3-cx-runtime-vm -------------+             (GC free)
   |
t4-cx-runtime-interpreter: runLoop step, then GarbageCollectorCheck / GarbageCollectorTrigger
   |    \
   |     t4-cx-runtime-opcodes, t5-*, t5-cx-library-graphics: allocate, add to Heap.Pressure
   |          |
   +----------+--> t3-cx-core-ast: SequenceAllocate (grows, counts), garbage-collector-type-cache.go (root
                   table), garbage-collector-trigger.go (check, trigger, heap resize)
                      |
                      v  memory, heap bounds, RootTable, State
                 t2-cx-core-gc: GarbageCollectorCollect
                      |
                 t0-cx-core-valuetypes, t1-cx-core-opcodetable
```

### Measured cost of the tick

This part gives the cost of the change as measured on the base commit
64762a20 and on this branch.

- The operation counts of a `-tags cxopcount` build do not change. test-gc.cx
  runs 765405 operations, test-gc-nested.cx 562126, test-gc-slice-resize.cx
  2312 and a program with a non-empty `*init` frame 2367, on both builds.
- `TestFunctionalRunAllocs` reports the same Go allocations per run on both builds, for
  example 7 for count, 6 for fib and 202756 for test-gc.cx.
  `TestFunctionalRunVmAllocs` stays 0, because the vm code does not change.
- benchstat compared `BenchmarkRun` and `BenchmarkRunVm` over three builds per
  side that differ only in `-ldflags=-funcalign=32`, 64 and 128, five
  interleaved rounds each, pinned to one core. No benchmark changed
  significantly except `Run/test-gc.cx`, which ran 12.3% faster (p=0.037). The
  geomean of the three layouts moved by +4.4%, -4.9% and -19.5%, so code
  placement and the machine's load (average 20 to 35 during the runs) move the
  results more than the tick does.
- The Go bytes allocated per run of test-gc.cx rose from 14.9 MiB to
  28.2 MiB. The heap now grows before it is collected, so `prgrm.Memory` is
  reallocated to larger sizes.
- The first version of the tick ran test-gc.cx with `-heap-initial 0` in 18 to
  26 seconds instead of 0.7 to 2.2. `-heap-initial 0` sets `INIT_HEAP_SIZE` to
  0, so every collection shrank the heap with a copy of all of memory and the
  next allocation grew it with another. `MemoryResize` now shrinks by
  reslicing and copies only when that frees more than half of the array.
  After the fix test-gc.cx ran in 484 to 654 ms against 694 to 886 ms on
  base, and test-gc-nested.cx in 226 to 268 ms against 206 to 236 ms.

## Hazards removed

- An opcode that read an address and then allocated could see the object
  move under it. Nothing collects inside an opcode now.
- `types.Write_obj` and `types.AllocWrite_obj_data` wrote through the
  `memory` slice the caller passed before the allocation, so after a heap
  growth they wrote past the end of memory. `-heap-initial 0 test-regexp.cx`
  failed with `index out of range` and now runs. They are gone, with the
  `types.Allocator` hook they called. `regexp.Compile` and the two cxfx
  callers allocate through t3-cx-core-ast with the current `prgrm.Memory`.
- `Callback` no longer lets a collection run inside the native opcode that
  called it.

## Reference counting by type

Reference counting by type would increment the count of the object a value
of a GC type points to when it is stored and decrement the one it replaces.
Values whose `Type` is nil, atomic values and arrays of them, would cost
nothing. It is not implemented, and the choice is open.

| | Mark and compact tick | Reference counting by type |
| --- | --- | --- |
| Cost per store of a pointer, slice or str | none | an increment and a decrement, plus a check for 0, at every store into a frame slot, global, field or element of a GC type, and a decrement of every GC typed slot when a frame is popped |
| Cost per collection | proportional to the live objects and the references they hold | none, objects are freed when their count reaches 0 |
| Cycles | collected | leaked. `test-gc-nested.cx` builds a ring of pointers, so a tracing collector stays as a backup |
| Allocator | bump, because compaction keeps the heap contiguous | needs a free list or size classes, as freed objects leave holes |
| Object header | mark byte, forwarding address, size | a count as well |
| Pause | one collection per tick that passes the limit | none, but freeing a large structure frees it all at once |
| vm, zero allocation rule | no change to the hot loop | no Go allocation, but every move of a GC typed operand needs its own opcode with the count updates, in the loop whose timing moves with code placement (#470) |
| Freeing native resources | at the next collection | at once |

Counting by type keeps the collector out of every value that holds no
reference, which is most of what the benchmarks move. It adds work to every
store of one that does, and it still needs the tracing collector for cycles.
The tick costs nothing per store and two loads per step. A hybrid would count
references and keep the tick to collect cycles. The lead decides.

## The check

`make check-gcreach` runs [check-gcreach.sh](../check-gcreach.sh) as part of
`make check`. It fails when

- t2-cx-runtime-ir or t3-cx-runtime-vm imports t3-cx-core-ast or t2-cx-core-gc,
- a package other than t3-cx-core-ast imports t2-cx-core-gc, or
- a reach has no comment containing `GCREACH:` directly above it or in the
  doc comment of its function.

A reach is an import of t3-cx-core-ast in t4-cx-runtime-interpreter, t5-cx-library-core, t6-cx-command-programrun,
t4-cx-compiler-lower or t4-cx-runtime-opcodes, a call of `GarbageCollectorCheck`,
`GarbageCollectorTrigger`, `GarbageCollectorCollect`, `SequenceAllocate`,
`StrAllocate`, `StrAllocateAt`, `StrBytesAllocateAt`, `EscapedAllocate`, `SliceResizeEx`,
`MemoryResize`, `gcFrameRoots` or `gcGlobalRoots`, or a use of `ListOfSlots`,
`ListOfPointers` or `Heap.Pressure`, `PressureLimit`, `Types`, `Roots` and
`Collector`. The collector package and t3-cx-core-ast/garbage-collector-type-cache.go are not scanned.
