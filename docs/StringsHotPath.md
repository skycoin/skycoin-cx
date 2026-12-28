# Strings on the run path

## Purpose

The interpreter uses no string operations on its run path, only fixed size
integers and Gids (#407, #411 rule 5). Strings appear at the boundaries:
error text, printing, and the Go and OS calls of the system libraries. This
document defines the STRHOT codes of #412 that mark every string operation
the old loop can still reach, and the check that keeps the list complete.

## The run path

The run path is `RunCxAst` in t4-cx-runtime-interpreter and every opcode handler, a
function with the `OpcodeGoFunction` signature, and every `ProviderCommandRun`
method, which the host opcodes call through the `hostcommand.Provider`
interface (docs/Sandbox.md), followed through static calls into this module.
`t0-cx-tools-strhot` type checks the packages of the `cx` build with the
default tags and walks those calls. Interface calls and
function values other than handlers are not followed, and neither are calls
into a reporter, see [Reporters](#reporters). t5-cx-library-graphics is built
only with `-tags cxfx`, and its codes have the status `cxfx`, open in that
build only. `./check-strhot.sh -tags cxfx` checks it (#432).

A string operation is a comparison, concatenation, switch, index, slice or
range on a string, a conversion between a string and bytes, a lookup in a
map keyed by strings, a call into `fmt`, `strings`, `errors` or `log`, and a
call that passes or returns a string. A constant expression, `panic` of a
constant and `errors.Is`, `errors.As` and `errors.Unwrap`, which compare error
values and build no text, are not operations.

## Codes

[strhot-codes.txt](../strhot-codes.txt) lists one code per function with its
class and status. A code keeps its number. A new finding takes the next
free number, and a fixed one is marked removed, never deleted.

- `I`, every instruction, success path.
- `O`, every run of that opcode, success path.
- `P`, printing a value, the print and printf opcodes and the stack dump.
- `E`, only on a failure branch: the text of a panic, an assert or an error.
- `B`, a boundary. The string goes to Go, the OS or compiler code that an
  opcode runs: file and process opcodes, regexp, tcp, the CPU
  profile, read and serialize.

No code is open. Every string operation left on the run path is a `boundary`
code, see [Boundaries](#boundaries), and a new one is fixed or becomes one. The str to f32 and f64 opcodes parse with
t0-cx-runtime-floatparse, a port of strconv.ParseFloat that reads bytes and
returns the same bits and errors (D92). Printing appends to the format buffer
of the program, names viewed from the string pool and the byte tables of the
type, built-in and library function names, and numbers with
`strconv.Append*`.

Each site has a comment naming its code and class, either directly above
its statement or above its function, which then covers every site in it.

```go
// VIOLATION STRHOT-234: E, error or assert text, built on a failure branch only, #412.
func (cxprogram *CXProgram) CXArgGet(index CXArgumentIndex) *CXArgument {
```

## Boundaries

D139 sets how the system libraries hold text. Each library has one state
struct, a single global, that holds managers with fixed size slots in a
backing array, like the managers of t3-cx-core-ast. A string field is a
`stringpool.StringGid`, never a Go string, and every allocation names the
pool it goes to. The pool keeps the bytes of every string in one arena with
the offset and length of each slot, and finds a string by a hash table over
those bytes, so interning takes no Go string either.

An opcode passes Gids, fixed structs and byte views of program memory. A Go
string exists only at the call into Go or the OS that takes one, such as
`os.Root.Open` or `net.Dial`. It is a view of the pool or program bytes made
with `unsafe.String` and held for that call only, so it does not allocate.
That call keeps its VIOLATION comment and its code has the status
`boundary` in strhot-codes.txt, with the reason in the note, or
`boundary-cxfx` when only the cxfx build reaches it. Where Go has a
`[]byte` API the call uses it and no code is needed.

## Reporters

A failure branch hands the integers, Gids and byte views of the failure to
a reporter, a function whose doc comment says `STRHOT REPORTER`. The
reporter builds the text and ends the process, or the run with
`ast.RuntimeFaultRaise`, so the text is built only after the run has failed. The walk does not enter a reporter. The check
fails on a reporter that takes a string parameter, so its callers pass no
text, and on one whose last statement is not a failed assert of `false`,
`assert.Unreachable`, `panic`, `os.Exit` or `ast.RuntimeFaultRaise`.

```go
if manager.CXLineMngLen != 0 || capacity < 0 || uint64(capacity) > objmodel.GidCapMax {
	objmodel.GidMngInitFailureReport(CXLineGidTypeTag, manager.CXLineMngLen, capacity)
}
```

The generated managers and the Gid checks of t1-cx-core-objmodel report this
way, and only reporters call the asserts of t0-cx-core-assert from the run
path. A failure that a CX program or its caller gets back, such as
`CXProgramLookupError`, `RuntimeLibraryDisabled` or a serializer error, is
a struct of integers or byte views whose `Error` method builds the text when
it is printed. A runtime error of a CX program is data in
`RuntimeErrorRecord` until the loop has returned, see [ErrorHandling.md](ErrorHandling.md#cx-programs).

## Check

`make check-strhot`, part of `make check`, runs
[check-strhot.sh](../check-strhot.sh). It checks the default build, then the
cxfx build when cgo and the GL, X11 and OpenAL headers are there, and
`make check-strhot-gui`, which the vet-gui job of CI runs, fails when the
cxfx build does not compile. It fails when a site on the run path
has no code, when a comment names a code or class that differs from
strhot-codes.txt, and when an open code has no site left. `./check-strhot.sh
-l` lists every site with its code, and `-inventory -why` lists the sites
without one with a suggested class and the call chain that reaches them.
