# Host separation

## Purpose

CX is to reach the computer it runs on in one place only, the host, through
the commands of the host ABI. The core, the compiler, the runtime and the
libraries then hold no file, socket, clock, random source, terminal, process
or window. This document defines the HOST codes, which mark each place where
that is not so yet, and the check that keeps the list complete.

## Codes

[host-codes.txt](../host-codes.txt) lists the codes, and
[HostDefects.md](HostDefects.md) explains them. The first lines of the list explain
the columns. A comment above the place names the code:

```go
// VIOLATION HOST-094: T, reads the clock of the host in the executor.
// It needs the new command cx-host-abi.clock-wall_nanoseconds-read.
```

A comment above a function, a field or a variable covers it. A comment above
the package clause covers the whole file. The innermost comment counts. A
generated file, whose name ends in `_gen.go`, has no comment, and its code is
in the list only.

## The check

`make check-hostseparation` reads the Go source of the systems core,
compiler, runtime and library, and the headers of the C runtime. It reads the
files of every build, also those of the browser, TinyGo and graphics builds.
It finds

- names of Go packages that reach the host, such as `os`, `net`, `syscall`,
  `os/exec`, `math/rand` and the clock of `time`,
- `go` and `select` statements and channels,
- the functions of `math` whose last bit differs by machine,
- packages of CX that hold files, sockets or the terminal, when the core, the
  compiler or the runtime name them.

It fails for a use without a code, for a code whose number of uses grew, and
for a code whose uses fell until the list has the lower number. A fixed code
becomes `removed` and stays in the list. `go run
./t0-cx-tools-hostseparation -l` prints every use with its code.

The check has no types. It does not see a field that holds a host object
behind an interface, a loop over a Go map, or a C function. Such a place has a
code with 0 uses, and the check only makes sure that its comment is there.
The commands and the tools are not checked, as they are the caller that picks
the host. Packages of the system `host` need no code, as they are the
host itself, and a code in one marks a defect. `make check-tiers` refuses an import of one by the core, the
compiler or the runtime.

The compiler reads no file. Its caller gives it the files of an imported
package, the target that `#if` reads and the timers of a profile in
`CxIrStateCompileHost` and `CxIrStateCompileTarget`. The cx command and
`embedding.ProgramCompile` fill what is empty with
`compilehost.CompileHostProvide`.
