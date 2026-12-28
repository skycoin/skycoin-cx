# The LLVM target

`cx build --target=llvm` compiles a program to LLVM IR and, with clang, to a
native executable. It compiles the image vm runs, so it takes exactly the
programs vm takes (decision D8), and a native run prints what vm prints.

```
./bin/cx build --target=llvm hello.cx               # hello.ll and hello
./bin/cx build --target=llvm hello.cx -o hello     # the same
./bin/cx build --target=llvm hello.cx -o hello.ll  # hello.ll alone
```

An output ending in `.ll` gets the IR alone, for reading, for `opt` and `llc`,
or for another target triple. Any other output also gets the IR beside it,
`.ll` in place of `.exe`, and the executable that clang compiles from it and
the C runtime (decision D9). `CX_CLANG` names the clang to run, `clang` on
the `PATH` by default. `--llvm-stats` prints how each scalar opcode of the
program was emitted. `--llvm-debug` adds DWARF debug information: a subprogram
per function, the source line of each instruction, and the name and type of
each variable kept in a register, from `ImageLocals`, so a debugger such as
gdb or lldb shows CX names.

Without a clang, or with `--llvm-linker=tinygo`, cx build links with
TinyGo instead, and `--llvm-tinygo-target=pico` cross compiles for a TinyGo
target, see [Microcontrollers.md](Microcontrollers.md#the-llvm-target-with-tinygo). TinyGo builds
with `-no-debug` unless `--llvm-debug` is given, since its DWARF made a wasip1
fib 1.34 MB instead of 74 KB and did not change the speed. `CX_TINYGO_FLAGS`
adds flags after it, so `CX_TINYGO_FLAGS=-no-debug=false` keeps the DWARF.

## What it compiles

`t3-cx-compiler-llvm` reads the `ir.Image` that `lower.Program` makes, see
[IR.md](IR.md#the-runtime-image), and its three side tables. It is pure Go
and links no LLVM.

* Each function of the image becomes an LLVM function that takes the frame
  pointer when it needs it, and its inputs, and returns its outputs. No
  function takes a call depth.
* Memory is one global, `cx_mem`, laid out as the vm memory: the stack, the
  data segment, then the scratch. The data segment starts as the image data.
* A frame variable of `ImageLocals` whose address is never taken becomes an
  alloca, which LLVM keeps in registers, named after the variable. A variable
  whose address is taken stays in `cx_mem` at its vm offset from the frame
  pointer, so every pointer keeps its vm value and the address checks of vm
  hold. A byte no variable covers whose address is taken keeps the whole
  frame in memory.
* A load of a literal of `ImageReadOnly` becomes a constant.
* A recursive function compiles like C, with no call depth and no stack
  check. See [Recursion and the stack](#recursion-and-the-stack) for the
  compile-time report and the optional stack guard.
* The stack in `cx_mem` is checked against `-stack-size` before a call as
  vm checks it, unless it fits: without recursion the stack the call graph
  gives, with recursion the frames on the way to a cycle and the stack vm
  fills at its 1000 frames. A function of a cycle whose frame stays in
  `cx_mem` always keeps the check, as its frames have no bound.
* Every check of vm stops the native run the same way: the stack size of a
  call, an index outside its array, an address outside the stack and data
  segment, and an integer division by zero. An index check is
  one compare and one branch: a mask when the length is a power of two, an
  unsigned compare with the length otherwise, with a comment in the IR
  naming the check (optimizations 0006 and 0007). The run prints the line vm
  prints and exits with its exit code.

## Recursion and the stack

This section says how the native target treats recursion. Requirement 14 of
[Requirements.md](Requirements.md) puts the checks at compile time and keeps
the runtime doing as little work as possible.

* `cx build` finds every cycle of calls, direct or mutual, at compile time
  and warns at the call that closes it (D144). `--recursion-refuse` makes
  each warning an error, and the program does not build. A program with no
  cycle gets its deepest call chain and the stack bytes it needs.
* By default nothing checks the native stack. A recursive function compiles
  as in C, and the stack limit of the host, the guard page or
  `RLIMIT_STACK`, stops a runaway recursion with a crash such as SIGSEGV.
  No call is made `notail`, so LLVM may turn a call in tail position into a
  jump.
* `--llvm-stack-guard` turns on the stack guard of D143 for a clean stop. A
  function in a cycle of calls, or one that calls a function that is,
  reads the stack pointer with `llvm.stacksave` once at entry and stops the
  run when it is below a limit the entry sets once: its own stack pointer
  less a budget of bytes. That is one load, compare and branch per call of
  such a function. A function in a cycle with no path to a return that
  avoids the cycle makes its calls `notail`, so its runaway recursion grows
  the stack and reaches the check instead of looping.
* The budget is `--llvm-stack-bytes`, which needs `--llvm-stack-guard`, or
  by default 7/8 of a stack of fixed size, 8 MiB on Linux and macOS, 1 MiB on
  Windows, the reserve of its linkers, and the `default-stack-size` of the
  target for TinyGo off Linux and for wasm. So a program overflows at the same
  depth whatever `ulimit -s` says. A lower soft limit is raised at the start,
  and a program that still gets too little ends with an error. On wasm the
  stack pointer is `__stack_pointer`, the shadow stack in linear memory, which
  TinyGo runs
  with `-scheduler=none`.
* With the guard, an overflow prints the stack overflow line of vm with the
  limit, `error: fib.cx:9, CX_RUNTIME_STACK_OVERFLOW_ERROR, stack overflow,
  native stack limit 7340032 bytes`, and exits with its exit code, 6. The
  execution records build their native form with the guard, so it matches
  vm.
* [RuntimeChecks.md](RuntimeChecks.md) lists the checks that remain in
  every executor and which of them compile-time analysis could replace.

## Templates and the runtime

Each scalar opcode has a runtime function in the C runtime,
`cx_rt_i32_add` for `i32.add`, which computes what vm computes. An opcode
may also have a template, inline LLVM IR, and then compiles to the template
(decision D10). `llvmTemplate` in `t2-cx-core-opcodegen` holds the templates,
and `make generate-opcodes` writes them into the opcode table of the target
with the type and operation of each opcode, from its row of
`OpcodeDefinitionTable`. Adding a template moves one opcode to inline code
and changes nothing else.

297 of the 340 scalar opcodes have a template. The 43 without are the 11
prints, the float mod, max and min, which follow `math.Mod`, `math.Max`
and `math.Min`, and the float math such as `f64.sin` and `f64.pow`, which
call the C library. Go's math package is not correctly rounded, so an f64
result of that math may differ from vm in the last bit. `cx build` refuses a
program that uses it, and `TestIntegrationLlvmScalarOpcodes` compares it only on zero, infinite and
NaN operands. A template keeps Go semantics where LLVM leaves a case
undefined or poison: a shift by the width or more, `MinInt / -1` and the
modulo of it. A float out of the range of the integer it converts to is left
to the platform by Go, and `freeze` gives some value.

`TestIntegrationLlvmScalarOpcodes` runs every scalar opcode on edge operands on vm and
natively, by its template and by its runtime function, with the operands in
memory and as folded literals, and checks that all print the same.

The C runtime, `runtime.c.txt`, also prints, runs `test` and stops. Its
output buffer is static, as the vm output buffer is sized before the run, and
nothing in it allocates. cx build compiles it once per clang into the user
cache and links the object with each program.

## What it refuses

* A program outside the vm subset, with the message vm gives:
  `cx build: cannot run on vm: opcode outside subset append in main`.
* A program that calls `osproc.Run` of the osproc library, which is still
  called through `LibraryCall` (795). It never lowers, as it takes and
  returns a `str`, so vm refuses it first. The osproc opcodes 978 to 983
  take or return a `str` too and never lower either.

## System libraries

A function of a system library that is its own opcode and runs on vm, such
as `cipher.HashStateNew` (decision D119), has a native form: a C function
of `runtime.c.txt` that takes the block at sp, its inputs then its outputs,
as the vm form does, `cx_rt_cipher_hash_state_new` and so on. It is
compiled into the executable with the rest of the runtime, so nothing is
loaded from outside. A program that uses a library the build does not
enable becomes an executable that prints the refusal cx prints and exits
with `CX_RUNTIME_LIBRARY_DISABLED` (12).

The terminal functions read the `argc` and `argv` of `main`, which the
entry passes to `cx_rt_start`, and standard input with `getchar`. Linked
by TinyGo they call back into the Go side for `os.Args` and `os.Stdin`.

The reflect functions take two more arguments, the address of the type
table in `cx_mem` and the type number of `CxTypeOfValueGet`, and read the
table as `t2-cx-core-reflecttable` does. They need nothing from the Go
side, so a TinyGo build links the same C.

The serialize functions take the same two arguments and encode as
`ValueEncode` and `ValueDecode` of that package do. No
slice lowers to an image, so they refuse a slice type.

The meta functions take the same two arguments and write the table in
`cx_mem` as the functions of `meta-record-write.go` in that package do. A pointer or
slice type they make has the size of the pointer size cx build passes.

A program that calls the cxir library has no native form, and cx build
refuses it. A native executable holds machine code, not an image to read,
and has no vm to run an image (decision D153).

A program that calls the compiler library has no native form either, and
cx build refuses it. It runs the Go compiler of cx, which a native
executable does not hold (decision D152).

`OpcodeOutputHandOff` and `OpcodeOutputFlush` call `cx_rt_output_hand_off`
and `cx_rt_output_flush`. For `--output-mode=thread` cx build compiles the
runtime with `CX_RT_OUTPUT_THREAD` and `-pthread`, and the hand off copies
the output to a ring that a POSIX thread writes. On Windows and with
`--llvm-linker=tinygo` the runtime has no second thread and writes at the
hand off, as `instant` does.

## Differences from vm

After a runtime error vm prints the call stack with the value of every
variable, read from its memory. A native program keeps most variables in
registers, so it prints the error line alone. The execution records check
the native output up to the call stack.

vm stops a run at 1000 nested calls. A native run has no call limit and
stops when the stack runs out, or with `--llvm-stack-guard` when it passes
its byte budget, so a recursion deeper than
1000 calls, such as Ackermann(3, 8) at about 2047, finishes natively where
vm stops with a stack overflow. A recursion that does overflow stops at
another depth than in vm. Without the guard it crashes. With the guard its
line names the function entry, and the execution records accept that line
in place of the one vm prints.

A recursive call in tail position may become a jump, as in C, and then
takes no stack. A function that recurses for ever through a call in tail
position loops for ever, where vm stops at its call limit. With the guard,
only one with a base case does.

On wasm, the engine keeps the frames of a function whose variables all
live in registers on its own stack, not on `__stack_pointer`. A runaway
recursion of such functions ends with the stack overflow of the engine,
`RangeError: Maximum call stack size exceeded` under Node, and not with the
CX error line.

## Execution records

The `native` form of [ExecutionRecords.md](ExecutionRecords.md) builds every
record that lowers with `cx build --target=llvm` and runs it. It needs clang,
and on a machine without one the harness lists the form as not run with the
reason.

## Performance

`make bench-compare` times the native form as `cx-native`. Measurements
against C, Go and the other languages are in the Performance section of
[README.md](../README.md#performance). The table that stood here, from
2026-11-25, is in
[benchmarks-archive/llvmtarget-performance.md](benchmarks-archive/llvmtarget-performance.md).

The stack check of D143 in place of the depth check, the compare programs
fib (fib(34)) and ackermann (350 times Ackermann(3, 5)), wall time in
microseconds with process start, the median of 11 runs per build and the
median over five builds that link padding of 8 to 168 bytes first, on one
core of an x86-64 desktop, measured 2026-12-02 (#708):

| benchmark | depth check | stack check |
|---|---:|---:|
| fib | 30251 | 27418 |
| ackermann | 31926 | 24982 |

The stack check was faster in each of the five builds of both.

The stack check is off by default since requirement 14. The same method,
median of 11 runs per build over five padded builds, compares the default
with `--llvm-stack-guard`. This run was on a loaded machine (load average
about 7, #710), so its absolute times are above the table before. Compare the
columns, not the runs:

| benchmark | no guard, the default | `--llvm-stack-guard` |
|---|---:|---:|
| fib | 32941 | 35812 |
| ackermann | 4341 | 29253 |
| ackermann, argument opaque | 21730 | 26510 |

The default was faster in each of the five builds of all three. Without the
guard `ackermann` has no side effect, so LLVM moves the call with constant
arguments out of the loop of 350 rounds and runs it once, as it would in C.
The guard, a possible stop, prevents that. The third row passes
`5 + os.ArgCount() * round`, which is 5 at run time but unknown to LLVM, so
all 350 calls run and only the cost per call differs.
