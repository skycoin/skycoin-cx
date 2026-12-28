![cx logo](https://user-images.githubusercontent.com/26845312/32426758-2a4bbb00-c282-11e7-858e-a1eaf3ea92f3.png)

# CX Programming Language

[![check](https://github.com/skycoin/skycoin-cx/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/skycoin/skycoin-cx/actions/workflows/check.yml)

CX is a general purpose programming language with a strict type system and a
syntax close to Go's. This repository holds its compiler, which is written in
Go, the two loops that run a compiled program, and `cx build`, which turns a
program into one executable file. By default a built program is a CX core
binary with the compiled program appended. `cx build --target=llvm` compiles a
program to LLVM IR instead and, with clang, to a native executable.

The language is described in [LanguageGuide.md](LanguageGuide.md) and the
changes in [CHANGELOG.md](CHANGELOG.md). The rules of this repository are in
[AGENTS.md](AGENTS.md) and [docs/Conventions.md](docs/Conventions.md).

## Install

CX needs Go 1.27.5 or newer, as go.mod requires, and `make`. On Windows use
Git Bash or MSYS2, so `make` and the check scripts have a shell.

```
git clone https://github.com/skycoin/skycoin-cx
cd skycoin-cx
make build
```

This puts `cx` and the `cx build` cores (`cx-core`, `cx-core-file` and the
rest) in `bin/`. Add that directory to your `PATH` to run `cx` from anywhere.
To update, `git pull` and `make build` again. The `cx` of `make build` also
carries the cores, compressed, so it works when copied anywhere on its own.

The [releases](https://github.com/skycoin/skycoin-cx/releases) are
pre-releases so far, the latest v0.9.0-alpha2. A release archive holds one
binary, `bin/cx`, which carries the cores of its platform. `cx build`
unpacks the core it needs into the user cache (`~/.cache/cx/cores` on
Linux) the first time. A release also has `cx.wasm` for the browser and
Node. It does not have the GUI build, which needs cgo.

`go install github.com/skycoin/skycoin-cx@main` also works. `@latest` does not
yet, because the latest tag, v0.9.0-alpha2, predates the main package at the
root, and will once a newer tag has it.
Go names the binary after the module, `skycoin-cx`, and it carries no cores,
so build them once per version before the first `cx build`:

```
go install github.com/skycoin/skycoin-cx@main
skycoin-cx cores
```

`cx cores` reads the version of cx from its build information, downloads
that version into the Go module cache and builds every core there with the
release flags into the user cache, where `cx build` finds them. It needs Go
on `PATH`, which a `go install` user has. A `cx` built with `go build .` in a
checkout with local changes or unpushed commits has a version Go cannot
download, so there use `make build` instead.

## Hello world

```
package main

import "sys/string"

func main() {
	string.PrintLine("Hello World!")
}
```

Save it as `hello.cx` and run `./bin/cx hello.cx`. More programs are in
`tests/examples`. `cx --help` lists the commands and the flags, and
`cx build --help` the flags of one command. Every flag takes one or two
dashes, `-ast` or `--ast`.

## Build options

`make build` builds cx with the cipher, os and regexp packages. Leave any of
them out with `TAGS=nocipher`, `TAGS=nocxos` or `TAGS=noregexp`, and
`TAGS=ptr64` switches CX to 64 bit pointers.

`make build-gui` adds the `gl`, `glfw` and `al` packages (cxfx). It needs cgo
and the GL, X11 and OpenAL headers. On Debian or Ubuntu:

```
sudo apt-get install libgl1-mesa-dev xorg-dev libopenal-dev xvfb
make build-gui
```

The OpenGL programs in `tests/examples/opengl` need this build, and run with
`--enable=graphics`. The cxfx build also compiles for js/wasm, where `sys/gl`
draws on a WebGL2 canvas, see [In the browser](#in-the-browser).

## The language today

The language has versions. The current one is
`constants.LanguageVersionCurrent` in `t1-cx-core-opcodetable/compiler-name-constants.go`,
2612190002, an integer of the form `yymmddnnnn`. It is stored in every
serialized program, and a program serialized under another version must be
compiled again. Each version is described in
[Language versions](LanguageGuide.md#language-versions). The main changes
since skycoin/cx are these.

- Built-in libraries live under `sys/` and need an explicit import, as
  `import "sys/string"` and `import "sys/os"`. Their functions have verbose
  names such as `string.Concatenation`.
- Strings have no operators. `==`, `<`, `+` and the others on `str` are
  compile errors that name the function to use instead.
- A function declares the globals it uses in a `global` statement at the
  top of its body, `global counter, config.Limit`, and reaches a global of
  another package only as `package.name`.
- Shadowing is a compile error. A local with the name of a global, a
  package, a function, a type or a variable of an enclosing block is
  reported.
- A package is imported by its path and its members are used as
  `package.name`. See [Packages](LanguageGuide.md#packages).
- `import "pkg"` gives qualified names only. `import . "pkg"` and
  `import (A, B) "pkg"` also bring all or the listed names into the scope
  of the package, and `import file . "pkg"` and `import file (A, B) "pkg"`
  into the scope of the file. A name brought in that masks another name is
  a compile error, and `//cx:masking warning` before a function makes it a
  warning in that function. See
  [Imports into scope](LanguageGuide.md#imports-into-scope).
- `const` declarations with `iota`, as in Go. See
  [Constants](LanguageGuide.md#constants).
- `#if COND { } #else { }` chooses at compile time which imports,
  declarations and statements exist, with built-ins such as `cx.OS` and
  `cx.LibraryEnabled("net")`. See
  [Compile-time if](LanguageGuide.md#compile-time-if).
- A function is a value of a function type, `func (i32) (bool)`, held in a
  variable, parameter, result, global, field or element and called as
  `f(x)`. There are no closures. See [Functions](LanguageGuide.md#functions).
- Every independent compile error is reported once, as `file:line:column`,
  sorted by position. The compiler does not stop at the first error.

```
error: err.cx:6:2 function 'f' uses global 'g' without declaring it, add global g at the top of its body
error: err.cx:10:6 'g' shadows global declared at err.cx:3:5, rename it
error: err.cx:11:7 identifier 'undefinedthing' does not exist
```

An affordance selects a part of the running program for `serialize`, the
whole program, a memory segment, a package, a function, a struct or a
variable, written as an aff literal such as `#{pkg(main) fn(main) var(x)}`.
See [Affordances](LanguageGuide.md#affordances).

## System libraries

File access, networking, running commands, the shell, hashing and signing,
reflection, serialization and the compiler are libraries a run enables:
`file`, `net`, `osproc`, `cxshell`, `cipher`, `reflect`, `serialize`,
`meta`, `cxir` and `compiler`. The clock, random numbers and graphics are
the libraries `clock`, `random` and `graphics`, which are discouraged
because they make a run depend on its host. Only `terminal`, the arguments,
standard input and the text screen, is on by default. Everything else is
disabled unless `--enable` names it, decision D17 of
[#492](https://github.com/skycoin/skycoin-cx/issues/492). A program that
uses a library that is not enabled is refused with
`CX_RUNTIME_LIBRARY_DISABLED`, which names the flag to add.

```
cx --enable=file,net program.cx
cx --enable=cipher.HashStateNew program.cx   # one operation of a library
```

File paths are relative and confined to the working directory, or to the
directory `--sandbox` names. See
[System libraries](LanguageGuide.md#system-libraries),
[docs/Libraries.md](docs/Libraries.md) for every library and its build tag,
[docs/Sandbox.md](docs/Sandbox.md) for the execution environment the
libraries go through, and [docs/Networking.md](docs/Networking.md) for
`sys/net`.

Two kinds of library are not in that table. `sys/go<package>` calls the Go
standard library by name, such as `gostrings.ToUpper` or `gomath.Sqrt`: 737
functions of 28 packages are bound and 78 left out, Go slices of strings
and bytes cross as `[]str` and `[][]ui8`, and Go objects such as
`strings.Builder` and `time.Time` cross as references. See
[docs/GoStandardLibrary.md](docs/GoStandardLibrary.md). `sys/js`, in a cx
built for js/wasm only, gives a program the JavaScript values of its page
under `--enable=js`. See [docs/JavascriptLibrary.md](docs/JavascriptLibrary.md).

## In the browser

`make build-wasm` compiles cx for js/wasm, and a release carries `cx.wasm`.
The [web playground](https://skycoin.github.io/skycoin-cx-playground/)
([source](https://github.com/skycoin/skycoin-cx-playground)) runs it in the
browser. The cxfx build draws `sys/gl` on a WebGL2 canvas there, and the
playground's games, such as chaosrack, mic-scope and camera-view, are CX
programs that use WebGL, `sys/js` and the microphone or camera of the page.

## How a program runs

cx parses and compiles the source into the CX IR, then lowers it to a flat
image. There are two loops that run a program.

- The old loop walks the CX IR. It runs every program. Once
  `execute.RunPrepare` has sized its buffers it makes no Go allocation while
  it runs, outside printing composite values, the system libraries, the
  growth of the heap and the CX collector, which `TestFunctionalRunAllocs` and
  `TestFunctionalRunNoGC` check. See
  [docs/RunPathAllocations.md](docs/RunPathAllocations.md).
- The vm (`t3-cx-runtime-vm`) runs the lowered image in one switch loop. It
  makes no Go allocation while it runs, which `TestFunctionalRunVmAllocs` checks. It
  runs a program only when every function lowers, and the lowering does not
  yet cover slices, the heap or most library calls.

`cx --executor=auto`, the default, runs a program on the vm when it lowers
and on the old loop otherwise. `--executor=old` and `--executor=vm` force
one loop, and vm fails on a program that does not lower. `TestIntegrationLowerCompare`
runs every program that lowers on both loops and compares the memory after
them. See "The runtime image" in [docs/IR.md](docs/IR.md#the-runtime-image).

The garbage collector runs as a tick of the old loop, between steps, never
inside an opcode. The vm and the IR base do not reach it, which
`make check-gcreach` checks. See
[docs/GarbageCollector.md](docs/GarbageCollector.md).

The heap has a fixed cap, 64M unless `-heap-max` sets another, and the
heap, the collector scratch and its root table are allocated once when the
program is loaded (D42). A program that needs more stops with the runtime
error `CX_RUNTIME_HEAP_EXHAUSTED_ERROR`, "out of memory", naming the request
and the cap. `cx build -heap-max 256K` stores the cap in the built program,
so a target with little memory can run with a small heap.

A compiled program can be serialized and loaded again. The format is in
[docs/IR.md](docs/IR.md).

Each test program has an execution record, the hashes of the program, its
input and its output and the exit code, in
[tests/execution-records.txt](tests/execution-records.txt).
`TestIntegrationExecutionRecords` runs every record on the old loop, on vm, after a
round trip through the serialized program on both loops, as an executable
from `cx build`, and as a native executable from `cx build --target=llvm`,
and each must give the recorded result. See
[docs/ExecutionRecords.md](docs/ExecutionRecords.md).

## cx build

`cx build` turns a program into one executable file.

```
./bin/cx build hello.cx    # writes hello, as go build, or name it with -o
./hello
```

The file is a core binary with the serialized program and a trailer
appended. `cx build` takes the core from next to `cx`, else from the cores
`cx` carries, else from the cache that `cx cores` fills. At start up the core reads the program from the end of its
own file and runs it, on the vm when it lowers and on the old loop otherwise,
and passes its command line arguments to the program as `os.Args`. On
Windows name the output `hello.exe`. `--core path` gives another core or a
directory of cores.

The core has no parser and loads no source. It links a system library only
when the program calls it and `--enable` enables it, so `make build` builds
one core per set of libraries, `cx-core` for none, `cx-core-file`,
`cx-core-file-net` and so on. `cx build --enable=file program.cx -o program`
picks `cx-core-file`, and the built program runs with exactly the libraries
it was built with. `cx build` refuses a program that uses an opcode the core
leaves out, such as `gl`. The heap cap given with `-heap-max` is stored in
the built program. Only a core with the cipher library links a Go
module outside the standard library, the `cipher` package of Skycoin.
See [Building an executable](LanguageGuide.md#building-an-executable).

`cx build --target=llvm program.cx -o program` compiles a program that runs
on vm to LLVM IR, `program.ll`, and with clang to a native executable that
prints what vm prints. See [docs/LlvmTarget.md](docs/LlvmTarget.md).

`cx build --target=image` writes the image vm runs to a file, and
`cx-core-image` runs it with no parser or compiler, so it builds with TinyGo
for a microcontroller. `make build-tinygo` builds cx itself with TinyGo. See
[docs/Microcontrollers.md](docs/Microcontrollers.md).

## Performance

Measured 2026-12-08 by [cx-bench](https://github.com/skycoin/cx-bench) on
an idle Intel Core i7-3770K (8 logical CPUs, Linux 7.2.11), cx at
20ddcb8a, clang 23.1.3, Go 1.27.4, TinyGo 0.45.0 (LLVM 22.1.4), Lua 5.4.9
and 5.5.1, LuaJIT 2.1.1792588164, gopher-lua 1.1.2, Python 3.14.8, node
26.12.1. Each cell is the median time of one round over five runs, with
the harness defaults. Spread, code placement and phases are in
[results.md](https://github.com/skycoin/cx-bench/blob/main/results/2026-12-08/results.md)
and the method in its
[notes.md](https://github.com/skycoin/cx-bench/blob/main/results/2026-12-08/notes.md).
The `/turbofan` rows run node with every function compiled by TurboFan.

| form | count | fib | fibiter | array | struct | memtest | primes | ackermann | ackermanniter | digitalroot | factorialiter | factorialrec | structs | structserialize |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| c | 291.0 us | 272.4 us | 4.97 ns | 13.4 us | 20 ns | 7.6 ms | 46.7 ms | 35.0 us | 43.5 us | 1.0 ms | 82 ns | 87 ns | 122.5 us | 2.76 ns |
| go | 545.3 us | 378.2 us | 15 ns | 14.2 us | 77 ns | 21.6 ms | 52.7 ms | 176.5 us | 58.5 us | 1.2 ms | 181 ns | 237 ns | 214.4 us | 87 ns |
| tinygo | 290.9 us | 272.4 us | 4.98 ns | 13.4 us | 20 ns | 8.3 ms | 46.4 ms | 41.8 us | 39.8 us | 977.8 us | 107 ns | 88 ns | 151.3 us | 4.43 ns |
| lua/5.4 | 21.5 ms | 6.2 ms | 353 ns | 341.8 us | 3.6 us | 412.4 ms | 362.3 ms | 928.3 us | 1.6 ms | 40.2 ms | 3.6 us | 7.2 us | 4.7 ms | 4.6 us |
| lua/5.5 | 9.6 ms | 6.2 ms | 344 ns | 348.6 us | 3.8 us | 438.1 ms | 330.5 ms | 948.6 us | 1.5 ms | 38.1 ms | 3.7 us | 7.4 us | 4.7 ms | 4.1 us |
| luajit | 1.5 ms | 742.7 us | 52 ns | 13.5 us | 281 ns | 27.1 ms | 96.9 ms | 110.5 us | 233.6 us | 8.6 ms | 1.4 us | 2.2 us | 300.9 us | 279 ns |
| gopher-lua | 201.6 ms | 30.0 ms | 14.0 us | 3.5 ms | 38.9 us | 3651.4 ms | not run (2) | 7.3 ms | 13.2 ms | 1362.3 ms | not run (2) | not run (2) | 51.0 ms | 67.3 us |
| python | 100.4 ms | 12.4 ms | 1.1 us | 1.2 ms | 6.2 us | 1812.2 ms | 1199.3 ms | 3.3 ms | 3.1 ms | 89.3 ms | 13.3 us | 17.6 us | 18.2 ms | 14.0 us |
| cx-vm | 29.5 ms | not run (1) | 1.4 us | 2.1 ms | 11.5 us | 1204.1 ms | 716.3 ms | not run (1) | 3.2 ms | 52.3 ms | 7.7 us | not run (1) | 13.1 ms | 10.9 us |
| cx-image | 41.2 ms | not run (1) | 1.0 us | 1.9 ms | 14.0 us | 1202.1 ms | 660.0 ms | not run (1) | 3.2 ms | 53.5 ms | 7.9 us | not run (1) | 13.0 ms | 10.8 us |
| cx-llvm | 291.2 us | not run (1) | 5.70 ns | 6.7 us | 21 ns | 7.6 ms | 46.5 ms | not run (1) | 42.1 us | 1.1 ms | 104 ns | not run (1) | 121.0 us | 3.86 ns |
| c-wasm | 429.4 us | 408.9 us | 8.62 ns | 17.3 us | 87 ns | 22.2 ms | 63.4 ms | 78.4 us | 91.9 us | 3.3 ms | 197 ns | 193 ns | 222.7 us | 5.13 ns |
| c-wasm/turbofan | 298.7 us | 293.9 us | 5.44 ns | 13.2 us | 59 ns | 14.2 ms | 52.0 ms | 61.8 us | 62.1 us | 1.6 ms | 116 ns | 112 ns | 173.9 us | 4.59 ns |
| go-wasm | 2.0 ms | 1.5 ms | 75 ns | 48.9 us | 310 ns | 76.0 ms | 89.1 ms | 388.6 us | 315.0 us | 4.4 ms | 639 ns | 926 ns | 542.0 us | 285 ns |
| go-wasm/turbofan | 1.3 ms | 1.6 ms | 55 ns | 34.3 us | 221 ns | 55.8 ms | 75.8 ms | 405.4 us | 186.9 us | 4.0 ms | 472 ns | 843 ns | 365.4 us | 251 ns |
| tinygo-wasm | 427.1 us | 408.0 us | 8.60 ns | 17.3 us | 86 ns | 22.8 ms | 62.7 ms | 78.0 us | 91.5 us | 3.3 ms | 240 ns | 192 ns | 254.3 us | 5.98 ns |
| tinygo-wasm/turbofan | 297.9 us | 254.9 us | 5.69 ns | 13.2 us | 59 ns | 15.4 ms | 51.1 ms | 50.8 us | 62.3 us | 1.6 ms | 98 ns | 112 ns | 197.1 us | 5.38 ns |
| lua-wasm | 24.1 ms | 13.8 ms | 789 ns | 979.6 us | 5.9 us | 1146.3 ms | 714.1 ms | 2.5 ms | 3.9 ms | 84.5 ms | 6.5 us | 15.8 us | 8.6 ms | 9.7 us |
| lua-wasm/turbofan | 13.5 ms | 9.7 ms | 511 ns | 717.7 us | 5.6 us | 647.6 ms | 489.1 ms | 1.5 ms | 2.7 ms | 58.2 ms | 4.9 us | 10.6 us | 8.6 ms | 6.7 us |
| cx-llvm-wasm | 563.6 us | not run (1) | 12 ns | 11.2 us | 131 ns | 24.4 ms | 63.2 ms | not run (1) | 80.7 us | 5.0 ms | 399 ns | not run (1) | 345.1 us | 5.93 ns |
| cx-llvm-wasm/turbofan | 298.9 us | not run (1) | 5.52 ns | 6.6 us | 68 ns | 14.5 ms | 51.0 ms | not run (1) | 51.2 us | 1.6 ms | 98 ns | not run (1) | 193.3 us | 5.31 ns |
| cx-wasm | 363.1 ms | not run (1) | 9.3 us | 14.1 ms | 42.8 us | 14801.2 ms | 3323.8 ms | not run (1) | 30.5 ms | 504.6 ms | 80.7 us | not run (1) | 67.1 ms | 50.0 us |
| cx-wasm/turbofan | 307.3 ms | not run (1) | 7.9 us | 12.9 ms | 94.8 us | 7771.2 ms | 3592.3 ms | not run (1) | 29.2 ms | 456.7 ms | 71.0 us | not run (1) | 129.9 ms | 98.1 us |

(1) not run: the CX forms run only the loop variants fibiter,
ackermanniter and factorialiter (D145). (2) not run: these need 64 bit
integers, which Lua 5.1 lacks.

* cx native (`cx-llvm`) is 0.50 (array) to 1.40 (structserialize) times
  C and 0.04 to 0.92 times gc Go.
* cx vm (`cx-vm`) is 13.6 (primes) to 149 (struct) times gc Go and 1.3
  to 6.1 times Lua 5.4. The image runner (`cx-image`) is 12.5 to 182
  times gc Go.
* cx native for wasm (`cx-llvm-wasm`) under TurboFan is 0.50 (array) to
  1.16 (structserialize) times C for wasm under TurboFan.
* cx vm in cx.wasm (`cx-wasm`) is 37 (primes) to 288 (array) times Go
  for wasm.

`make bench-compare` times `t0-cx-tools-benchmarks/compare` in cx vm,
cx native and Go. Its sizes are fixed in the source, so LLVM folds some of
them (count, ackermann, structserialize). It is a regression check of cx
against itself, not a comparison between languages. See
[t0-cx-tools-benchmarks/README.md](t0-cx-tools-benchmarks/README.md).

Older numbers: [docs/benchmarks-archive/](docs/benchmarks-archive/).

## Tests and checks

- `make check` runs every check below, `go vet` and gofmt, the Go tests, and
  the stable CX program tests with a default, a `ptr64` and a 386 build. CI
  runs it on Linux, macOS and Windows.
  - `check-tiers`, a package imports only packages of lower tiers and none of
    a higher layer.
  - `check-file-names`, every Go file of a tier folder is named in lower
    case words joined by hyphens.
  - `check-inits`, no `func init()` outside package main.
  - `check-ifaces`, no interface embeds another interface.
  - `check-recovers`, no `recover(` outside `vendor/`.
  - `check-objmodel`, the object model rules and up to date generated
    managers.
  - `check-gcreach`, the vm and the IR base stay free of the garbage
    collector.
  - `check-strhot`, every string operation on the run path of the old loop
    has a STRHOT code, see [docs/StringsHotPath.md](docs/StringsHotPath.md).
  - `check-hostseparation`, every use of the host outside cx-host has a HOST
    code, see [docs/HostSeparation.md](docs/HostSeparation.md).
- `make test` runs the stable CX program tests and compiles every complete
  `cx` code block in `LanguageGuide.md`, 953 tests in all, and skips 10 GUI tests.
- `make test-all` also runs the tests marked as known issues. None is
  marked now, so it runs the same 953 tests.
- `make vet-gui` vets the cxfx build, `make check-strhot-gui` runs the
  STRHOT check on it and `make test-gui` runs the GUI CX program tests
  against it, under `xvfb-run` when `DISPLAY` is unset. CI runs all three.
- `make build-wasm` compiles `cx` for js/wasm as the playground does, and
  `make test-wasm` runs the hello world example and the `sys/js` test under
  Node and checks the wasm file backings. CI runs both.
- `make records` writes `tests/execution-records.txt` from the old loop
  after a test program is added or changed. It is not a check, and its diff
  is reviewed before it is committed.
- `make names-csv` writes every declared Go and CX name with its file, line
  and kind to `bin/names.csv`, for naming review. It is not a check.

## Status

- `make check` passes on Linux, macOS and Windows, and `make test-all`
  passes every test it runs.
- The GUI tests `issue-208`, `issue-216` and `issue-252` only work against a
  cxfx build and are commented out
  ([#30](https://github.com/skycoin/skycoin-cx/issues/30),
  [#31](https://github.com/skycoin/skycoin-cx/issues/31),
  [#32](https://github.com/skycoin/skycoin-cx/issues/32)).
- The parsers are generated by goyacc from the .y grammars. A hand-written
  parser without recursion is planned, to compare against them and, if it
  matches and is not slower, to replace them and drop the goyacc dependency
  ([#795](https://github.com/skycoin/skycoin-cx/issues/795)).

See the [open issues](https://github.com/skycoin/skycoin-cx/issues) for the
rest, much of it the move to the object model, string pool and error types
that [docs/ObjectModel.md](docs/ObjectModel.md) and
[docs/ErrorHandling.md](docs/ErrorHandling.md) describe.

## Repository layout

Every Go package, binaries included, sits one level below the root as
`t<N>-<name>`, where N is its tier in the import graph. A tier N package
imports only packages of lower tiers. `t8-cx-command-cx` is the cx command,
`t9-cx-command-main` its main package, and `cx.go` at the root a copy of that
main, so `go install github.com/skycoin/skycoin-cx@main` works.
`t7-cx-command-core` the `cx build` core and `t1-cx-tools-programtest` the CX program test
runner. `tests/` holds the CX test programs, `lib/` CX libraries and
`t0-cx-tools-benchmarks/` the benchmarks. `CLEANUP.md` lists every file of the former
CX repositories with a keep, merge or delete recommendation.

The names are `t<N>-cx-<system>-<subject>`, and the systems form three
layers. A package imports only its own layer and the layers below, and the
systems of one layer do not import each other in a circle.
Core holds only what more than one system or another core package uses. A
package that one system uses, or that holds the settings of one program, has
the name of that system.

| Layer | Systems | Holds |
|---|---|---|
| 0 | `core` | the values, opcode tables and program (`t3-cx-core-ast`), and what a program reaches the host with, its files, sockets, terminal, output and host commands |
| 1 | `runtime`, `library`, `compiler` | `runtime` runs a program, `library` has the system libraries and uses `runtime`, `compiler` goes from source to the image vm runs and uses both |
| 2 | `command`, `tools` | the cx, cx-core and cxos binaries and the Go packages a host embeds CX with, and the developer tools |

`make check-tiers` checks the tiers and the layers.

`t0-cx-library-driver/` is a Go module of its own, the base library layer
under CX. It imports nothing from CX, so another program can use it alone.
It holds the file system driver, the sandbox with its OS, memory and
browser local storage backings, the host paths and the open file table.
It also holds FileLog, the redo and undo journal of file system operations
on a memory file tree, from skycoin-cx-agents: `t0-cx-library-filelogdriver`
the tree and its primitive operations, `t1-cx-library-filelogre` the redo
only (Re) operation sequence and `t2-cx-library-filelogun` the undoable (Un)
operation pairs. FileLog is not `t0-cx-runtime-filelog`, the text log of the
file calls a run makes that `cx --log-file` turns on.
Its packages sit one level below it and keep the tier of their folder.

`t9-cx-command-cxos/` is a Go module of its own too, cxos, the CX process
server. It runs CX programs as tasks, each in a child process, and reports
their state, open files and output, as a Go library and as a JSON HTTP API
that the `cxos` command serves. The layers are base drivers
(`t0-cx-library-driver`), the CX language and VM, cxos, then agents and
skills. See [its README](t9-cx-command-cxos/README.md).

The code follows these rules, each listed in
[docs/Conventions.md](docs/Conventions.md).

- No Go `func init()` outside package main. Setup is an explicit Init
  function that the cx command calls in order.
- No interface embeds another interface.
- Two classes of error and no `recover`. A failure outside the program
  returns its module's error struct, and anything else is an assert that
  crashes. See [docs/ErrorHandling.md](docs/ErrorHandling.md).
- State lives in one `CxIrState` with a manager per IR object type. See
  [docs/ObjectModel.md](docs/ObjectModel.md).
- Names describe themselves and are hierarchical, see [AGENTS.md](AGENTS.md).

Code that still breaks a rule is listed in `init-allowlist.txt`,
`iface-allowlist.txt` or `recover-allowlist.txt`, or marked in the source,
and these lists only shrink.

## Related repositories

- [skycoin-cx-playground](https://github.com/skycoin/skycoin-cx-playground),
  the web playground. It runs cx compiled to js/wasm.
- [skycoin-cx-playground-android](https://github.com/skycoin/skycoin-cx-playground-android),
  an Android app that lists CX programs and runs them, with a headless
  emulator test rig, a benchmark app for the `t0-cx-tools-benchmarks/compare`
  programs and a CX port of the femtoclaw agent.
- [skycoin-cx-forth](https://github.com/skycoin/skycoin-cx-forth), a small
  Forth VM that runs a subset of the CX IR, for the host and for ESP32 with
  TinyGo.
- [cx-chain](https://github.com/skycoin/cx-chain), `cx-chain`, which runs a CX
  program as the state of a signed chain that any node checks by replaying
  it. It was `cx chain` and `t5-cx-runtime-chain`.
- [skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber), `cx-fiber`,
  which runs a CX chain on a Skycoin fiber chain. It was `cx chain fiber`,
  `node`, `call`, `split` and `state`.

## History

This repository merged [skycoin/cx](https://github.com/skycoin/cx), which
saw its last activity in 2023, with the CX playground repositories in
November 2026. Development continues here. Open issues from skycoin/cx that
still apply were filed again here with a link to the original.

## Further reading

- [LanguageGuide.md](LanguageGuide.md), the language and its built-in
  functions
- [docs/IR.md](docs/IR.md), the compiler IR, the serialized form and the
  runtime image
- [docs/ExecutionRecords.md](docs/ExecutionRecords.md), the execution
  records every form of running a program is checked against
- [docs/LlvmTarget.md](docs/LlvmTarget.md), native executables through
  LLVM
- [docs/Microcontrollers.md](docs/Microcontrollers.md), TinyGo builds and
  the vm on a microcontroller
- [docs/Libraries.md](docs/Libraries.md), [docs/Sandbox.md](docs/Sandbox.md)
  and [docs/Networking.md](docs/Networking.md), the libraries, the execution
  environment and `sys/net`
- [docs/JavascriptLibrary.md](docs/JavascriptLibrary.md), `sys/js` in the
  browser
- [docs/GoStandardLibrary.md](docs/GoStandardLibrary.md), the Go standard
  library bindings
- [docs/NamingStandard.md](docs/NamingStandard.md), the naming rules of the
  code
- [docs/CompilerDevelopment.md](docs/CompilerDevelopment.md)
- [docs/Wrappinggolanglibraries.md](docs/Wrappinggolanglibraries.md), how to
  wrap a Go library for CX
- [docs/cx-tutorials.md](docs/cx-tutorials.md) and
  [docs/cx-resources.md](docs/cx-resources.md), older tutorials and links

## Dependency graph

[docs/dependencies.md](docs/dependencies.md) lists every module outside the
standard library that cx imports, which CX packages import it and why, and
whether it uses cgo or assembly. `make dependencies` writes it, and `make
check` fails when it is out of date or when the default build needs cgo.

Made with [goda](https://github.com/loov/goda):

```
go run github.com/loov/goda@latest graph github.com/skycoin/skycoin-cx/... | dot -Tsvg -o docs/skycoin-cx-goda-graph.svg
```

![Dependency Graph](docs/skycoin-cx-goda-graph.svg "github.com/skycoin/skycoin-cx Dependency Graph")

## Lines of code

Made with [gocloc](https://github.com/hhatto/gocloc) (excludes `vendor/`, `node_modules/`, `.git/`):

```
gocloc --not-match-d='(vendor|node_modules|\.git)' .
```

```
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                             687          10699          16409         103607
Markdown                        57           2853              0          14094
Plain Text                      22            206              0           4698
Yacc                             2            275            177           2346
Bourne Shell                    21             13            114            578
YAML                             3             21             87            424
JSON                             4              2              0            323
Makefile                         3             73             30            241
Batch                            1             78             38            175
BASH                             1              9             18             86
-------------------------------------------------------------------------------
TOTAL                          801          14229          16873         126572
-------------------------------------------------------------------------------
```
