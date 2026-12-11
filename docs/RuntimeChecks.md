# Runtime checks

This page lists every check the executors make while a program runs, how
much work each adds, and whether analysis at compile time could replace it.
It serves requirement 14 of [Requirements.md](Requirements.md): the language
is minimal, checks are done at compile time, and the runtime does as little
work as possible.

The rows are ranked by the work they add, the checks made on every
operation first, then those made on every call, then the rest. "Drop" marks
a check that could be left out by default or moved to compile time. Chain
mode keeps its step counter, which is part of the chain spec and makes runs
deterministic, see [docs/Chain.md of cx-chain](https://github.com/skycoin/cx-chain/blob/main/docs/Chain.md).

Only the native stack guard and `--recursion-refuse` change in this round
(D143, D207 and the 2026-12-02 principle). Every other row is a proposal
for the project lead.

## Every operation

| check | where | work | compile time can replace it | drop |
|---|---|---|---|---|
| step limit test, `ProgramStepLimit != 0` | old loop, every expression | one load and one branch on every run, the count and compare only in chain mode | no for chain mode (the spec). Outside chain mode a loop built without the test does the same | yes outside chain mode |
| garbage collector pressure, `GarbageCollectorCheck` | old loop, every expression | two loads and a compare | yes for a program that never allocates on the heap, which the compiler can see | yes for programs without heap use |
| Go slice bounds of `cx_mem` in `rUI32`, `wUI32` and the other accessors | vm, every memory read and write | a compare and branch the Go compiler adds | partly: an image check at load time can prove that every fp relative operand lies inside its frame and the stack, then the accessors may skip the Go check | partly |
| address check of a pointer load or store against the data end | vm, LLVM (`memAt`, address regions) | one add, compare and branch per dereference | partly: an address of a known variable or global with a constant offset is in range by construction, see address.go | partly |
| index check, one unsigned compare (0006, 0007) | vm, LLVM | one compare and branch per indexed access | partly: constant indexes fold already in LLVM. Range analysis of loop counters (`for i = 0; i < len`) would prove most of the rest | partly |
| slice index check against the length in the slice object, `OpcodeAddressSliceIndex` | vm, old loop `finalOffsetSliceIndexes` | a pointer load, a sign test and one compare per slice index, and a check that the object pointer lies in the heap | the language requires it, so it stays, with the error codes of the old loop. Unlike an array, the length is not in the type. Range analysis of `for i = 0; i < len(s); i++` with `s` not written in the loop would prove it, which the lowering does not do yet | partly |
| heap tick, `OpcodeHeapCollect` | vm, only after an expression that allocates | two loads and a compare | done: the lowering places it, so code that allocates nothing has none, where the old loop tests after every expression | done |
| str object check, that the pointer and the size of a str object lie in memory, the str opcodes, `OpcodeFormatStr` and the print plans | vm, old loop `StrBytesGet` and `appendStrAt` | two compares per str read | partly: a str literal of the data segment is valid by construction, but a str on the heap may be any object, so the check stays where the old loop makes it | no |
| str library checks, the byte range of `OpcodeFormatSubstr` and the text of `OpcodeStrParseI32`, `OpcodeStrParseI64` and `OpcodeStrParseF64` | vm, old loop `OpStrSubstr` and `OpStrToI32` and the rest | two compares per substring, and the parse itself | partly: a constant range of a literal could be checked by the compiler, but the language defines both as runtime errors with the codes of the old loop, so they stay | no |
| integer divide by zero | vm, LLVM templates | one compare and branch per division | partly: LLVM folds a constant divisor. lower could pick an unchecked opcode for a constant nonzero divisor on vm | partly |

## Every call

| check | where | work | compile time can replace it | drop |
|---|---|---|---|---|
| call depth and stack, `MachineDepth+1 >= 1000 \|\| sp+n > stack size` | vm `OpcodeCallFrame` | two compares and branches per call | yes without recursion: the call graph of D144 gives the depth and the stack, as the LLVM target already uses. With recursion it guards the fixed array of 1000 frames | yes for programs without a cycle of calls |
| call depth and stack, `callPushCheck` | old loop | two compares and branches per call | the same as vm | yes for programs without a cycle of calls |
| `cx_mem` stack check before a call | LLVM | one add, compare and branch per call when kept | already done: left out whenever the call graph proves the stack fits (0003, 0004). Kept only for a recursive function whose frame stays in `cx_mem` | done |
| native stack guard at entry (D143) | LLVM | one load, compare and branch per call of a recursive function, and `notail` on some calls | not needed by default: the recursion warning, `--recursion-refuse` and the depth report are at compile time | done, off unless `--llvm-stack-guard` |
| return at depth 0 | vm `OpcodeReturn` | one compare per return | no, it is how the run ends | no |

## Less often

| check | where | work | compile time can replace it | drop |
|---|---|---|---|---|
| output buffer full | vm, LLVM runtime | one compare per print | no, the buffer is flushed there | no |
| result of a fallible library call | vm, LLVM (`libraryRuntimeStops`) | one compare per library call | no, the result comes from the host | no |
| recursion refusal of a chain program | chain, `StepGenesis` and `StepApply` | a call graph walk per step, before the step runs | it is already static. `StepApply` repeats it on each loaded state, which a state proven at genesis would not need | maybe |
| chain step counter | chain mode | one increment and compare per expression | no, it is part of the chain spec | no |
| operation counter | vm, old loop | none, only with the build tag `cxopcount` | done | done |

## What the compiler reports

- Every call that closes a cycle of calls, direct or mutual, is a warning
  of `cx build --target=llvm` and `--target=image` (D144).
- `cx build --recursion-refuse` makes those warnings errors, so a program
  with a cycle of calls does not build.
- A program without a cycle gets its deepest call chain and the stack bytes
  it needs, `cx build: call depth 2 (main -> middle -> leaf), stack 28 of
  1048576 bytes`.
- Chain mode refuses a cycle of calls before the first instruction runs,
  with the static call graph of the compiled program (D180,
  `TestFunctionalChainRecursionRefused`).
