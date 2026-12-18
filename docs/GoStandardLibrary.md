# Go standard library bindings

cx calls functions of the Go standard library by name, as
`sys/go<package>`: `gomath.Sqrt`, `gostrings.ToUpper`, `gostrconv.Itoa`,
`gohex.EncodeToString` and so on. The bindings are generated, so adding a
package is one command:

```
go run ./t0-cx-tools-gobindings -root . -add hash/adler32
```

`make generate-gobindings` writes them again for every package of
[t5-cx-library-gostd/package-list.txt](../t5-cx-library-gostd/package-list.txt).

## What is bound

[t0-cx-tools-gobindings](../t0-cx-tools-gobindings) reads each package with
go/types and binds:

- each exported function,
- each exported method of an exported variable, such as
  `base64.StdEncoding.EncodeToString` as `gobase64.StdEncodingEncodeToString`,
- each exported method of an exported type whose underlying type is a
  number, bool or string, with the value as its first input, such as
  `time.Duration.Hours` as `gotime.DurationHours(d i64)`.

It keeps those whose inputs and outputs all have a CX type:

| Go | CX |
|---|---|
| bool, int8 to int64, uint8 to uint64, float32, float64 | the CX type of the same size |
| int | i32, as CX counts with i32 |
| uint | ui64 |
| string and a named string type | str |
| a named number type, such as time.Duration | its number type |
| error, as an output | str, "" for none |
| a slice of a number type | a slice of its CX type, []int as []i32 |
| []string | []str |
| [][]byte | [][]ui8 |

It skips interfaces, pointers, functions, channels, maps, arrays, generic
functions, other slices of slices, complex numbers and structs.
Structs of plain fields are not bound yet: no function of the packages
below takes or returns one by value. A function that a package line names
with `-Name` is left out, as the ones of time that read the clock.
[binding-report.txt](../t5-cx-library-gostd/binding-report.txt) lists, for
each package, what it got and what it skipped and why.

A slice input is copied in and its elements are written back after the
call, so `gosort.Float64s(values)` sorts the CX slice. A `[]str` element gets
a new str only when its text changed, so `gosort.Strings(names)` sorts too.
A panic of the Go function, such as an index out of range, ends cx, as the
no recovery rule of [ErrorHandling.md](ErrorHandling.md) asks.

A handler that passes a `str` to Go or takes one back is a boundary of
[StringsHotPath.md](StringsHotPath.md). The generator gives each one a
STRHOT code in strhot-codes.txt and the VIOLATION comment that names it. A
handler keeps its code when the bindings are written again, and the code of
a handler that is no longer written is marked removed.

## Running

The functions read only their inputs, so they need no `--enable`. They run
on the old loop. A function of numbers and bools only also has a vm form,
so a program of them runs on vm too. The LLVM executor, `cx build` cores
and chain mode run no registered function, see
[Wrappinggolanglibraries.md](Wrappinggolanglibraries.md), so a program
that imports them does not build into a native executable yet.

## Tests

For each package the generator writes `testdata/go<package>.cx`, which
calls every bound function with sample inputs and prints the outputs,
`testdata/go<package>-oracle.txt`, the Go program of the same calls, and
`testdata/go<package>.txt`, what that program printed on the machine that
ran the generator. A function Go panics for with the sample inputs, such as
`hex.Encode` into a short slice, is bound but not called by the test, and
the report says so. `TestFunctionalGoStandardLibrary` of t11-cx-command-cx
runs each program on the old loop and with `--executor=auto` and compares
the output byte for byte with the oracle run by the Go of the host. math
gives other last digits on other CPUs, such as arm64, where Go fuses
multiplies and adds, and CX gives the same digits as Go on each. Without
`go` on the PATH the test compares with the `.txt` file.
