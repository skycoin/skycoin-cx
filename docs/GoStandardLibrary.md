# Go standard library bindings

cx calls functions of the Go standard library by name, as
`sys/go<package>`: `gomath.Sqrt`, `gostrings.ToUpper`, `gostrconv.Itoa`,
`gohex.EncodeToString` and so on. The bindings are generated, so adding a
package is one command:

```
go run ./t0-cx-tools-gobindings -root . -add encoding/base32
```

`make generate-gobindings` writes them again for every package of
[t5-cx-library-gostd/package-list.txt](../t5-cx-library-gostd/package-list.txt).

## Packages

| Go package | CX package | Bound | Skipped |
|---|---|---|---|
| math | `sys/gomath` | 67 | 0 |
| math/bits | `sys/gobits` | 49 | 0 |
| strings | `sys/gostrings` | 74 | 8 |
| strconv | `sys/gostrconv` | 34 | 2 |
| bytes | `sys/gobytes` | 90 | 9 |
| unicode | `sys/gounicode` | 24 | 3 |
| unicode/utf8 | `sys/goutf8` | 15 | 0 |
| unicode/utf16 | `sys/goutf16` | 7 | 0 |
| sort | `sys/gosort` | 11 | 7 |
| path | `sys/gopath` | 9 | 0 |
| html | `sys/gohtml` | 2 | 0 |
| encoding/hex | `sys/gohex` | 18 | 0 |
| encoding/base64 | `sys/gobase64` | 33 | 11 |
| encoding/binary | `sys/gobinary` | 33 | 7 |
| hash/crc32 | `sys/gocrc32` | 13 | 0 |
| hash/crc64 | `sys/gocrc64` | 10 | 0 |
| hash/adler32 | `sys/goadler32` | 8 | 0 |
| hash/fnv | `sys/gofnv` | 23 | 0 |
| crypto/md5 | `sys/gomd5` | 7 | 0 |
| crypto/sha1 | `sys/gosha1` | 7 | 0 |
| crypto/sha256 | `sys/gosha256` | 9 | 0 |
| crypto/sha512 | `sys/gosha512` | 13 | 0 |
| container/list | `sys/golist` | 21 | 0 |
| io | `sys/goio` | 19 | 6 |
| bufio | `sys/gobufio` | 49 | 4 |
| compress/gzip | `sys/gogzip` | 13 | 2 |
| compress/flate | `sys/goflate` | 13 | 1 |
| encoding/json | `sys/gojson` | 22 | 17 |
| time | `sys/gotime` | 66 | 18 |

That is 759 functions bound and 95 skipped. Constants such as `sha256.Size`
or `utf8.RuneError` are not bound, a program writes their value.
`binary.NativeEndian` is left out, as its byte order is that of the host.

## What is bound

[t0-cx-tools-gobindings](../t0-cx-tools-gobindings) reads each package with
go/types and binds:

- each exported function,
- each exported method of an exported variable, such as
  `base64.StdEncoding.EncodeToString` as `gobase64.StdEncodingEncodeToString`,
- each exported method of an exported type whose underlying type is a
  number, bool or string, with the value as its first input, such as
  `time.Duration.Hours` as `gotime.DurationHours(d i64)`,
- each exported method of a type the package line binds as an object
  reference, with the reference as its first input, such as
  `strings.Builder.WriteString` as `gostrings.BuilderWriteString(b i32, s str)`,
- each exported method of an interface of another package that the package
  line binds as an object reference, such as `hash.Hash32.Sum32` of the
  `fnv.New32a()` hash as `gofnv.Hash32Sum32(h i32)`,
- each exported field of a struct the package line binds as an object
  reference, as a getter and a setter that ends in `Set`, such as
  `list.Element.Value` as `golist.ElementValue(e i32)` and
  `golist.ElementValueSet(e i32, value i32)`.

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
| a type of the package line marked `*Name` or `+Name`, or a pointer to one | i32, an object reference |
| an interface marked `*Name`, of the package or another, such as `*hash.Hash32` or `*io.Reader` | i32, an object reference |
| an array of a number type, as an output, such as the `[32]byte` of `sha256.Sum256` | a slice, `[]ui8` |
| any, in a package line with `any=i32` | i32 |
| a func of scalar inputs and results, as an input, such as the `func(rune) bool` of `strings.IndexFunc` | the CX function type, `func (i32) (bool)` |

It skips other interfaces, other pointers, other functions and functions as
outputs, channels, maps,
array inputs, generic functions, other slices of slices, complex numbers
and other structs. A function that a package line names with `-Name`, or a method
with `-Type.Method`, is left out, as the ones of time that read the clock.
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

## Callbacks

