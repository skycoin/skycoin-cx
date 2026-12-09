# Go allocations on the run path

## Purpose

The interpreter makes no Go heap allocation and starts no Go garbage
collection while it runs a program (#407). Everything a run needs is sized
before it starts. Allocations in CX memory (`SequenceAllocate`) are program data
and are not Go allocations. This document lists the VMALLOC codes of #407
that mark the Go allocations the old loop can still make, and the tests
that keep the run free of the others.

## Before the run

`execute.RunPrepare`, which `ExecutorRun` calls before `RunCompiled`, sizes
the heap of program memory (`EnsureMinimumHeapSize`). It allocates program
memory once for the heap cap, `-heap-max` or 64M, with the scratch and the
root table of the collector (D42, see "The heap cap" in
[GarbageCollector.md](GarbageCollector.md)), so the heap grows and collects
without a Go allocation. It also sizes the operand buffers of
the run and of a `Callback` loop to the largest arity of an expression and
the format buffer that print, printf, sprintf and the str conversions append
to (`RunBuffersPrepare`).
`RunCompiled` calls it as well, and it allocates nothing once the program is
prepared. A program that `ast.ProgramMemoryRelease` releases leaves its
memory and collector scratch to the next program prepared in the process, so
loading programs one after another allocates and clears them once (D106).

## Tests

- `TestFunctionalRunAllocs` runs every `BenchmarkRun` program and the
  `t0-cx-tools-benchmarks/compare` programs, shrunk to a size that runs in
  milliseconds, with `testing.AllocsPerRun` around `RunCompiled` and requires
  0, test-gc.cx included.
- `TestFunctionalRunHeapAllocs` requires 0 and no Go GC cycle for the GC tests run with
  `-heap-initial 0`, which collect after nearly every step, test-gc.cx at the
  default heap, and test-heap-cap-near.cx, whose live heap grows near a cap
  of 512K and collects there.
- `TestFunctionalRunHeapCapExceeded` checks the out of memory error past the cap and
  that a serialized program keeps its cap.
- `TestFunctionalRunNoGC` collects, runs each program that allocates nothing, and
  requires `runtime.MemStats.NumGC` unchanged, also with `GOGC=1`.
- `TestFunctionalRunVmAllocs` requires 0 for the vm.
- `TestFunctionalRunPrintAllocs` requires 0 for printf and sprintf of `%v` of atomic
  values, arrays, slices, structs and pointers, of extra arguments of each
  kind with their type names, and for the stack dump of the debug opcode
  with the names of the functions and built-ins it prints. `TestFunctionalRunVmPrintAllocs` requires 0 for
  `%v` of atomic values on vm, the only `%v` that lowers.
- `TestFunctionalRunCipherAllocs` requires 0 for 100 calls of the hash functions of
  `sys/cipher`, and for `cipher.SignatureVerify` no more than the Skycoin
  call makes, VMALLOC-024. `TestFunctionalRunVmCipherAllocs` requires 0 for its vm
  forms.
- `TestFunctionalRunNetAllocs` and `TestFunctionalRunVmNetAllocs` require 0 for a run of
  `net.Update`, `net.ReadyNext`, `net.Read` and `net.Write` with data on
  four loopback sockets, see [Networking.md](Networking.md).
- `TestFunctionalRunCallbackAllocs` requires 0 for a `Callback`, the nested loop
  t6-cx-library-graphics runs for an event.

## Codes

A `// VIOLATION VMALLOC-nnn:` comment above a function marks the Go
allocations in it. A failure branch that builds an error or panic text
allocates only when it fails, and is marked by its STRHOT E code instead
(see [StringsHotPath.md](StringsHotPath.md)).

| Code | Status | Where |
| --- | --- | --- |
| VMALLOC-001 | fixed in #422 | the expression copy in `CXCall.Call` |
| VMALLOC-002 | fixed | operand buffers, sized by `RunBuffersPrepare`, those of a `Callback` loop included |
| VMALLOC-003 | open, boundary | `StrRead`, `CXValue.StrGet`, Go string copies the system library opcodes use. The str opcodes read views |
| VMALLOC-004 | fixed | `fmt.Println` in the print opcodes |
| VMALLOC-005 | fixed | printf and sprintf append to the format buffer, `%v` and extra arguments included |
| VMALLOC-006 | fixed | the number to str conversions |
| VMALLOC-007 | fixed | `osArgsWrite` built an error when `os` is not imported |
| VMALLOC-008 | fixed | `rand.Seed`, a no-op since Go 1.24, removed |
| VMALLOC-009 | fixed for the run | `EnsureMinimumHeapSize`, called by `RunPrepare`, allocates program memory for the heap cap once |
| VMALLOC-010 | fixed (D42) | `MemoryResize` grows the heap into the memory `EnsureMinimumHeapSize` allocated once for the heap cap |
| VMALLOC-011 | fixed (D42), one rest | the root table, type cache and scratch of the collector are built before the run. A collection grows `StateViews` only when more than memory/512 pointers into objects are pending at once, D97 |
| VMALLOC-012 | open, boundary | `ReadSlice_*`, used by the serialize and file opcodes |
| VMALLOC-013 | not on the run path | `ObjectMake` and `StrPayloadWrite` run at compile time |
| VMALLOC-014 | failure only | the getters build an error only on a miss |
| VMALLOC-015 | fixed | `PrintableValueAppend` and the stack dump of the debug opcode and of a runtime error append to the format buffer |
| VMALLOC-016 | fixed | assert builds its text only when it fails |
| VMALLOC-017 | open, boundary | regexp compile and find |
| VMALLOC-018 | open, boundary | the file, process, profile and read opcodes, and the net functions that open a socket. `os.Sync`, `os.Seek` and `os.InputLineRead` on vm allocate nothing, `TestFunctionalRunVmLibraryLoopAllocs` in t11-cx-command-cx. The net update, ready reads, reads and writes allocate nothing, see [Networking.md](Networking.md) |
| VMALLOC-019 | open, boundary | `serialize` of a selection runs the encoder of the serialized form, compiler code, `ast.AffordanceSerialize`. The aff literal is resolved at compile time and an aff value is four i32, which move without a Go allocation (D5, #500) |
| VMALLOC-020 | not heap | CXArgument stack temporaries, #408 |
| VMALLOC-021 | fixed but nesting | `Callback` runs its nested loop on operand buffers `RunBuffersPrepare` sizes. A callback made inside a callback sizes a set for its depth once |
| VMALLOC-022 | open, once | a print longer than `ProgramFormatBufferSizeBytes` grows the format buffer once |
| VMALLOC-023 | open, boundary | the serialize opcodes run the serializer |
| VMALLOC-024 | open, boundary | `cipher.SignatureVerify`, `SignatureRecoverPubKey`, `SignatureSign`, `KeyPairGenerate`, `PubKeyOfSecKey` and `EcdhSharedSecret`, whose `secp256k1-go2` of Skycoin computes with `math/big`. The hash functions of the library allocate nothing, see [CipherLibrary.md](CipherLibrary.md) |
| VMALLOC-025 | open, boundary | `cipher.HmacSha256OfBytes`, `ChaCha20Poly1305Seal`, `ChaCha20Poly1305Open` and the `MlKem768` functions, whose Go packages allocate their hashes, AEAD and keys. `cipher.Sha256OfBytes` allocates nothing |

## Import depth

Measured with `go list` on the default build.

```
t4-cx-runtime-interpreter -> t3-cx-core-ast -> t2-cx-core-stringpool -> t1-cx-core-objmodel -> t0-cx-core-assert
t4-cx-runtime-opcodes -> t3-cx-core-ast, t3-cx-runtime-vm
t3-cx-runtime-vm -> t2-cx-runtime-ir -> t1-cx-core-opcodetable -> t0-cx-core-valuetypes
```

The old loop is five levels deep and the vm four. t3-cx-core-ast is tier 3
because of two tier 2 packages, the string pool and the collector.
t2-cx-core-environment, which #411 meant to drop, is removed. Each package name carries its tier, so any
flattening renames packages. It is left to #408, which separates the IR
definitions from the builders. Tiers cost nothing at run time, call depth
per instruction does.
