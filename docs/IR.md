# The CX intermediate representation

This document describes what the CX compiler produces. That is the
in-memory program the VM executes, a `*ast.CXProgram` from `t3-cx-core-ast`, and
the byte form `ast.CXProgramSerialize` writes. Every type, field and
function named here is in this repository, and the worked example was
produced by compiling a real program and dumping it.

Opcode numbers are fixed by `constants.OpcodeLifecycleTable`, so the
numbers quoted below are the same in every build. See [Opcodes](#opcodes).

## Contents

* [Pipeline](#pipeline)
* [The program](#the-program)
* [Packages, functions and structs](#packages-functions-and-structs)
* [Expressions](#expressions)
* [Arguments and type signatures](#arguments-and-type-signatures)
* [Memory layout](#memory-layout)
* [How the VM runs an expression](#how-the-vm-runs-an-expression)
* [Worked example](#worked-example)
* [Serialized form](#serialized-form)
  * [Affordances](#affordances)
  * [Built programs](#built-programs)
* [Opcodes](#opcodes)
* [The runtime image](#the-runtime-image)
  * [The image check](#the-image-check)
* [Known oddities](#known-oddities)

## Pipeline

The `cx` command (`t8-cx-command-cx/program-run.go`) builds the program in this order.

1. `actions.ConstantsInit`, `cxos.ConstantsInit` and `cxfx.ConstantsInit`
   fill the constant tables.
2. `cxinit.ProgramMake` (`t6-cx-library-registry/library-package-register.go`) returns an empty
   `*ast.CXProgram` and stores it in the package variable `actions.AST`.
   Every later stage writes into `actions.AST`.
3. `cxinit.PackagesRegister` adds the native packages and registers the
   system libraries `cipher`, `cxos` and `tcp`, and sets `ast.OpcodeDispatch`
   to the opcode switch. The opcodes are fixed when cx is compiled: their
   names, handlers and signatures are the rows of
   `constants.OpcodeDefinitionTable`, and `ast.NativeNames` is built from
   the generated `constants.NativeNameTable` (decision D21). The compiler finds a built-in by the name Gids of
   its parts with `CXProgram.CXProgramNativeFind`, which compares the bytes
   of a name with the sorted names of `ast.NativeNames` once and caches the
   result by Gids in `CxIrState.CxIrStateNativeNames`. Constants such as
   `cx.SUCCESS` are found the same way in `actions.ConstNames`.
4. `compileSourceStrings` (`t8-cx-command-cx/source-parse-compile.go`), which the cx command and
   the tests share, calls `cxparsing.SourceStringsParse`, which runs the
   two passes below.
5. `cxparsing.SysInitFunctionAdd` (`t6-cx-compiler-parsing/preliminary-stage.go`) adds the function
   `*init` (`constants.SYS_INIT_FUNC`) to package `main`. Its body is
   `CXProgram.SysInitExpressions`, the global initializers collected by
   `actions.GlobalInPackageDeclare`.
6. `execute.RunCompiled` (`t4-cx-runtime-interpreter/program-run.go`) calls
   `CXProgram.EnsureMinimumHeapSize`, runs `*init`, pushes `main` onto the
   call stack and runs it.

### Pass 1, declarations

`cxparsing.Preliminarystage` (`t6-cx-compiler-parsing/preliminary-stage.go`) first scans every
file with regular expressions for `package`, `type`, `var` and `import`
lines. It then calls `cxparsing.Passone` for each file, which calls
`cxpartialparsing.Parse` (`t5-cx-compiler-partialparsing`, generated from
`cxpartialparsing.y`). The pass 1 grammar only calls
`actions.PackageDeclare`, `actions.ImportDeclare`, `actions.StructDeclare`,
`actions.GlobalInPackageDeclare` and the `actions.DeclarationSpecifiers*`
helpers. After pass 1 the program holds every package, import, struct and
global, but no function.

### Pass 2, function bodies

`SourceStringsParse` then calls `cxparsing.Passtwo` for each file, which
calls `cxparsingcompletor.Parse(cxparsingcompletor.LexerNew(b))`
(`t5-cx-compiler-fullparsing`, generated from `parsingcompletor.y`). The grammar
actions call into `t4-cx-compiler-astbuild`. They build expression lists bottom up, for
example `actions.OperatorExpression`, `actions.PostfixExpressionFunCall`,
`actions.SelectionExpressions`, `actions.IterationExpressions`,
`actions.PrimaryExpressionsWrite` and `actions.Assignment`.

A function is finished by `actions.FunctionHeader`, which adds the
`CXFunction`, and `actions.FunctionDeclaration`
(`t4-cx-compiler-astbuild/function-declaration.go`), which

* adds the parameters with `FunctionAddParameters`,
* resolves `goto` targets with `GoTosResolve`,
* appends the expressions with `FunctionExpressionsAdd`,
* gives every parameter and local a frame offset through
  `FunctionParametersDeclare`, `ExpressionArgumentsResolve` and
  `SymbolsTableUpdate`, renaming each local to `<n>:<name>`,
* type checks each expression (`TypesCheck`, `checkOperatorOperands`) and
  replaces untyped operators with typed ones in `TypedOperatorResolve`,
  so `+` on `i32` becomes `i32.add`,
* sets `CXFunction.ExpressionCount = len(fn.Expressions)` and `CXFunction.FrameSizeBytes`
  to the frame size.

## The program

`ast.CXProgram` (`t3-cx-core-ast/cx-program_def.go`) is the root of the IR.

| Field | Type | Contents |
| --- | --- | --- |
| `Stack`, `Data`, `Heap` | `StackSegmentStruct`, `DataSegmentStruct`, `HeapSegmentStruct` | Segment bounds in `Memory`, see [Memory layout](#memory-layout) |
| `Packages` | `map[string]CXPackageIndex` | Package name to index in `CXPackages` |
| `ProgramInput` | `[]CXArgumentIndex` | OS arguments |
| `Memory` | `[]byte` | Stack, data and heap segments |
| `CallStack` | `[]CXCall` | `constants.CALLSTACK_SIZE` (1000) frames, outside `Memory` |
| `CallStackTop` | `types.Pointer` | Index of the running frame in `CallStack` |
| `ProgramHalted` | `bool` | Set by `stepReturnRun` when `main` returns |
| `Version` | `int64` | `constants.LanguageVersionCurrent`, see [Serialized form](#serialized-form) |
| `ProgramLibrariesUsed` | `[constants.LibraryCount]bool` | System libraries the program calls, by library number |
| `ProgramLibrariesEnabled` | `[constants.LibraryCount]bool` | System libraries the run may call, from `--enable` |
| `CurrentPackage` | `CXPackageIndex` | Package being parsed, or the REPL's package |
| `SysInitExpressions` | `[]CXExpression` | Global initializers, the body of `*init` |

The rest of the program lives in flat slices, called arenas here. IR
objects refer to each other by index into these slices, as integer types
such as `CXStructIndex`, or by Gid into a manager, such as `CXFunctionGid`. The tag and layout of each
Gid are in [GidVariants.md](GidVariants.md).

| Arena | Element | Index type | Getter |
| --- | --- | --- | --- |
| `CXPackages` | `CXPackage` | `CXPackageIndex` | `PackageFromArrayGet` |
| `CxIrState.CXFunctionMng`, was `CXFunctions` | `CXFunction` | `CXFunctionGid` | `CXFunctionMng.CXFunctionGet`, `CxIrStateFunctionGetOrNil` (nil for `CXFunctionGidNil`) |
| `CXStructs` | `CXStruct` | `CXStructIndex` | direct index |
| `CXAtomicOps` | `CXAtomicOperator` | `int` | `CXAtomicOpGet` |
| `CxIrState.CXLineMng`, was `CXLines` | `CXLine` | `int`, the slot index | `CXLineGet` |
| `CXArgs` | `CXArgument` | `CXArgumentIndex` | `CXArgGet`, `CXArgFromArrayGet` |
| `CXTypeSignatures` | `CXTypeSignature` | `CXTypeSignatureIndex` | `CXTypeSignatureFromArrayGet` |
| `CxIrState.CXTypeSignatureArrayMng`, was `TypeSignatureForArrays` | `CXTypeSignatureArray` | `int`, the slot index | `CXTypeSignatureArrayFromArrayGet` |
| `CxIrState.CXTypeSignatureStructMng`, was `TypeSignatureForStructs` | `CXTypeSignatureStruct` | `int`, the slot index | `CXTypeSignatureStructFromArrayGet` |

Several fields still hold Go pointers instead of indexes. Each is marked
in the source and becomes a generational index under the object model in
[ObjectModel.md](ObjectModel.md), tracked in
[#299](https://github.com/skycoin/skycoin-cx/issues/299). They are
`CXPackage.Globals`, `CXFunction.Inputs`, `CXFunction.Outputs`,
`CXFunction.ListOfPointers`, `CXAtomicOperator.Inputs`,
`CXAtomicOperator.Outputs`, `CXArgument.StructType`,
`CXArgument.ArgDetails`, `CXTypeSignature.ArgDetails`,
`CXTypeSignatureStruct.StructType` and `CXCall.Function`.

## Packages, functions and structs

`ast.CXPackage` (`t3-cx-core-ast/cx-package_def.go`) has a `Name`, its own `Index`
in `CXPackages`, and three name maps, `Imports` (to `CXPackageIndex`),
`Functions` (to `CXFunctionGid`) and `Structs` (to `CXStructIndex`).
`Globals` is a `*CXStruct` whose `Fields` are the global variables.
`CurrentFunction` is the function being parsed.

`ast.CXFunction` (`t3-cx-core-ast/cx-function_def.go`) has

* `Index`, `Name` and `Package`,
* `Opcode`, the opcode number, 0 for a user function.
  `CXFunction.BuiltIn` is `Opcode != 0`,
* `LibraryCode` and `LibraryFunctionCode`, the system library function
  that an `Opcode` of `constants.OP_LIBRARY_CALL` (795) calls, 0
  otherwise,
* `Inputs` and `Outputs`, each a `*CXStruct` whose `Fields` are
  `CXTypeSignatureIndex` values for the parameters,
* `Expressions []CXExpression`, the body,
* `ExpressionCount`, equal to `len(Expressions)`,
* `Size types.Pointer`, the frame size in bytes, parameters included,
* `FileName`, `FileLine`, `FileColumn` and `LocalVariables`, used while compiling,
* `ListOfPointers []*CXArgument` and `ListOfSlots []CXFunctionSlot`, the GC
  roots of the frame. A slot is a local with its declared type, and the GC
  walks it by the `ast.Type` that `ast.GCTypeOf` builds from that type
  (`t3-cx-core-ast/garbage-collector-type-cache.go`).

`CXFunctionMng` holds more than the user's functions. Every expression that
calls a native operator gets its own copy of the native, made by
`CXProgram.NativeFunctionInArrayAdd` from `ast.NativeFunctionOf(prgrm, opcode)`,
which makes it from `constants.OpcodeSignatureTable`. The copy has
`Opcode` set and no `Expressions`. A system library function is the
native `ast.NativeFunctionOf(prgrm, ast.LibraryFunctionKey(library, function))`
makes from `constants.LibraryFunctionSignatureTable`, a negative key that
is also its code in `ast.NativeNames`. Its copy has `Opcode`
`OP_LIBRARY_CALL` and the two library numbers, and adding it marks the
library in `CXProgram.ProgramLibrariesUsed`.

`ast.CXStruct` (`t3-cx-core-ast/cx-struct_def.go`) has `Index`, `Name`, `Package`,
`Fields []CXTypeSignatureIndex`, and `FileName`, `FileLine` and
`FileColumn`, the position of a declared type name, used while compiling.
The same type is reused as the parameter list of a function or operator and
as a package's globals.

## Expressions

A function body is a flat `[]CXExpression`. There are no nested blocks.
Scopes, branches and loops become jumps over this list.

`ast.CXExpression` (`t3-cx-core-ast/cx-expression_def.go`) has three fields.

| Field | Type | Meaning |
| --- | --- | --- |
| `Type` | `CXOPERATION_TYPE` | `CX_ATOMIC_OPERATOR` (1) or `CX_LINE` (3) |
| `Index` | `int` | Index into `CXAtomicOps` for `CX_ATOMIC_OPERATOR`, the slot in `CxIrState.CXLineMng` for `CX_LINE` |
| `ExpressionType` | `CXEXPR_TYPE` | `CXEXPR_UNUSED` (0), `CXEXPR_METHOD_CALL` (1), `CXEXPR_STRUCT_LITERAL` (2), `CXEXPR_ARRAY_LITERAL` (3), `CXEXPR_SCOPE_NEW` (4), `CXEXPR_SCOPE_DEL` (5) |

`CXOPERATION_TYPE` (`t3-cx-core-ast/cx-operation-type.go`) also defines `UNUSED`
(0) and `CX_ARGUMENT` (2), which no expression uses. `ExpressionType`
only matters while compiling. `CXEXPR_SCOPE_NEW` and `CXEXPR_SCOPE_DEL`
open and close a symbol scope in `FunctionDeclaration`.

### Line markers

A `CX_LINE` expression points at an `ast.CXLine`
(`t3-cx-core-ast/cx-line_def.go`) with `FileName`, `LineSourceIndex`, `LineColumn` and
`LineSourceTextGid`. `ast.CXLineExpressionMake` creates them. The parser puts one before each
statement, and error messages use the nearest preceding marker. The VM
skips them, but they take a slot in `Expressions`, so jump distances
count them.

### Atomic operators

A `CX_ATOMIC_OPERATOR` expression points at an `ast.CXAtomicOperator`
(`t3-cx-core-ast/cx-atomic-operator_def.go`).

| Field | Type | Meaning |
| --- | --- | --- |
| `Callee` | `CXFunctionGid` | What runs, see below |
| `Inputs`, `Outputs` | `*CXStruct` | `Fields` are the `CXTypeSignatureIndex` of each operand. Read them with `InputsGet(prgrm)` and `OutputsGet(prgrm)` |
| `EnclosingFunction` | `CXFunctionGid` | The function this expression belongs to |
| `Package` | `CXPackageIndex` | The package of that function |
| `Label` | `string` | `goto` label, empty otherwise |
| `ThenDelta`, `ElseDelta` | `int` | Relative jump distances for `jmp`, `goto`, `break` and `continue` |

`Callee` takes one of three forms.

* `CXFunctionGidNil`. `CxIrStateFunctionGetOrNil` returns nil and the expression is a
  variable declaration. It has one output and no inputs, and the VM
  zeroes the output's bytes (`stepDeclarationRun`).
* A `CXFunction` with `Opcode != 0`. The expression is a native
  operation and `ast.OpcodeDispatch` runs `Opcode` through the generated
  switch.
  For `OP_LIBRARY_CALL` the loop first checks
  `CXProgram.ProgramLibrariesEnabled[LibraryCode]`, one indexed load and
  compare, then calls the generated switch of the library,
  `ast.LibraryDispatches[LibraryCode]`, with `LibraryFunctionCode`.
* A `CXFunction` with `Opcode == 0`. The expression calls that user
  function.

Inputs are read and outputs written in order. A call `y = f(a, b)` has
inputs `a, b` and output `y`. An expression whose result goes nowhere has
no outputs, and nested calls get temporaries named `*tmp_<n>`
(`constants.LOCAL_PREFIX`).

### Jumps and labels

All control flow uses four opcodes, each with handlers in
`t4-cx-runtime-opcodes/control-flow-opcodes.go`.

| Opcode | Number | Handler | Effect on `CXCall.ExpressionIndex` before the VM adds 1 |
| --- | --- | --- | --- |
| `jmp` | `OP_JMP` = 2 | `OpJmp` | `+ ThenDelta` if input 0 is true, `+ ElseDelta` if false |
| `goto` | `OP_GOTO` = 13 | `OpGoto` | `+ ThenDelta` |
| `break` | `OP_BREAK` = 14 | `OpBreak` | `+ ThenDelta` |
| `continue` | `OP_CONTINUE` = 15 | `OpContinue` | `+ ThenDelta` |

`CXCall.Call` adds 1 to `ExpressionIndex` after every native, so a jump at index `i`
with distance `n` continues at `i + n + 1`. `n = 0` falls through.

* `if` (`actions.SelectionExpressions`) emits the condition, a `jmp` on
  its result with `ThenDelta = 0` and `ElseDelta = len(then) + 2`, the
  then block, and a `jmp` on a literal `true` with
  `ThenDelta = len(else)` that skips the else block.
* `for` (`actions.IterationExpressions`) emits a `jmp` at the top that
  leaves the loop when the condition is false, and a `jmp` on `true` at
  the bottom with a negative `ThenDelta` back to the condition.
  `break` and `continue` get their distances there and become a `jmp` on
  `true`, so an enclosing loop leaves them alone. One that no loop resolved
  is a compile error. A literal or variable condition is read in place.
* `goto L` is an `OP_GOTO` expression whose `Label` is `L`, and the
  statement labelled `L` has the same `Label` on each expression that has
  none yet. `actions.GoTosResolve`
  finds that expression at index `j` and sets `ThenDelta = j - i - 1`.
* `return` (`actions.ReturnExpressionsJmpAdd`) is an `OP_GOTO` with a
  generated label `*lbl_<n>` and `ThenDelta = types.MAX_INT32`, which
  moves `ExpressionIndex` past `ExpressionCount` and so returns.

`OP_ABS_JMP` (3, `OpAbsJmp`) sets `ExpressionIndex` to `ThenDelta` or `ElseDelta`
directly, but the compiler never emits it.

## Arguments and type signatures

An operand is a `CXTypeSignature`. An older form, `CXArgument`, is still
used for many operands. A type signature can point at one.

### CXTypeSignature

`ast.CXTypeSignature` (`t3-cx-core-ast/cx-type-signature_def.go`) has `Index`,
`Name`, `Offset`, `Type`, `Package`, `PassBy`
(`constants.PASSBY_VALUE` 0 or `PASSBY_REFERENCE` 1), `Deref`, `Meta`
and `ArgDetails`. `Type` is a `CXTypeSignatureType`, and `Meta` depends
on it.

| `Type` | Value | `Meta` |
| --- | --- | --- |
| `TYPE_ATOMIC` | 1 | A `types.Code`, for example `types.I32` (4) |
| `TYPE_POINTER_ATOMIC` | 2 | The `types.Code` pointed at |
| `TYPE_ARRAY_ATOMIC` | 3 | Slot in `CxIrState.CXTypeSignatureArrayMng` |
| `TYPE_POINTER_ARRAY_ATOMIC` | 4 | Slot in `CxIrState.CXTypeSignatureArrayMng` |
| `TYPE_SLICE_ATOMIC` | 5 | Slot in `CxIrState.CXTypeSignatureArrayMng` |
| `TYPE_POINTER_SLICE_ATOMIC` | 6 | Slot in `CxIrState.CXTypeSignatureArrayMng` |
| `TYPE_STRUCT` | 7 | Slot in `CxIrState.CXTypeSignatureStructMng` |
| `TYPE_POINTER_STRUCT` | 8 | Slot in `CxIrState.CXTypeSignatureStructMng` |
| `TYPE_ARRAY_STRUCT` to `TYPE_SLICE_POINTER_COMPLEX` | 9 to 18 | Declared, not produced |
| `TYPE_CXARGUMENT_DEPRECATE` | 19 | Index into `CXArgs` |

`ast.CXTypeSignatureArray` holds `Meta` (the element `types.Code` or a
`CXTypeSignatureStructMng` slot), `Lengths []types.Pointer` (one entry per
dimension, 0 for a slice dimension) and `Indexes`, the index operands when
the signature reads an element. `ast.CXTypeSignatureStruct` holds
`StructType` and `Fields`, the field access chain.

`ast.CXTypeSignatureRepresentationOfCXArgGet` converts a `CXArgument` to
the most specific signature it can. Anything it cannot express, such as
a struct field access, a slice of structs or a function value, becomes
`TYPE_CXARGUMENT_DEPRECATE`.

### CXArgument

`ast.CXArgument` (`t3-cx-core-ast/cx-argument_def.go`) is the general operand. The
fields the VM reads are

* `Type` and `PointerTargetType`, both `types.Code`,
* `Size` and `Offset`, both `types.Pointer`,
* `DeclarationSpecifiers []int`, the type built from the left, with
  `constants.DECL_POINTER` (1), `DECL_DEREF` (2), `DECL_ARRAY` (3),
  `DECL_SLICE` (4), `DECL_STRUCT` (5), `DECL_INDEXING` (6),
  `DECL_BASIC` (7) and `DECL_FUNC` (8). For example `[5][]*Point` is
  built from these,
* `DereferenceOperations []int`, the accesses applied to the value, with
  `constants.DEREF_ARRAY` (1), `DEREF_FIELD` (2), `DEREF_POINTER` (3),
  `DEREF_DEREF` (4) and `DEREF_SLICE` (5),
* `Lengths`, `Indexes` and `Fields` for arrays, element access and field
  access,
* `Inputs` and `Outputs` for a function value,
* `StructType` and `PassBy`.

`ast.FinalOffsetGet` (`t3-cx-core-ast/memory-offset-dereference.go`) turns an operand and a frame
pointer into an absolute address in `Memory`, applying the dereferences.

### Type codes

`types.Code` (`t0-cx-core-valuetypes/type-definition-read.go`) numbers the base types. `UNUSED` 0,
`BOOL` 1, `I8` 2, `I16` 3, `I32` 4, `I64` 5, `UI8` 6, `UI16` 7, `UI32` 8,
`UI64` 9, `F32` 10, `F64` 11, `POINTER` 12, `STR` 13, `ARRAY` 14,
`SLICE` 15, `STRUCT` 16, `FUNC` 17, `AFF` 18, `UNDEFINED` 19,
`IDENTIFIER` 20. `Code.Size` gives the byte size. `POINTER`, `STR`,
`ARRAY`, `SLICE` and `IDENTIFIER` are `types.POINTER_SIZE` bytes, a
string being a pointer to a heap or data object. `AFF` is
`types.AFF_SIZE`, 16 bytes, see [Affordances](#affordances).

## Memory layout

`CXProgram.Memory` is one byte slice.

```
0                    Data.StartsAt          Heap.StartsAt
|  stack             |  data                |  heap                     |
   Stack.Size bytes     Data.Size bytes        Heap.Size bytes
```

`cxinit.ProgramMake` allocates `constants.STACK_SIZE` plus
`ast.MinHeapSize()` bytes and sets `Stack.Size = constants.STACK_SIZE`,
`Data.StartsAt = constants.STACK_SIZE` and
`Heap.Pointer = constants.NULL_HEAP_ADDRESS_OFFSET`. `STACK_SIZE` defaults
to 1048576 and `INIT_HEAP_SIZE` to 2097152, and `-stack-size`,
`-heap-initial` and `-heap-max` change them. `Heap.Max` is the heap cap,
`MAX_HEAP_SIZE` (64M) or `-heap-max`, and `EnsureMinimumHeapSize` gives
`Memory` the capacity of the stack, the data and the cap once before the
run, so the heap grows without a Go allocation (D42). `Stack.StartsAt` stays 0.

* Stack. Each call gets a frame of `CXFunction.FrameSizeBytes` bytes at
  `CXCall.FramePointer`. Parameters, then outputs, then locals and
  temporaries get offsets from 0 in declaration order. A local's
  `Offset` is relative to the frame.
* Data. `actions.PrimaryWrite` (`t4-cx-compiler-astbuild/primary-expression-write.go`) appends every
  literal and global to the data segment at compile time, grows
  `Data.Size` and moves `Heap.StartsAt` to `Data.StartsAt + Data.Size`.
  `registry.ProgramMake` starts both at the stack size, so a program
  without data has its heap right after the stack.
  A literal's `Offset` is absolute.
* Heap. `ast.SequenceAllocate` (`t3-cx-core-ast/program-memory-allocate.go`) allocates objects.
  `Heap.Pointer` is relative to `Heap.StartsAt`, and the first
  `NULL_HEAP_ADDRESS_OFFSET` bytes are the `nil` address. Each object has
  a header of `types.OBJECT_HEADER_SIZE` bytes (`t0-cx-core-valuetypes/object-header.go`),
  a 1 byte GC mark, a forwarding address and the object size.

`FinalOffsetGet` tells a frame offset from an absolute one by value. An
offset below `Stack.Size` gets the frame pointer added, anything else is
used as it is.

### Pointer size

`types.Pointer` is `uint32` and `types.POINTER_SIZE` is 4 in the default
build (`t0-cx-core-valuetypes/pointer-cast_ptr32.go`). With `-tags ptr64` it is `uint64` and 8
(`t0-cx-core-valuetypes/pointer-cast_ptr64.go`). The pointer size changes the size of every
pointer, string, slice and array header, the object header, and with them
every offset after such an operand. `make check` runs the tests in both
builds.

## How the VM runs an expression

`ast.CXCall` (`t3-cx-core-ast/cx-call_def.go`) is a frame with `Function`
(`*CXFunction`), `ExpressionIndex` and `FramePointer`. `CXCall.Call` runs
`Function.Expressions[ExpressionIndex]`.

1. If `ExpressionIndex >= Function.ExpressionCount`, `stepReturnRun` copies the callee's outputs
   into the caller's output operands, resets `Stack.Pointer` to the
   frame pointer and moves the caller to its next line.
2. A `CX_LINE` expression only increments `ExpressionIndex`. A run to the end
   steps over line markers before a step instead of taking a step for each, and
   a run of a given number of steps still counts them.
3. A declaration zeroes its output and increments `ExpressionIndex`.
4. A native fills two `[]CXValue` with the operands' type signature,
   size, final offset and type in `stepNativeRun`, calls
   `OpcodeDispatch(prgrm, Opcode, inputs, outputs)`, and increments `ExpressionIndex`.
5. A user call (`stepCallRun`) increments `CallStackTop`,
   sets the new frame at `Stack.Pointer`, adds `Function.Size` to
   `Stack.Pointer`, zeroes the frame and copies the inputs into the
   callee's parameter offsets. A `PASSBY_REFERENCE` input is copied as its
   address.

## Worked example

This 10 line program was compiled at commit `64bd5701` in the default
build.

```
 1  package main
 2  func sum(a i32, b i32) (c i32) {
 3  	c = a + b
 4  }
 5  func main() {
 6  	var x i32 = sum(3, 4)
 7  	if x > 6 {
 8  		i32.print(x)
 9  	}
10  }
```

`cx -ast` prints the program with `ast.ToString`, which shows names and
types but not offsets or opcode numbers.

```
0.- Package: main
	Functions
		0.- Function: main () ()
			0.- Line: 6: var x i32 = sum(3, 4)
			1.- Declaration: 1:x i32
			2.- Expression: 1:x i32 = sum(*lit i32, *lit i32)
			3.- Line: 7: if x > 6 {
			4.- Expression: *tmp_0 bool = i32.gt(1:x i32, *lit i32)
			5.- Line: 9: }
			6.- Expression: jmp(*tmp_0 bool)
			7.- Line: 8: i32.print
			8.- Expression: i32.print(1:x i32)
			9.- Line: 9: }
			10.- Expression: jmp(*lit bool)
		1.- Function: sum (1:a i32, 2:b i32) (3:c i32)
			0.- Line: 3: c = a + b
			1.- Expression: 3:c i32 = i32.add(1:a i32, 2:b i32)
```

The listing below came from a throwaway test that runs the same steps as
`cx` (`ConstantsInit`, `ProgramMake`, `PackagesRegister`,
`SourceStringsParse`, `SysInitFunctionAdd`) and walks
`CXFunction.Expressions`, `CXAtomicOps`, `CXLines` and `CXTypeSignatures`.

Segments after compiling. `Stack.Size` 1048576, `Data.StartsAt` 1048576,
`Data.Size` 13, `Heap.StartsAt` 1048589, `Heap.Pointer` 4. The data
segment holds the four literals.

| Address | Bytes | Literal |
| --- | --- | --- |
| 1048576 | `03 00 00 00` | `3` |
| 1048580 | `04 00 00 00` | `4` |
| 1048584 | `06 00 00 00` | `6` |
| 1048588 | `01` | `true`, made by `SelectionExpressions` |

`sum` is `CXFunctions[0]`, `Size` 12, `ExpressionCount` 2. Parameters `1:a` at
frame offset 0 and `2:b` at 4, output `3:c` at 8, all `TYPE_ATOMIC` with
`Meta` 4 (`i32`).

| # | `Type` | Arena index | Operator | Inputs | Outputs | Then, Else |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | `CX_LINE` | `CXLines[0]` | | line 3 | | |
| 1 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[3]` | opcode 383 `i32.add` | `1:a` @0, `2:b` @4 | `3:c` @8 | 0, 0 |

`main` is `CXFunctions[1]`, `Size` 5, `ExpressionCount` 11. Local `1:x` (i32)
is at frame offset 0 and the temporary `*tmp_0` (bool) at 4.

| # | `Type` | Arena index | Operator | Inputs | Outputs | Then, Else |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | `CX_LINE` | `CXLines[2]` | | line 6 | | |
| 1 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[7]` | -1, declaration | | `1:x` @0 | 0, 0 |
| 2 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[4]` | user function `CXFunctions[0]` `sum` | literal @1048576, literal @1048580 | `1:x` @0 | 0, 0 |
| 3 | `CX_LINE` | `CXLines[3]` | | line 7 | | |
| 4 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[10]` | opcode 389 `i32.gt` | `1:x` @0, literal @1048584 | `*tmp_0` @4 | 0, 0 |
| 5 | `CX_LINE` | `CXLines[5]` | | line 9 | | |
| 6 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[13]` | opcode 2 `jmp` | `*tmp_0` @4 | | 0, 4 |
| 7 | `CX_LINE` | `CXLines[4]` | | line 8 | | |
| 8 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[11]` | opcode 393 `i32.print` | `1:x` @0 | | 0, 0 |
| 9 | `CX_LINE` | `CXLines[6]` | | line 9 | | |
| 10 | `CX_ATOMIC_OPERATOR` | `CXAtomicOps[14]` | opcode 2 `jmp` | literal `true` @1048588 | | 0, 0 |

Every operand here is `TYPE_ATOMIC`. Offsets below 1048576 are frame
offsets and the others are data addresses.

When `x > 6` is false, the `jmp` at 6 adds `ElseDelta` 4 and the VM adds
1, so `ExpressionIndex` becomes 11, which equals `ExpressionCount`, and `main` returns.
When it is true, `ExpressionIndex` becomes 7 and the then block runs. The `jmp` at
10 has an empty else block to skip, so its `ThenDelta` is 0.

`sum` and `i32.add` resolve differently although both are called the same
way. `sum` stays a user function call at index 2, and `+` becomes the
native `i32.add` in `TypedOperatorResolve`. The arenas end up with 8
functions in `CXFunctionMng`, three user functions (`sum`, `main`, `*init`) and five
per-expression native copies.

## Serialized form

### API

`ast.CXProgramSerialize(prgrm, includeMemory, codec)`,
`ast.Deserialize(b, codec)`, `ast.SerializedHeaderCheck(b)` and
`ast.SerializedSizesOf(prgrm, includeMemory, wholeMemory)` are in
`t3-cx-core-ast/serialize-program.go`.

* A serialized program is a snapshot of the arenas and managers of a
  compiled program. `Deserialize` gives back a program that lowers and runs
  as the original does, on vm and on the old loop. The image-old and
  image-vm forms of `TestIntegrationExecutionRecords` in `t8-cx-command-cx` check this for every
  recorded program, see [ExecutionRecords.md](ExecutionRecords.md).
* With `includeMemory` the memory goes in too, from its first to its last
  nonzero byte. Without it `Deserialize` makes zeroed memory of the same
  size, so literals in the data segment read as zero.
* With a non-nil `ast.SerializeCodec`, such as a `*lz4codec.Codec`
  (`t0-cx-compiler-compression`), the memory always goes
  in and the result is one LZ4 block from `Codec.Compress`. The block does
  not store the original length, so `Codec.Decompress` relies on the limits
  set in `lz4codec.Config`. `Deserialize` must be given a codec when the
  bytes were compressed.
* `Deserialize` leaves `CompileErrorPrint` nil. The caller sets it, as
  `printer.CompileErrorsRegister` does.
* `Deserialize` returns an error, never panics, for bytes that are
  truncated or malformed, and for a program from another format, pointer
  size or language version.
* `SerializedSizesOf` returns the byte size of the header and of each
  section. They add up to the length of the uncompressed bytes.

The CX functions `serialize(aff) []ui8` and `deserialize([]ui8)`
(`t4-cx-runtime-opcodes/serialize-opcodes.go`) serialize what an aff value selects, see
[Affordances](#affordances), and check that bytes hold a program this cx
can load. Bytes that do not are the runtime error
`CX_RUNTIME_INVALID_ARGUMENT`. Both take a slice, so they run on the old
loop only, and `cx --executor=vm` refuses a program that calls them with
`opcode outside subset serialize`.

### Affordances

An aff value selects what `serialize` writes (decision D5, #500). It is
`types.AFF_SIZE`, 16 bytes, four little endian i32 that `ast.AffordanceValue`
names: the kind, the package index, the item and the type signature index of
a variable, -1 where unused. The compiler writes the value of each aff
literal `#{...}` into the data segment once every function body is compiled
(`actions.AffordanceLiteralsResolve`), so no name is looked up at run time.
An aff value moves like any other value, on the old loop and on vm.

| Literal | Kind | serialize gives |
| --- | --- | --- |
| `#{}`, or the zero value | program | the whole program with its memory, which `deserialize` loads |
| `#{mem(data)}`, `#{mem(stack)}`, `#{mem(heap)}` | memory | the bytes in use of the segment, the stack up to `Stack.Pointer` and the heap up to `Heap.Pointer` |
| `#{pkg(p)}` | package | the header, then the package, its structs and its functions as the packages, structs and functions sections encode them |
| `#{pkg(p) fn(f)}` | function | the header, then the function |
| `#{pkg(p) strct(s)}` | struct | the header, then the struct |
| `#{pkg(p) var(v)}` | global | the bytes of the global |
| `#{pkg(p) fn(f) var(v)}` | local | the bytes of the parameter, result or local variable `v` in the innermost running call of `f` |

The header is laid out as the 24 bytes of a program header with the magic
`CXSELECT`, followed by the kind as a uvarint. `pkg` defaults to the package
of the literal. `deserialize` loads only a whole program, so the bytes of
any other selection are `CX_RUNTIME_INVALID_ARGUMENT`, as is a local of a
function with no running call.

### Encoding

The bytes start with a fixed 24 byte header, little endian.

| Bytes | Field | Value |
| --- | --- | --- |
| 0 to 7 | magic | `CXPROGRM` |
| 8 to 11 | format | `serializeFormatVersion`, now 8 |
| 12 to 15 | pointer size | `types.POINTER_SIZE`, 4, or 8 with the `ptr64` tag |
| 16 to 23 | language version | `CXProgram.Version` |

Nine sections follow, each a uvarint byte length and its bytes. Inside a
section a signed integer is a zigzag varint, an unsigned one or a
`types.Pointer` a uvarint, and a bool one byte. A slice or map is a varint
length, -1 for nil, and its elements. Maps are written in key order, so two
serializations of the same program are byte for byte equal
(`TestFunctionalSerializeIsDeterministic`).

| Section | Contents |
| --- | --- |
| program | stack, data and heap bounds, the heap cap `Heap.Max`, `Packages`, `CurrentPackage`, `ProgramInput`, the call stack length, `CallStackTop` and the entries in use, `ProgramHalted`, `ProgramLibrariesUsed` and `ProgramLibrariesEnabled` as a count and one bool per library, `SysInitExpressions` |
| strings | every string pool slot in order, whether the pool is frozen, the four `CxIrStateName*` Gids and `SourceFileMng` |
| packages | `CXPackages`, with imports, functions, structs and methods by name Gid, and the globals struct |
| structs | `CXStructs` |
| functions | `CXFunctionMng`, its slots and each live function with `Opcode`, `LibraryCode`, `LibraryFunctionCode`, inputs, outputs, expressions, local variables, `ListOfPointers`, `EscapeInputs` and `ListOfSlots` |
| expressions | `CXAtomicOps` and `CXLineMng` |
| arguments | `CXArgumentMng` and `CXArgumentDebugMng` |
| type signatures | `CXTypeSignatureMng`, `CXTypeSignatureArrayMng` and `CXTypeSignatureStructMng` |
| memory | the memory size, whether the bytes are included, and the offset and bytes from the first to the last nonzero byte |

Every index and Gid is written as it is in memory. The string pool is
interned again in slot order and a manager keeps its Cap, generations, live
flags, free list, `Next`, `Retired`, `Len` and growable flag, so each Gid
names the same object after `Deserialize`. Offsets keep
`constants.ESCAPE_OFFSET_FLAG`. A `*CXStruct` that names a struct of
`CXStructs`, such as `CXArgument.StructType`, `CXTypeSignatureStruct.StructType`
and `CXFunctionSlot.CXFunctionSlotStruct`, is written as its index and points
into `CXStructs` again. A struct that is owned through a pointer, such as
`CXFunction.Inputs` or `CXPackage.Globals`, is written in place. A call
stack entry writes the index of its function.

`CXProgramSerialize` fails when one of the managers no compile stage fills
yet, such as `CXFunctionMng`, holds an object. `TestFunctionalSerializeFieldCounts`
in `t3-cx-core-ast` fails when a type the serializer writes gains a field.

### Language version and pointer size

`Deserialize` checks the header with `SerializedHeaderCheck` before it
builds anything, and returns an error unless the format, the pointer size
and the language version are this cx's. The language version is the
integer `yymmddnnnn` of `constants.LanguageVersionCurrent`
(`t1-cx-core-opcodetable/compiler-name-constants.go`), and `constants.LanguageVersionValid` checks
it. The versions are listed in the
[Language versions](../LanguageGuide.md#language-versions) section of the
language guide, and the rule is item 9 of
[Conventions.md](Conventions.md). The `ptr64` build tag changes the size
of every pointer, string, slice and array header and with it every offset
after one, so a program only loads in a build with its pointer size
([#295](https://github.com/skycoin/skycoin-cx/issues/295)).

### What is not included

* The run time fields `RuntimeError`, `CompileErrorPrint`,
  `ProgramFileSystem`, `ProgramStdin`, `ProgramRandomSeeded`, `ProgramFormatBuffer`,
  `ProgramInputValues`, `ProgramOutputValues`, `ProgramCallbackValues`,
  `ProgramCallbackDepth` and `ProgramError`, and the
  collector state `Heap.Pressure`, `Heap.PressureLimit`, `Heap.Types`,
  `Heap.Roots` and `Heap.Collector`, see [GarbageCollector.md](GarbageCollector.md).
* `CxIrState.CompileErrorList`. A program with compile errors does not
  run.
* `CxIrState.CxIrStateGlobalsDeferred` and
  `CxIrState.CxIrStateGlobalInitializers`, which only the compiler reads
  while it types globals and orders their initializers.
* `CxIrState.CxIrStateGlobalConstants`, the globals a `const` declares,
  which only the compiler reads to refuse assigning them.
* `CxIrState.CxIrStateNativeNames`, the cache of built-ins found by name
  Gids, which a program rebuilds when it looks a built-in up again.
* `CXProgram.ImportPositions`, where each package imports each other
  package, which only the shadowing errors of #486 read.
* `CXProgram.ImportScoped`, the imports into scope of #487, which only
  the compiler reads. Every shorthand is compiled as `pkg.name`.
* The build tags. A program that calls an opcode from a package the
  reading build leaves out, such as `sys/os` under `nocxos`, finds no
  handler for it.
* The flags that sized the memory. The program keeps the stack, data and
  heap bounds it was compiled with.

### Built programs

`cx build` (`t8-cx-command-cx/build-command.go`) writes one executable file: the core binary
of `t7-cx-command-core`, then the serialized program with its memory and no
compression, then a 32 byte trailer, little endian.

| Offset from the trailer start | Size | Field |
|---|---|---|
| 0 | 8 | offset of the program from the start of the file, the core size |
| 8 | 8 | length of the program in bytes |
| 16 | 4 | CRC-32 (IEEE) of the program |
| 20 | 4 | trailer format version, 1 |
| 24 | 8 | magic `CXBUNDLE` |

The serialized form has no total length, so the trailer gives both the
offset and the length, and the offset plus the length plus 32 must be the
file size. `programrun.TrailerAppend` writes it and `programrun.TrailerRead`
(`t6-cx-command-programrun/trailer-append-read.go`) reads it from `os.Executable()` when the
core starts. A file without the magic is no built program, and the core
prints a message and exits with `CX_COMPILATION_ERROR`. A trailer that does
not fit the file or whose checksum fails is `FileErrorCodeContentInvalid`.

`core.Register` registers the opcodes of the core, the built-in ones,
`LibraryCall` and those of `sys/regexp`, `sys/time` and `os.Exit`
(`t4-cx-library-osopcodes`), and the system libraries the core links. A library is
linked by the build tag `cxcorelibraryfile`, `cxcorelibrarynet`,
`cxcorelibraryosproc` or `cxcorelibrarycipher`, whose file in `t7-cx-command-core` adds its register
function and its opcode switch. Every core is also built with the tag
`cxcore`, so the vm and the run start leave the net library out of a core
without `cxcorelibrarynet` (D119). `make build` builds a core for every set, named by
`buildCoreFileName`, `cx-core-file-net` for file and net. `cx build` keeps
the enabled libraries the program calls, records them in the serialized
program and appends it to the core of that set. It refuses a program that
uses any other opcode and lists them, since build tags are not recorded. The
core refuses a program that enables a library it does not link, and opens
the working directory as the sandbox when the file library is enabled. The core runs the program on vm when it
lowers and on the old loop otherwise, as `cx --executor=auto` does, and
passes its command line arguments to the program as `os.Args`. It has no
flags, so the run time flags of cx, `--executor`, `-min-heap-free`,
`-max-heap-free` and `--debug-go-stack`, take their defaults. The heap cap
of `-heap-max` is stored in the program, `Heap.Max`, so it runs with the cap
it was built with (D42).

## Opcodes

This document does not list the opcodes. The list is
`constants.OpcodeLifecycleTable` in
[t1-cx-core-opcodetable/opcode-lifecycle-table.go](../t1-cx-core-opcodetable/opcode-lifecycle-table.go), mirrored in
[opcodes.csv](opcodes.csv). Each row is an `OpcodeLifecycle` with
`Number`, `Name`, `VersionAdded`, `VersionDeprecated` and
`VersionReassignable`. The numbering and lifecycle rules are items 7 and
8 of [Conventions.md](Conventions.md).

* The named opcodes are the `OP_*` constants in the same file, from
  `OP_IDENTITY` (1) to `OP_BOOL_NOT` (133). `END_OF_NAMED_OPCODES` (134)
  and the `START_OF_*` and `END_OF_*` markers bound ranges and are not
  opcodes.
* Every live opcode has a row in `constants.OpcodeDefinitionTable`
  ([t1-cx-core-opcodetable/opcode-definitions.go](../t1-cx-core-opcodetable/opcode-definitions.go))
  with its handler, signature and typed operator form. `make
  generate-opcodes` runs t2-cx-core-opcodegen, which writes the signature,
  operator and name tables of `t1-cx-core-opcodetable/opcode-signatures_gen.go` and
  the opcode switch: `CoreOpcodeDispatch` in t5-cx-library-core, with the
  `nocxos` and `noregexp` groups in their own files, and `CxfxOpcodeDispatch`
  in t5-cx-library-graphics under the `cxfx` tag. Each case calls the handler directly,
  or, for a row whose handler is a call such as
  `cxfx.gl.Clear(uint32(%0))`, makes that call inline with the operands read
  at their offsets, which the simple GL and GLFW calls do (#432).
  Nothing registers an opcode at startup and a deprecated row has no case.
* `ast.NativeParameters` makes the parameters of a signature. A typed
  `[]T`, as the result of `string.BytesOfString`, has `Lengths` `{0}` like
  a declared slice, so a nested call result is a `TYPE_SLICE_ATOMIC`. A
  `[]und` has none, and the temporary result of `append`, `resize`,
  `insert` or `remove` in an expression such as `len(append(s, v))` takes
  the type of `s` once `s` is resolved.
* A program that embeds CX, such as the Android playground with its `app`
  functions, adds opcodes outside the table. It names each one in
  `ast.NativeNames`, gives the compiler its native through
  `ast.NativeFunctionHost` and runs it from a wrapper of `ast.OpcodeDispatch`.
  These opcodes run on the old loop only. `TestFunctionalNativeFunctionHost` in t8-cx-command-cx
  shows the three steps.
* `LibraryCall` (795, `constants.OP_LIBRARY_CALL`) has no definition row
  and no name, so no program calls it by name, and the loop runs it. The system library functions have
  their own numbers in `constants.LibraryFunctionLifecycleTable` and compile
  to `LibraryCall`. `constants.LibraryFunctionDefinitionTable` in
  t1-cx-core-opcodetable/library-function-definitions.go gives each live one its handler, vm
  form and signature (decision D96). t2-cx-core-opcodegen writes the library
  signature tables of `t1-cx-core-opcodetable/library-function-signatures_gen.go` and one
  switch per library in the package of its handlers, under that package's
  build tag, `LibraryProcessDispatch` in t5-cx-library-fileopcodes. The functions of the cipher, net and file libraries are opcodes
  instead, 796 to 875 in `OpcodeGroupCipher`, `OpcodeGroupNet` and
  `OpcodeGroupFile`, which `cipher.CipherOpcodeDispatch`,
  `cxnet.NetOpcodeDispatch` and `cxos.FileOpcodeDispatch` run (D119).
  A binary links the osproc library with `opcodes.LibraryLink`, which
  sets `ast.LibraryDispatches` for its number. Nothing registers a library
  function. See item 16 of [Conventions.md](Conventions.md).
* A renamed opcode has its new name only.
  `constants.OpcodeRenameTable` keeps the old names, and the compiler
  turns a call by an old name into a compile error that names the new one.
* The typed operators are also reachable through
  `constants.OpcodeOperatorOf(typeCode, opcode)`, which is how
  `TypedOperatorResolve` turns `add` (82) into `i32.add` (383).

Before [#297](https://github.com/skycoin/skycoin-cx/pull/297) the
numbers above `END_OF_NAMED_OPCODES` came from registration order and
moved with build tags
([#296](https://github.com/skycoin/skycoin-cx/issues/296)).

## The runtime image

`lower.Program` (`t4-cx-compiler-lower`) turns a compiled program into an
`ir.Image` (`t2-cx-runtime-ir`), the flat form that `vm.Machine`
(`t3-cx-runtime-vm`) runs, steps 4 and 5 of
[#408](https://github.com/skycoin/skycoin-cx/issues/408). cx lowers every
program after compiling it. When every function lowers it runs the image on
vm, otherwise on the old loop. `cx --executor=old` or `--executor=vm` forces
one loop, and vm fails on a program that does not lower.

* `ir.Instr` is a fixed 32 byte record. `InstrOpcode` is an `ir.Opcode`,
  `InstrA` to `InstrD` are operand byte offsets, `InstrN` and `InstrM` hold
  a size, a jump target or a function id, and `InstrAux` indexes a side
  table. Bit i of `InstrMode` adds the frame pointer to operand i.
* `ir.Opcode` numbers are dense and grouped by family, and exist only in an
  image. They are not the language opcode numbers above, which are sparse,
  fixed for serialized programs and have no number for moves, calls or
  returns. The lowering maps a language opcode to an image opcode by its
  live name.
* `ir.Func` holds the code, the frame size and the input and output slots.
  `ImageFuncs` is indexed by the slots of `CxIrState.CXFunctionMng`, so a function id is
  the same in both. A function that does not lower has no code.
* `ir.Image` holds the data segment bytes and where they start, the stack
  size, the ids of `*init` and `main`, and the line and name tables. It
  holds no pointer to an IR object.
* Three side tables serve a compiler of the image, decision D8.
  `ImageLocals` gives the offset, size, name and type of every input,
  output and declared variable of a function, from `FuncLocalFirst`, so a
  compiler can keep a variable whose address is never taken in a register
  and a debugger can name it. `ImageLocalNames` holds the names, without the
  `n:` scope prefix. `ImageReadOnly` lists the literals of the data segment
  that no instruction writes or takes the address of, which a compiler may
  read as constants.
* `CX_LINE` expressions become `ir.Line` entries, a pc where a source line
  starts. A jump target, counted in expressions by `ThenDelta` and
  `ElseDelta`, becomes a pc. A target at or past `ExpressionCount` becomes the
  final `OpcodeReturn`.
* A call becomes `OpcodeCallFrame` (zero the callee frame at the stack
  pointer), one `OpcodeCallArg` per input, `OpcodeCall`, then one
  `OpcodeCallResult` per output the caller receives, the same copies
  `stepCallRun` and `stepReturnRun` make.
* A call through `LibraryCall`, `osproc.Run` of the osproc library, does not
  lower, `ReasonLibraryFunctionOutsideSubset`. The image has no library call
  opcode (D119).
* The library opcodes that run on vm, `cipher.HashStateNew`,
  `cipher.HashStateRelease`, every function of `sys/net`, `os.Close`,
  `os.Seek`, `os.Sync`, the three of `terminal` (D142), the 25 of
  `reflect` and the three of `serialize` (D150), the 15 of `meta`
  (D151), the 35 of `cxir` (D153) and the 17 of `compiler` (D152), each
  lower to their own image opcode,
  `OpcodeCipherHashStateNew` to `OpcodeCompilerCxCompilerAstRelease`. A block at sp holds the
  inputs then the outputs, packed as `ast.NativeFunctionOf` lays them out,
  with `OpcodeCallFrame`, one `OpcodeCallArg` per input, the opcode, then
  `OpcodeCallResult` per output. A `str` input is a pointer read from the
  data segment, and an input of undefined type is a byte buffer, a `ui8`
  array lowered as its address and its byte size, two pointers that
  `OpcodeAddressOf` writes, see [Networking.md](Networking.md). They run in
  the slow path and check nothing, as the loader refuses a program that
  uses an operation the run does not enable (D119).
* A command of the host ABI with only `i64` fields has no block. The instruction
  of the command counts in `InstrN` the instructions after it: one
  `OpcodeCallArg` per input, which copies a variable to its offset in the
  struct of the command, then one `OpcodeCallResult` per output the program
  takes, which copies a field of the struct back. The inputs find their
  addresses before the command, and an output with a computed address goes
  through scratch. `ImageCheck` refuses any other list, and a jump into it. The
  loop hands these commands and the clock opcodes to `hostAbiOpcodeRun`, past
  the slow path. A command with bytes uses the block at sp.
* The opcodes `i8.rand` to `f64.rand` are the random command with the type of the
  number in `InstrM`, the range at `A` and `B` and the number at `C`. The vm
  reduces the bits as the old loop does. Only a run in the process that
  compiled the program has them, so image files and `--target=llvm` refuse them.
* A program that uses `reflect`, `serialize` or `meta` gets its type table, built by
  `ast.ReflectTableBuild`, placed before any function lowers. Without a heap
  it ends the data segment as a read only span, and with one it is
  `ImageTypeTable`, after the heap. Each reflect opcode carries the address of
  the table in `InstrAux`, and `OpcodeReflectCxTypeOfValueGet` the type
  number of its input in `InstrN`, which the compiler knows, so its input is
  not lowered. A value or buffer input of a reflect opcode takes a value of
  any type, a struct variable whose field the opcode reads or writes in place.
  A serialize opcode carries the address of the same table in `InstrAux`,
  and its value input takes a value of any type too.
* A program that uses `meta` gets the same table with room after each
  section for the records meta adds, and the table is not a read only span,
  as a meta opcode writes it in place. A meta opcode carries the address of
  the table in `InstrAux`.
* A buffer input of a cxir opcode takes a value of any type too, a
  `cxir.CxInstruction` or another struct of sys/cxir that the opcode reads
  or fills in place.
* A program that uses `compiler` gets the table with the room of `meta`,
  where the library adds the types of a parsed program at its first struct
  or function read. A compiler opcode carries the address of the table in
  `InstrAux`, and the table is not a read only span (D152).

The subset is the bool, integer and float operators, the float math of
package math but `rand`, conversions and print,
`string.PrintLine`, `printf` and `sprintf` with a str literal format, str
concatenation, equality and ordering, identity, declarations, the jumps,
`test` and calls. Anything else gives a
`lower.Failure` with a `ReasonCode`.

* An operand may index arrays, select struct fields and dereference pointers,
  the steps `FinalOffsetGet` takes. Field offsets fold into a static offset.
  An index or dereference becomes `OpcodeAddressIndex` or
  `OpcodeAddressDeref` code that writes the address to a scratch slot, and
  `OpcodeAddressLoad` or `OpcodeAddressStore` moves the value. The
  addresses are computed before a built-in runs and after a call returns, as
  in the old loop. Slice indexes and the heap are in the subset, see
  [Heap](#heap).
* The scratch is `ImageScratchSizeBytes` bytes after the heap, or after the data
  segment for an image without a heap, used by one expression at a time.
  The old loop has no scratch, so it is not compared.
* A stack operand must fit the frame of its function. The old loop lets a
  larger one, from a recursive struct type, run into the data segment.
* Taking an address, in identity or a call by reference, is
  `OpcodeAddressOf` or `OpcodeAddressPointer`, by the type tests `OpIdentity`
  and `stepCallRun` make.
* `printf` reads its format at lower time as `buildString` does. Constant text
  goes to `ImageText` and `OpcodePrintText`, each value to
  `OpcodePrintValue` or `OpcodePrintStr`. `%v` on a whole array, slice, struct
  or pointer is a print plan, see [Strings](#strings-and-print-plans).

`TestIntegrationLowerCompare` lowers every program in `tests/` and, for each one that
lowers completely, compares the memory
after the old loop and vm. `TestIntegrationExecutionRecords` checks stdout and the exit
code of both against the execution records, see
[ExecutionRecords.md](ExecutionRecords.md).

`vm.Machine` holds the memory (stack, data segment, heap, then scratch), a fixed array
of `ir.ImageCallDepthMax` frames and an output buffer, all sized before the
run. `Run` runs one entry function and returns a `vm.Stop` code and a pc,
never a string. The caller runs `*init`, then `main` in the frame after it,
as `execute.RunCompiled` does.

* `StopOutputFull` and `StopTestFailed` are resumable. The caller writes the
  output buffer, prints a failed test from the line table and
  `Machine.TestDescriptionBytes`, the str bytes read from memory, then calls `Resume`.
* A str print that does not fit the output keeps its place and stops with
  `StopOutputFull`, and the same instruction goes on after `Resume`.
* `OpcodeOutputHandOff` stops with `StopOutputFull` and `OpcodeOutputFlush`
  with the resumable `StopOutputFlush`, after which the caller waits until
  the output is written. The lowering adds a hand off after every print in
  the output modes `instant` and `thread`, and `ImageOutputMode` tells the
  caller which writer to use (decision D142).
* An index is checked against the length of its array dimension, `Aux` of
  `OpcodeAddressIndex`, with one unsigned compare, so a negative index fails
  the same compare (optimization 0007). `StopIndexNegative` is a negative
  index, `CX_RUNTIME_INVALID_CAST` as in `types.I32ToPtrCast`, and
  `StopIndexOutOfRange` an index at or past the length,
  `CX_RUNTIME_SLICE_INDEX_OUT_OF_RANGE` as for a slice. `StopAddressInvalid` is a computed address or str
  outside the stack, the data segment and the heap.
* `StopDivideByZero` and `StopStackOverflow` end the run. `printer.VmErrorPrint` prints them as
  the old loop does, the line from `ir.LineAt` and the call stack by copying
  the memory and frames into the program for `StackPrint`. `vm.StopExitCodes` gives the exit code.
* The loop has no call in it. Prints, `test`, float mod, max and min, the
  float math such as `f32.sin`, address
  dereferences, loads and stores other than 4 bytes and every address error
  return to a slow path outside the loop, which runs the instruction and
  enters the loop again. A call in the loop makes Go spill the loop state on
  every instruction, and so does a loop past the size where Go stops
  inlining the memory accessors into it.
* A run allocates nothing (`TestFunctionalRunVmAllocs`).
* `Machine.MachineImageStore` holds the images of sys/cxir in an
  `ir.ImageStore`, made by `MachineNew` with its room when the image
  enables the library (D153). `OpcodeCxirCxProgramImageRun` runs an image on
  the second machine of `vm.ImageRunner`, made at the same time, and shares
  the output buffer, so a full output or a flush of the image stops the
  first machine at that instruction, which goes on with the image after
  `Resume`. That machine has no runner, so an image cannot run another.
* `Machine.MachineCompiler` runs the opcodes of sys/compiler, a
  `vm.CompilerOpcodeRunner` cx gives the machine, since vm does not link the
  Go compiler (D152). A machine without one stops at a compiler opcode with
  `StopOpcodeInvalid`. The store is made for an image that enables
  `compiler` as for `cxir`, and `vm.ImageRunner` refuses an image that
  enables `compiler`, so its machine never needs a runner.
  `cxir.CxProgramImageRelease` frees a slot of the store, whose next image
  Gid takes the next generation.
* The memory of a machine ends with `ir.ImageCheckTailSizeBytes` zero bytes
  after the scratch, which no instruction of a lowered program reaches.

### Heap

A program that uses `append`, `len` of a slice, a slice index or an escaped
local gets a heap, `ImageHeapSizeBytes` bytes after the data segment, the heap
cap. It sits where the old loop puts its heap, `Heap.StartsAt`, so every
address and every byte the two loops write are the same. `TestIntegrationLowerCompare`
compares the stack, the data segment and the heap up to the heap pointer,
once with the default heap and once with `-heap-initial 0`, where both loops
collect after every expression that allocates.

* `lower.Program` lowers the program once without a heap. When a function
  used the heap it lowers it again with the scratch after `ImageHeapSizeBytes`
  bytes, so a program without a heap keeps its small memory, as on a
  microcontroller.
* `OpcodeAddressSliceIndexStatic` and `OpcodeAddressSliceIndex` read the
  slice object a slice variable points to and write the address of an
  element, after the index check of `finalOffsetSliceIndexes`. A negative
  index is `StopIndexNegative` and an index at or past the length
  `StopIndexOutOfRange`, the codes of the old loop.
* The compiler gives the index of a slice field, as in `t.nodes[i]`, a
  pointer step and an array step of length 0. The old loop adds the index
  unchecked and then moves into the slice object and checks it, which is the
  address and the check of `OpcodeAddressSliceIndex`, so the lowering emits
  that. A nil slice field differs: the old loop reads memory near address 0
  with no error, and vm stops with `StopIndexOutOfRange`.
* `OpcodeSliceLength` reads the length of a slice and `OpcodeStrLength` the
  size of a str. `len` of an array is `OpcodeI32Constant`, as its type gives
  it.
* `OpcodeSliceAppend` is `OpSliceAppend`, with the same capacity growth,
  object layout and copy. The type checks `OpSliceAppend` makes on every
  call are made by the lowering, and a program that fails them stays on the
  old loop. Several elements are copied to one scratch block first.
* `OpcodeHeapEscapedAllocate` is `EscapedAllocate`. The operand of an
  escaped local is a dereference of its frame slot.
* A dereference of a pointer into the heap adds `ObjectHeaderSizeBytes`, and
  taking the address of a value in a heap object takes the header off, as
  `PointerOfAddress` does. `OpcodeAddressPointer` does that when its `N` is
  set.
* `OpcodeHeapCollect` follows every expression that allocates. Past the
  pressure limit it collects and resizes the heap as `GarbageCollectorTrigger`
  does. The old loop ticks after every expression, but the pressure only
  grows at an allocation, so the two collect at the same expressions. The
  collector is the `vm.HeapCollector` the host gives the machine, which
  builds the root table from its frames, see
  [GarbageCollector.md](GarbageCollector.md#the-vm).
* An allocation past the heap cap is `StopHeapExhausted`, printed with the
  message of the out of memory error of the old loop.
* The type table of reflect lies after the heap cap, `ImageTypeTable`, as the
  heap starts where the data segment of the program ends.
* An image file holds no root table, so `cx build --target=image` refuses a
  program with a heap, and `ImageCheck` refuses a heap opcode in an image
  without one. `cx build --target=llvm` refuses it too, as the C runtime has
  no heap yet.

### Strings and print plans

A str is a pointer to an object whose payload is its bytes, in the data
segment for a literal and on the heap otherwise, as in the old loop. The
executor tells the str operations apart by image opcode, never by a name.

* `OpcodeStrEqual`, `OpcodeStrEqualByPointer` and `OpcodeStrOrdering` are
  `string.EqualityByByteValue`, `string.EqualityByHeapPointer` and
  `string.OrderingByByteValue`. `OpcodeTestStrEqual` is `test` of two strs,
  which `assert` compares by their bytes when the first input is a str.
  `OpcodeTestEqual` keeps comparing every other value by its memory.
* `OpcodeStrConcatenation` is `string.Concatenation`. It allocates the new
  str as `StrConcatSet` does, so `OpcodeHeapCollect` follows it.
* `string.ByteLength` is `OpcodeStrLength`, `string.ByteIndexOfFirstSubstring`
  is `OpcodeStrIndex`, and `string.ParseDecimalI32`, `string.ParseDecimalI64`
  and `string.ParseFloatF64` are `OpcodeStrParseI32`, `OpcodeStrParseI64`
  and `OpcodeStrParseF64`. Text that does not parse is `StopStrParseInvalid`,
  the code and message of the old loop.
* `string.BytesOfString` is `OpcodeSliceOfStr`, a new `[]ui8` whose capacity
  is its length, or a nil slice for an empty str, as `OpStrBytesOfString`.
* `string.SubstringByByteRange` writes its range to the format buffer with
  `OpcodeFormatSubstr`, after the range check of `OpStrSubstr`, and
  `i32.str` and `i64.str` write the decimal text with `OpcodeFormatValue`.
  `OpcodeStrOfFormat` then makes the str, as for `sprintf`.
* `sprintf` lowers as `printf`, its pieces going to `OpcodeFormatText`,
  `OpcodeFormatValue`, `OpcodeFormatStr` and `OpcodeFormatPlan`, and then
  `OpcodeStrOfFormat` makes the str. The pieces are written where the
  payload of the next heap object goes and only counted past the heap cap,
  so the format buffer is not a Go slice that grows. `OpcodeStrOfFormat`
  allocates the object around them and keeps them when the heap grows,
  leaving the bytes `StrBytesSet` would leave. Its output address is
  computed before the pieces, as the old loop computes it before it runs.
* `%v` of a whole array, slice, struct or pointer is a print plan, the nodes
  of `ir.PrintPlanKind` that `PrintableValueAppend` walks for the type of
  the value, built at lower time and kept in `ImageText`.
  `OpcodePrintPlan` and `OpcodeFormatPlan` follow the plan from the address
  of the value and print what the old loop prints, with the same checks
  against the end of memory. A struct a field points back to is a
  reference to its node. A print longer than the room in the output stops
  with `StopOutputFull` and prints the rest after the caller drains it.
* A program that prints a plan gets a heap, so image files and
  `--target=llvm` refuse it, and `--target=llvm` refuses the other str
  opcodes, which have no native form yet.

### Host calls

The calls the micro agents make to the host run on vm outside the fast loop.
Each is its own image opcode, and the fast loop does not change.

* `time.UnixNano` and `time.UnixMilli` are `OpcodeTimeUnixNano` and
  `OpcodeTimeUnixMilli`, which read the host clock as the old loop does.
  `os.Exit` is `OpcodeOsExit`, which stops with `StopProgramExit`. The host
  writes the output and ends the run with its code, also from `*init`.
  These three are the host opcodes, `ir.OpcodeHost`, and
  `cx build --target=llvm` refuses them.
* `os.Create`, `os.ReadAllText`, `os.WriteStr`, `os.WriteUI8Slice` and
  `os.Remove` are library opcodes on the block at sp. They clean the path
  as the old loop does and run a host command on `MachineHostProvider`.
  `OpcodeFileReadAllText` writes its str to the heap. A failed read leaves
  the str output as it was, because the lowering copies the value of the
  variable into the block before the call.
* `osproc.Run`, called through `LibraryCall`, is `OpcodeOsprocRun`.
  `MachineProgramRun` runs it, which the host sets from
  `CXProgram.ProgramOsprocRun`, the function the old loop runs. It has no
  language opcode of its own, so an image file or a cxir run refuses it.
* `os.Args` is filled by `Machine.ArgumentsWrite` after `*init` and before
  `main`, as `osArgsWrite` fills it, when the image has a heap. An image
  without one never reads it.

### Old loop operators

A program that calls `sys/gl`, `sys/glfw`, `sys/js`, `os.Open` or a similar operator
with no vm form used to run whole on the old loop. Now a run in the process
that compiled the program lowers such a call to `OpcodeOldLoopOperatorRun`,
and the rest of the program runs on vm.

* `lower.ProgramWithOldLoopOperators` lowers an operator of the file, graphics
  or clock library, or a registered function without a vm form, to
  `OpcodeOldLoopOperatorRun` with `InstrN` the index of its atomic operator,
  followed by `OpcodeHeapCollect`.
  `programrun.ExecutorLowerWithOldLoopOperators` uses it for
  `--executor=auto` and `vm`. `cx build`, cxir and `--target=llvm` use
  `lower.Program`, and `ImageCheck` refuses the opcode, as an image file has
  no program whose old loop could run it.
* The image keeps the memory layout of the old loop: the same stack size,
  data segment and heap start, and frames at the same addresses. So the slow
  path of vm calls the step of the old loop, `ast.AtomicOperatorNativeRun`,
  with the frame pointer of vm. It computes the operands as the old loop
  does, through indexes, fields, dereferences and globals, and the handler
  runs unchanged on `prgrm.Memory`, which is the memory of the machine for
  the call.
* The heap pointer, size and pressure go to `prgrm.Heap` before the call and
  back after it, so a str or slice the handler allocates with
  `SequenceAllocate` lands on the heap of vm. Nothing collects inside the
  call. The `OpcodeHeapCollect` after it collects at the same point as the old
  loop, with the frames of vm as roots.
* A callback the operator makes, such as a key callback of `glfw.PollEvents`,
  runs on the old loop with its frame at the stack pointer of vm, as
  `interpreter.Callback` runs it. It reads and extends the type table in the
  memory of vm, which `ExecutorVmRunMachine` gives the reflect, serialize and
  meta libraries of the old loop for the run, and the images of sys/cxir.
* A runtime error or a panic in the handler stops vm with
  `StopOldLoopOperatorFault`, and the error the old loop recorded prints at
  the line of vm with its code. `os.Exit` and a stop request in a callback
  stop vm as they do on vm.
* Output vm buffered is written before the call, so what the operator or a
  callback writes comes after it.

### Function values

A function value is an i64 that holds the `CXFunctionGid` of a declared
function, 0 for nil (skycoin-cx#895). `f(x)` compiles to a native of
opcode 1042, `FunctionValueCall`, whose inputs are `f` and the inputs of
its type.

* The old loop reads the gid, checks it against the function arena with
  `ast.FunctionValueTarget` and calls the function as a direct call would.
  A zero or stale gid stops the run with `call of a nil function value`.
* `lower.ProgramWithOldLoopOperators` lowers the call to
  `OpcodeFunctionValueCall`, with `A` the slot of the value and the inputs
  copied to the parameter slots that every function of the same signature
  shares. Two functions of that signature with other slots fail the
  lowering with `ReasonCalleeLayout`. vm runs the opcode on its slow path:
  it reads the gid, checks the slot of the function, pushes a frame as
  `OpcodeCall` does and stops with `StopFunctionValueNil` for a bad gid.
* `lower.Program`, used by `cx build`, cxir and `--target=llvm`, fails with
  `ReasonFunctionValueCallImage`, and `ImageCheck` refuses the opcode, as an
  image keeps no table of gids to call through.

### Constant size

Every record the vm reads while it runs has a size fixed before the run
([#418](https://github.com/skycoin/skycoin-cx/issues/418)). `ir.Instr` is
32 bytes and `vm.Frame` 12, and the build fails when either changes. The
frames are a fixed array of `ir.ImageCallDepthMax`, and the memory and output
buffer are sized by `MachineNew`. The sizes are checked when the program is
built or loaded, never per instruction.

The old loop still reads compiler records. Each field it reads that is a
slice, map or pointer has a `// VIOLATION VMSIZE-nnn` comment, and
`make check-vmsize` fails when the comments and `vmsize-codes.txt` differ,
so the list only shrinks. A code closes when the old loop stops reading the
field or the program runs on vm.

| Code | Status | Field |
| --- | --- | --- |
| VMSIZE-001 | fixed | `CXCall.Function` is a `CXFunctionGid` |
| VMSIZE-002, 003 | open | `CXAtomicOperator.Inputs`, `Outputs` |
| VMSIZE-004, 005, 007, 013, 018 | fixed | names are `StringGid` |
| VMSIZE-006 | open | `CXStruct.Fields`, the operand list |
| VMSIZE-008, 009 | open | `CXFunction.Inputs`, `Outputs`, `Expressions` |
| VMSIZE-010, 021, 024 | off the run path | `CXFunction.LocalVariables`, `CXArgument.DeclarationSpecifiers`, `Inputs`, `Outputs` |
| VMSIZE-011, 036 | fixed | file names are `SourceFileGid`, `CXLine.LineSourceTextGid` a `StringGid` |
| VMSIZE-012 | open | `CXFunction.ListOfPointers`, `ListOfSlots`, the GC roots |
| VMSIZE-014, 015 | open | `CXTypeSignatureArray.Lengths`, `Indexes` |
| VMSIZE-016, 017 | open | `CXTypeSignatureStruct.Fields`, `StructType` |
| VMSIZE-019, 020, 022, 023, 025 | open | `CXArgument.Lengths`, `DereferenceOperations`, `Indexes`, `Fields`, `StructType` |
| VMSIZE-026, 027 | open | `CXValue.TypeSignature`, `Expression` |
| VMSIZE-028 | fixed | `CXProgram.Memory` is allocated once for the heap cap before the run (D42) |
| VMSIZE-029 | open | `CXProgram.CallStack`, a slice sized once before the run |
| VMSIZE-030, 031 | open | the arenas and `CxIrState` managers |
| VMSIZE-032, 033, 034 | off the run path | `CXProgram.Packages`, `ProgramError`, `ProgramInput`, `SysInitExpressions` |
| VMSIZE-035 | open | `CXPackage` maps and `Globals`, read at the start of a run and by aff |
| VMSIZE-037, 038 | fixed | opcodes run through the generated switch and tables |
| VMSIZE-039 | fixed | the operand buffers are sized by `RunBuffersPrepare` |
| VMSIZE-040 | open | `DereferenceStruct.arg` |

### The image check

vm trusts its image: an operand, a jump or a call outside the image would
make Go panic. `ir.ImageCheck` is the loader check of an image that did
not come from the compiler, which `cx-core-image` runs on every file and
`cxir.CxProgramImageRun` on every image (decision D153). It allocates
nothing and refuses an image when

* the data segment starts inside the stack, or the memory passes 4 GiB,
* an entry is no function with code, a frame is larger than the stack, or
  the lines or variables of a function lie outside their tables,
* an opcode is `OpcodeInvalid` or past the last, a function does not end
  with `OpcodeReturn` or `OpcodeJump`, or a jump leaves its function,
* a call or a library opcode has no `OpcodeCallFrame` before it in its
  block, a block being the code between jump targets, the frame does not
  hold the callee, or an argument or result lies outside that frame,
* an operand lies outside the frame of its function or the memory. An
  operand of N bytes must fit, and a scalar operand needs its first byte
  inside, as the tail after the scratch holds the rest,
* a print reads text outside `ImageText`, or a library opcode is not in
  `ImageOperationsEnabled` (D119).

`ir.ImageCheckNames`, which `cx-core-image` runs as well, checks that every
line and variable names an entry of its name table, which only an error
message reads. An image of sys/cxir keeps its names as name Gids of its
`ir.ImageStore`, not in the string tables of `ir.Image`, so the run path of
the library has no string (D139).

Every program of `tests/` that lowers passes both.

Two programs behave differently on purpose. At the call depth limit the old
loop crashes with an index out of range in `ast.RuntimeError`, and a runtime
error in `*init` crashes it because `sysInitRun` has no recover. vm
prints a stack overflow or runtime error for both.

## Known oddities

* A user function named like a named opcode, for example `add`, is never
  called. The call compiles to the built-in
  ([#294](https://github.com/skycoin/skycoin-cx/issues/294)).
* Serialization used to depend on map order and could move functions
  between packages on a round trip. It is now in key order
  ([#186](https://github.com/skycoin/skycoin-cx/issues/186),
  [#250](https://github.com/skycoin/skycoin-cx/issues/250)).
* Native operators were described by shared `CXArgument` values, and
  `CXTypeSignatureRepresentationOfCXArgGet` wrote one program's indexes
  into them, which broke the next REPL program
  ([#174](https://github.com/skycoin/skycoin-cx/issues/174), closed).
  Each expression still gets its own copy of the native function in
  `CXFunctionMng`.
* Pointers to slices are only partly modelled. There is
  `TYPE_POINTER_SLICE_ATOMIC` but no pointer to a slice of structs, which
  stays a `TYPE_CXARGUMENT_DEPRECATE`. A `*[]str` is a
  `TYPE_CXARGUMENT_DEPRECATE` too, and `OpIdentity` and the vm lowering test
  for it with `CXArgumentStringSlicePointer` so `p = &s` takes its address.
* `FinalOffsetGet` decides whether an offset is in the frame by comparing
  it with `Stack.Size`, not by a flag on the operand.
* The line marker before the `jmp` of an `if` carries the line of the
  closing brace, line 9 in the worked example, because
  `SelectionExpressions` runs when the whole statement is reduced.
* `ast.ToString` walks `CXProgram.Packages` and `CXPackage.Functions` as
  maps, so `cx -ast` prints functions in a different order from run to
  run.
* `CX_ARGUMENT`, the `TYPE_ARRAY_STRUCT` to `TYPE_SLICE_POINTER_COMPLEX`
  signatures and `OP_ABS_JMP` are defined but never produced by the
  compiler.
* Several fields still hold Go pointers instead of arena indexes, and the
  getters return pointers into arenas that `append` can move. See
  [ObjectModel.md](ObjectModel.md)
  ([#299](https://github.com/skycoin/skycoin-cx/issues/299)).
