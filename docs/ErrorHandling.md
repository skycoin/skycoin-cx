# Error handling

Every failure in this module is one of two classes. A failure the program
cannot prevent is class A and is returned to the caller. Every other failure
is class B and crashes the process at once. Nothing recovers from a crash.

The error design and its phases are in skycoin/skycoin-cx#196.

## Class A, environmental failures

A failure of something outside the program's control. A path that does not
exist, a file that cannot be opened, read or written, a database that is
locked, a connection that is refused or drops, a peer that sends bad data.
These can fail in a correct program, so the library handles them and the
caller decides what to do.

An operation that can fail this way returns a pointer to its module's error
struct, nil on success. It does not return the Go `error` interface.

### Error structs

Errors are plain structs. There is no interface, and there is no shared
error package that every module imports.

Each module or system area defines its own error struct in its own package.
`FileError` in `t0-cx-library-driver/t1-cx-runtime-sandbox` is the only class A struct so far, see
[Error records today](#error-records-today). Its fields are

- the failure code, a specific code for each failure,
- the operation code, which operation failed,
- the error string, the message,
- any context fields the area needs, such as a path or an address.

```go
// in t0-cx-library-driver/t1-cx-runtime-sandbox, next to the file calls
type FileErrorCode uint32
type FileOperationCode uint32

const (
	FileErrorCodeNotFound         FileErrorCode = 1001
	FileErrorCodePermissionDenied FileErrorCode = 1002
)

const (
	FileOperationOpen   FileOperationCode = 1501
	FileOperationCreate FileOperationCode = 1502
)

type FileError struct {
	FileErrorCode      FileErrorCode
	FileErrorOperation FileOperationCode
	FileErrorReason    FilePathReason
	FileErrorMessage   string
	FileErrorPath      string
}

func FileOpen(path string) (*os.File, *FileError)
```

```go
file, fileError := workdir.FileOpen(path)
if fileError != nil {
	if fileError.FileErrorCode == workdir.FileErrorCodeNotFound {
		...
	}
}
```

Each module owns its failure codes and operation codes as constants next to
its struct. Each failure has its own code and each operation has its own
code. The constants are prefixed by their area, `FileErrorCode*` for failures
and `FileOperation*` for operations.

Because each module defines its own struct and codes, a module imports no
other package to report an error, and no package changes tier. The codes stay
unique across the whole module through the code ranges below.

### Code ranges

Each area has a block of 1000 codes. Failure codes use the lower half of the
block and operation codes the upper half, so a code alone names its area.
A new area takes the next free block and is added here in the same change.

| Block | Area | Struct | Package | Status |
|---|---|---|---|---|
| 0 - 999 | CX exit and runtime codes | none, `CX_*` constants | `t0-cx-core-valuetypes` | exists |
| 1000 - 1999 | Files | `FileError` | `t0-cx-library-driver/t1-cx-runtime-sandbox` | exists |
| 2000 - 2999 | Paths and the working directory | `PathError` | `t0-cx-library-driver/t1-cx-runtime-sandbox` | planned |
| 3000 - 3999 | Networking | `NetworkingError` | `t4-cx-library-netopcodes` | planned |
| 4000 - 4999 | Package store database | `PackageStoreError` | `t0-cx-tools-packagestore` | planned |
| 5000 - 5999 | Package loader | `PackageLoaderError` | `t1-cx-tools-packageloader` | planned |
| 6000 - 6999 | LZ4 compression | `LZ4CodecError` | `t0-cx-core-compression` | planned |
| 7000 - 7999 | Compiler | `CompileErrorRecord`, held as a list | `t3-cx-core-ast` | exists |
| 8000 - 8999 | Program table lookups | `CXProgramLookupError` | `t3-cx-core-ast` | exists |
| 9000 - 9999 | Host command decoding | `RecordErrorCode` | `t0-cx-runtime-hostcommand` | exists |

A planned struct does not exist yet. Its block and name are reserved for the
phases of #196. Until then those packages return a Go `error` or an error
string.

In the block starting at B, failure codes run from B+1 to B+499 and operation
codes from B+500 to B+999, so files use 1001 to 1499 and 1500 to 1999. No
check enforces the blocks yet, see #270.

Pick the struct in this order.

1. Use the module's error struct whenever possible.
2. A module may add a more specific error struct for a situation that needs
   special handling, for example one that returns a list of errors, such as
   every compile error of a program.
3. A generic error, such as Go's `error`, may exist, but it is not used where
   a module or system error exists or is required.

### Wrapping at the module boundary

The file and network libraries of Go, and vendored packages, return Go
`error` values. The module that calls them wraps each one into its own struct
right where it is received, at the module boundary, with the failure and
operation codes and the message. No Go `error` crosses the boundary.

Only a binary's `main` turns a class A error into an exit code.

## Error records today

Five error records exist.

- `FileError` in `t0-cx-library-driver/t1-cx-runtime-sandbox/file-error-code.go` is the class A struct for file
  calls. Its failure codes are `FileErrorCodeNotFound` (1001) to
  `FileErrorCodeContentInvalid` (1007), a file whose content is not in the
  expected format such as a damaged `cx build` trailer. 1008
  `FileErrorCodeResourceNotOpen`, 1009 `FileErrorCodeCommandInvalid` and 1010
  `FileErrorCodeEndOfFile` appear only in host command results (T55b,
  docs/Sandbox.md). Its operation
  codes are `FileOperationOpen` (1501) to `FileOperationDirectoryList` (1511).
  `FileErrorWrap` wraps a Go error of another package at its boundary.
- `CompileErrorRecord` in `t3-cx-core-ast/compile-error-list.go` holds one compile error.
  Its fields are `CompileErrorRecordCode`, `CompileErrorRecordFile`,
  `CompileErrorRecordLine`, `CompileErrorRecordColumn`, 0 when unknown, and
  `CompileErrorRecordOperands`. The code is a `CompileErrorCode` from
  `CompileErrorCodeText` (7001) to
  `CompileErrorCodeReturnValueType` (7059). 7009
  `CompileErrorCodeRedeclaredBlock` is a name a package declares twice, as
  two of a type, a function and a global or twice as one of them, whose
  operands give the first declaration. 7041 is
  `CompileErrorCodeGotoLabelMissing`, a goto to a label that does not exist,
  7042 a slice built-in argument or result of the wrong type, 7043
  `CompileErrorCodeCallResultCall`, a call of a call result such as
  `f() ()`, 7044 `CompileErrorCodeMethodResultMissing`, a method with no
  output used as a value, 7045 `CompileErrorCodeAssignmentCount`, a
  multiple assignment whose targets and values differ in number, 7046
  `CompileErrorCodeArrayLiteralLength`, an array literal with more elements
  than its length, 7047 `CompileErrorCodeStructLiteralFieldRepeated`, a
  struct literal that names a field twice, 7048
  `CompileErrorCodeImportGuiBuildMissing`, an import of `sys/gl`, `sys/glfw`,
  `sys/al` or `sys/gltext` in a cx built without the cxfx tag, 7049
  `CompileErrorCodeLiteralElementType`, an elided literal element that does
  not fit its element type, such as `{1}` in a `[]i32`, 7050
  `CompileErrorCodeStructLiteralFieldNames`, an elided struct element that
  does not name its fields, such as `[]Point{{1, 2}}`, and 7051
  `CompileErrorCodeSliceLiteralElementType`, a slice literal element of the
  wrong type, such as `u` of type `U` in `[]T{u}`. 7052
  `CompileErrorCodeSyntax` is a syntax error, whose operand names the
  unexpected and the expected tokens, 7053
  `CompileErrorCodeDereferenceNonPointer` a `*x` of a non-pointer `x`, 7054
  `CompileErrorCodeMethodRedeclared` a method declared twice, and 7055
  `CompileErrorCodeImportFailed` an import of a package that cannot be
  loaded, whose members then report nothing more, 7056
  `CompileErrorCodeMethodReceiversMultiple` a method with more than one
  receiver, at the second, 7057 `CompileErrorCodeMethodPointerValue` a
  pointer method called on a value that is not addressable, such as
  `T{}.p()`, 7058 `CompileErrorCodeArrayLiteralElementType` an array
  literal element of the wrong type, at the element, and 7059
  `CompileErrorCodeReturnValueType` a value of the wrong type returned as
  the unnamed result of `func f() T`. 7062
  `CompileErrorCodeFunctionResultMissing` is a call of a function with no
  results used as a value. 7065 to 7070 are the `global` statement of #486:
  7065 `CompileErrorCodeGlobalUndeclared`, `function 'f' uses global
  'counter' without declaring it`, at the first use, 7066
  `CompileErrorCodeGlobalDeclaredUnused`, a declared global the function
  does not use, 7067 `CompileErrorCodeGlobalDeclarationPlacement`, a
  `global` statement after another statement or in an inner block, 7068
  `CompileErrorCodeGlobalDeclarationMissing`, a name that is not a global
  of its package, 7069 `CompileErrorCodeGlobalDeclarationPackageMissing`,
  a `pkg.name` whose package is not imported, and 7070
  `CompileErrorCodeGlobalDeclarationRepeated`, a global declared twice in
  one function. 7071 to 7075 are shadowing, a local, parameter, result or
  `:=` name that hides another name, `'x' shadows global declared at
  main.cx:3:5`. Their operands are the name and the position of the other
  declaration, and the code names what it hides: 7071
  `CompileErrorCodeShadowGlobal`, 7072 `CompileErrorCodeShadowImport`, an
  imported package, 7073 `CompileErrorCodeShadowFunction`, 7074
  `CompileErrorCodeShadowType` and 7075 `CompileErrorCodeShadowVariable`, a
  variable of an enclosing block.
  7076 to 7079 are the imports into scope of #487. 7076
  `CompileErrorCodeImportMasking`, `'Distance' masks the name imported at
  main.cx:3:16`, is a local, parameter, result, global, function, type,
  imported package or name of another import that has a name an import
  brings into scope. It is at that name, and its operands are the name and
  the position of the import. 7077 `CompileErrorCodeImportMaskingWarning`
  is the same in a function under `//cx:masking warning`. It prints as
  `warning:` and does not fail the build, `CompileErrorCodeWarning` names
  it and `CXProgramCompileErrorCount` leaves it out. 7078
  `CompileErrorCodeImportFormInvalid` is a name listed twice or a word other
  than `file` before an import, and 7079 `CompileErrorCodeImportNameUnknown`
  a listed name that is not a global, function or type of the package.
  7080 `CompileErrorCodeFunctionReferenceInput` is an argument that does
  not name a function where an opcode takes a function reference, such
  as the callback of `glfw.SetKeyboardCallback` (#432). 7081
  `CompileErrorCodeMethodReceiverType` is a method receiver that is not a
  struct or a pointer to one (#515). 7082
  `CompileErrorCodeAffordanceInvalid` is an aff literal with an unknown,
  repeated or misplaced clause or a name the clause does not find (#500).
  A package that loads but has compile errors
  prints them with the errors of the program and fails like an import
  that cannot be loaded, without an error at the import. 7000 is
  `CompileErrorCodeNil` and `CompileErrorCodeEnd` is one past the last code.
  The records are kept in a `CompileErrorList` in `CxIrState.CompileErrorList`.
- `RuntimeErrorRecord` in `t3-cx-core-ast/runtime-error-record.go` holds the runtime error of the
  old loop in `CXProgram.RuntimeError`. Its code is a `CX_RUNTIME_*` or
  `CX_ASSERT` exit code from `t0-cx-core-valuetypes`, and it also keeps the panic value,
  the call stack position and the expression index.
- `CXProgramLookupError` in `t3-cx-core-ast/cx-program-lookup-error.go` is a
  failed lookup in a table of the program, a `CXProgramLookupErrorCode` from
  8001 and the index. The program getters return it or panic with it, and its
  `Error` method builds the text only when it is printed (#412).
- `Refusal` of [cx-chain](https://github.com/skycoin/cx-chain), in `cx-chain.state/refusal-code.go`, is a chain spec, state, call
  or log entry that a node refuses, a `RefusalCode` and a message. A peer
  can send any of them, so they are returned and never panic. The codes
  are `RefusalCodeSpec` (2001) to `RefusalCodeRecursion` (2008), and 2009
  `RefusalCodeCallNotListed` is a call to a function that the `[calls]`
  section of the chain spec does not list. They sit in the block planned
  for paths, which moves when `PathError` is added. The table of every
  code is in docs/Chain.md of cx-chain.

The two records are described in [CX programs](#cx-programs) below.

## Class B, everything else

A failure that cannot happen in a correct program. These are bugs, so they
crash with a strict assert and nothing handles them.

- Precondition violations. A function is called with input that breaks its
  contract, such as a nil program, a negative count or an unknown opcode.
- Invariant violations. A state that must always hold does not, such as a
  stack pointer below its frame or a type code outside the table.
- Postcondition violations. A function's result breaks its contract.
- Mathematical violations. Division by zero, an index out of range, an
  overflow the operation forbids.
- Impossible states. The default case of a switch over every known value, or
  an internal lookup that cannot fail, such as finding a package the compiler
  has just added.

A class B failure is never returned as an error value, never logged and
carried on from, and never turned into a default value.

## Naming

Generic names are banned. Error structs, their fields, methods and code
constants use verbose, lexicographically prefixed, Java style names, so
related names sort together.

- An error struct is named for its area, `<Area>Error`, for example
  `FileError`. A more specific struct keeps the area prefix, so an import
  cycle error of the planned package loader struct would be
  `PackageLoaderImportCycleError`.
- Failure constants are `<Area>ErrorCode<Failure>` and operation constants
  `<Area>Operation<Operation>`, for example `FileErrorCodeNotFound` and
  `FileOperationOpen`. Their types are `<Area>ErrorCode` and
  `<Area>OperationCode`.
- Methods, where a struct needs any, are named `<Noun><Verb>` or
  `<Noun><Noun><Verb>`, such as `ErrorCodeGet` or `ErrorMessageFormat`. No
  error struct has methods yet.
- `Error`, `Unwrap`, `Code`, `Is`, `As` and any other one word generic
  method name are banned on error structs.
- No interface for errors. There is no `Coded` interface. Each caller names
  the concrete struct it handles.
- Errors are not built with `errors.New` or `fmt.Errorf`.

## Nil on success

An operation that succeeds returns a nil error struct pointer. A non-nil
pointer always means failure, and its fields are always filled in. There is
no zero value error struct that means success.

## Asserts

Package `t0-cx-core-assert` (package `assert`) holds the class B checks.

```go
assert.PreconditionTrue(condition bool, message string)
assert.InvariantTrue(condition bool, message string)
assert.PostconditionTrue(condition bool, message string)
assert.Unreachable(message string)
```

```go
func StackFramePop(prgrm *CXProgram) {
	assert.PreconditionTrue(prgrm.CallStackTop > 0, "pop of the entry frame")
	...
}
```

A failed assert prints to stderr

```
assert failed: precondition violated at /path/t3-cx-core-ast/stack.go:42: pop of the entry frame

goroutine 1 [running]:
...
```

and ends the process with `os.Exit(assert.ExitCode)`, which is 3, the
same value as `CX_INTERNAL_ERROR`.

The assert calls `os.Exit` rather than `panic`. A panic can be caught by any
`recover` on the stack, including the ones in vendored code that wraps a
callback, and it runs every deferred function on the way out. `os.Exit` cannot
be caught, so a violation can never be hidden, and the output is the same in
every caller. Deferred functions do not run, which is what no recovery means.

The message says what was violated in terms of the code, not what the user
should do. The file, line and stack come from the assert.

## No recover

No code in this module calls `recover`. A test that needs to see a crash runs
the crashing code in a subprocess and checks its exit status and stderr, as
`t0-cx-core-assert/assert-condition-crash_test.go` does. `t1-cx-tools-programtest` already runs CX programs
this way.

`make check-recovers` fails on a `recover(` call outside `vendor/`. The sites
that still break the rule are listed in `recover-allowlist.txt`, which only
shrinks.

## Panics

A Go `panic` is not used to report an error. The existing panics are converted
in the phases of #196. A panic used as a class B check becomes an assert, and
a panic that reports a class A failure becomes a returned error struct.

`make check-panic` fails on a `panic(` call outside tests and vendor
directories. The files that still panic are listed in `panic-allowlist.txt`
with their count and the reason they remain, and the list only shrinks.

An assert ends the process with `os.Exit`, so a failure that a program, its
source or a host input can cause is a returned error, a CX runtime error or a
compile error instead. `make check-assert` fails on an assert call outside
tests, vendor directories and `t0-cx-core-assert`, with the remaining calls in
`assert-allowlist.txt`, which only shrinks.

## CX programs

The same two classes apply to a running CX program.

Class B failures in a CX program crash it. Division by zero, an index out of
range, a failed cast, stack overflow and heap exhaustion print the CX file and
line, the CX call stack and the message to stderr, then end the process with
the matching `CX_RUNTIME_*` exit code. The CX `assert`, `test` and `panic`
builtins do the same with `CX_ASSERT` or `CX_PANIC`. This holds under the REPL
and any embedding host too.

The call stack prints every argument of every expression in each frame,
including locals whose declarations have not run yet and whose stack slots
still hold an earlier value. A value whose index is out of range prints
`<index out of range>`, and a str, slice or pointer that leads outside program
memory prints `<invalid address>`, so the dump never panics.

A call into a system library that the run did not enable ends the program in
the same way. It prints `CX_RUNTIME_LIBRARY_DISABLED` with the message
`library <name> is not enabled, enable it with --enable=<name>` and exits with
`CX_RUNTIME_LIBRARY_DISABLED` (12). A program that uses an operation of the
file, net or cipher library that the run does not enable is refused before
it runs, with no source position (D119). For `osproc.Run` the sandbox check of
the old loop raises an `ast.RuntimeLibraryDisabled`. See the System libraries section of
[LanguageGuide.md](../LanguageGuide.md#system-libraries).

A compile error is data too. The compiler appends a `CompileErrorRecord`, a
`CompileErrorCode`, a `SourceFileGid`, a line, a column and up to four
`StringGid` or integer operands, to `CxIrState.CompileErrorList` without
building text. The column is that of the lexer token the parser is at, which
the rules of identifiers, literals, calls and statements set to where they
start, and `CXArgumentDebug` and `CXLine` keep it.
`printer.CompileErrorsPrint` prints the records through a table of
formats indexed by the code when compilation returns, as
`error: file:line:column`, sorted by file, line and column with an identical
record printed once. A syntax error is a record too, and stops the parse of
its file only. After errors of the preliminary stage other than syntax
errors the bodies are compiled as well, and an error that stage recorded is
not recorded again. Only an unterminated string still calls
`CXProgramCompileErrorExit`, which prints through the printer the program
registered and exits, see #413. A value whose error is recorded, such as `y`
in `y := noout()` or the result of a missing method, is declared with the
type `types.INVALID`, and the checks skip an expression that uses one. A call
of a missing function, native or package member calls a stand in that takes
any inputs and returns one `types.INVALID` result. A Go error
or lexer message that has no code of its own is the operand of
`CompileErrorCodeText`.

A runtime error is data until the run has returned. The old loop records the
exit code, the panic value and the call stack position in a
`RuntimeErrorRecord` in `CXProgram.RuntimeError`, and vm returns a `Stop`. Package
`t4-cx-runtime-printer` then prints the text and the caller exits with the
code, see #413. The old loop raises a runtime error with
`ast.RuntimeFaultRaise`, which records it, and the opcode returns. The loop
checks the record after every step and returns, so a fault never unwinds by
panic. The one recover, `ast.RuntimeError` at the run boundary, is a last
resort backstop: a Go panic that reaches it is a bug, and it is recorded
with `RuntimeErrorRecordBackstop` set so that a chain node keeps running.
`TestFunctionalRuntimeFaultRaised` checks that no fault class reaches it.

Class A failures in a CX program are returned to it. A CX library call that
touches a file, a path or the network, such as `os.Open`, `os.ReadStr`,
`os.Create` or the `tcp` package calls, returns an error value as one of its
results, and the CX program checks it. Today the `os` calls return a success
`bool` or an invalid handle and the `tcp` calls an error string. The phases
of #196 give each of them a coded error value.