A Go func input is a CX function value of the same signature
(skycoin-cx#895). The handler wraps it in a Go func that calls the CX
function on the old loop through `interpreter.Callback` and reads its
results, so the Go function calls back into CX for each element.

```
func lower(r i32) (out bool) {
	out = r >= 97
}

i32.print(gostrings.IndexFunc("ABcD", lower)) // prints 2
```

Only scalar inputs and results are bound, so `func(rune) bool`,
`func(rune) rune` and `func(int) bool` are, and a variadic func, a func
of str or slice inputs and a func as an output are not. A Go func output,
such as the `iter.Seq` of `strings.Lines`, would have CX hold a Go function,
and is skipped. A call through such a binding runs on vm through the old
loop operator path of [IR.md](IR.md#old-loop-operators), and `cx build`
refuses it.

## Readers and writers

An `io.Reader` or `io.Writer` crosses as an object reference, as a
`hash.Hash32` does. Any object of the reference table that has the methods
is one, so a `strings.Reader`, `bytes.Buffer`, `strings.Builder`,
`bufio.Writer`, `gzip.Writer` or `json.Decoder` buffer can be passed where
a package takes a reader or writer. The data stays in Go: `io.Copy` from a
reader to a writer, or a gzip writer over a bufio writer over a buffer,
copies nothing through CX. A reference to an object without the methods
ends the run with `Go object reference N is not an io.Writer`. A package
line marks the interfaces it takes or returns, as `*io.Reader *io.Writer`.

```
var packed i32 = gobytes.NewBufferString("")
var zipper i32 = gogzip.NewWriter(packed)
written, failure = goio.WriteString(zipper, "Hello")
failure = gogzip.WriterClose(zipper)
var unzipper i32
unzipper, failure = gogzip.NewReader(packed)
var plain []ui8
plain, failure = goio.ReadAll(unzipper)
```

This form was chosen over three others. A CX function value as the Read or
Write callback would cross a `[]ui8` back into CX for every chunk and run
each one on the old loop. Reading a whole stream into a `[]ui8` first gives
up streaming and the composition of readers. A CX interface type would be a
language change much larger than the bindings need.

Only objects in memory are readers and writers. No file or socket of the
host is one, and `io.Pipe` is not bound, so these packages read nothing of
the host and need no `--enable`. `encoding/json` holds its `any` as an
`i32`, so `gojson.EncoderEncode(encoder, 42)` writes `42`, but a struct or
a map cannot be encoded or decoded yet.

## Object references

A Go object such as a `*strings.Builder` or a `time.Time` stays in Go, in
the object reference table of
[object-reference-table.go](../t5-cx-library-gostd/object-reference-table.go),
and CX holds an `i32` reference to it. The package line marks the types:
`*Builder` binds `*strings.Builder`, used by pointer, and `+Time` binds
`time.Time`, used by value and kept in the table as a `*time.Time`. Bound
now are `strings.Builder`, `Reader` and `Replacer`, `bytes.Buffer` and
`Reader`, `time.Time` and `Location`, the `Table` of crc32 and crc64, and
`list.List` and `Element`. A type the package has no constructor for gets
one, such as `gostrings.BuilderNew()`, and an exported variable of such a
type a function of its name, such as `gotime.UTC()`.

```
var builder i32 = gostrings.BuilderNew()
written, failure = gostrings.BuilderWriteString(builder, "Gopher")
string.PrintLine(gostrings.BuilderString(builder))
gostrings.ReferenceRelease(builder)
```

`*hash.Hash32` names an interface of another package, here the
`hash.Hash32` that `fnv.New32a` returns. The table holds the interface
value as it is, and its methods are bound with the reference first, so the
hashes of hash/fnv, hash/adler32, hash/crc32, hash/crc64, crypto/md5,
crypto/sha1, crypto/sha256 and crypto/sha512 are written to and summed the
same way. A reference to an object that is not a `hash.Hash32` ends the run
with `Go object reference N is not a hash.Hash32`.

```
var hash i32 = gosha256.New()
written, failure = gosha256.HashWrite(hash, []ui8{97UB, 98UB, 99UB})
var digest []ui8 = gosha256.HashSum(hash, []ui8{})
```

`any=i32` makes each `any` of a package an `i32` of CX, which Go holds as an
`int32`. A `list.List` then holds `i32` values, such as the indexes or Gids
of objects the program keeps in its own slices, and an `any` that holds no
`int32`, as the `Value` of `golist.ElementNew()`, reads as 0.

```
var values i32 = golist.New()
var element i32 = golist.ListPushBack(values, 7)
for element = golist.ListFront(values); element != 0; element = golist.ElementNext(element) {
	i32.print(golist.ElementValue(element))
}
```

Every function that returns an object makes a new reference, also
`gotime.TimeAdd` and `gotime.UTC()`. `ReferenceRelease(reference)`, which
each package with references has, frees the object of any of them, and
`ReferenceCount()` gives how many the program holds, to find the ones it
never released. All references are dropped when the run ends.

A reference is the slot of the table plus one in its low 20 bits and the
generation of the slot above them. Releasing a slot raises its generation,
so an old reference never names the object that takes the slot next. 0
names no object, and a Go function that returns a nil pointer returns 0. A
reference that names no object, because it is 0, negative, never given or
released, ends the run with the runtime error `Go object reference N is
released or was never made`, also when it is released a second time. A
reference to an object of another type ends it with `Go object reference N
is not a *strings.Builder`. More than about a million live references end
it with `Go object reference table is full`. None of these is a Go panic.

Function values, other interfaces such as `io.Reader`, channels,
`time.Timer` and `time.Ticker` are not bound. The constructors of the last two read the clock, and the
library has no `--enable` name, so they stay out with `time.Now`.

sys/js keeps its own table of JavaScript values in
[t5-cx-library-javascript](../t5-cx-library-javascript), see
[JavascriptLibrary.md](JavascriptLibrary.md). The two are not shared: the
js table holds `js.Value`, exists only under js/wasm, has the fixed
references undefined, null and global, and releases `js.Func` callbacks.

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

The test of a function that takes an object reference makes the object
from a sample, such as `gostrings.NewReader("Hello, Gopher 42")`, and
prints each object it takes or returns after the call, such as the text of
a `Builder` or the `UnixNano` of a `Time`.
`TestFunctionalGoObjectReference` checks the runtime errors of a released,
unknown and mistyped reference.
