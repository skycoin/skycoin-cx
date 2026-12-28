# CX libraries

Every library a CX program can import, whether it reaches the host, and the
proposal to keep the two kinds apart (decision D203, skycoin-cx#698).

A library is **system** when it touches host state: the network, the file
system, the GPU and windows, audio, processes, the terminal, the clock, the
environment or the shell. It is a **utility** when it computes inside the
program: text, math, encoding, hashing, ciphers, compression, parsing, or
reading and changing the program itself.

The classification is data in code, `syspackages.PackageClassTable` in
`t0-cx-core-syspackages/package-kind-class.go`, which the compiler can read with
`syspackages.PackageKindOf`. Its tests fail when a built-in package or a
`LibraryTable` library has no row, and when a Go package of a utility
imports a system package, the host command layer
(`t0-cx-core-hostcommand`) or a host package of the Go standard library
(`os`, `net`, `os/exec`, `syscall`, `time`, `crypto/rand`, `math/rand` and
the like). The exceptions are in `packagekind-allowlist.txt`, which only
shrinks.

## 1. What exists today

All built-in packages are imported as `sys/<name>`
(`syspackages.SysPrefix`), whatever their kind. Libraries with a number in
`LibraryTable` are off unless `--enable` names them, except `terminal`.
Chain mode accepts the core and `regexp` opcode groups and refuses every
numbered library but `random`, which it seeds (`cx-chain.state/mode-refusal.go` of [cx-chain](https://github.com/skycoin/cx-chain)).
The command groups are
those of docs/Sandbox.md section 2.

| import | kind | `--enable` library | build tag | command groups | chain |
|---|---|---|---|---|---|
| `sys/os`, files | system | `file` (1) | `cxcorelibraryfile`, `nocxos` drops | file 101 to 111 | no |
| `sys/os`, args, stdin, screen | system | `terminal` (5), on | every core | terminal 501 to 507 | no |
| `sys/os`, `os.Exit` | system | none | `nocxos` drops | none | no |
| `sys/net` (`t1-cx-core-networkbatch`) | system | `net` (2) | `cxcorelibrarynet` | net 201 to 210 | no |
| `sys/osproc` | system | `osproc` (3) | `cxcorelibraryosproc`, `nocxos` drops | program 301 to 305, environment 1001 | no |
| `sys/cxshell` | system | `cxshell` (11) | none, `cx build` refuses | shell 401 | no |
| `sys/time` | system | `clock` (12), discouraged | `nocxos` drops | clock 801 and 802 | no |
| `sys/gl` | system | `graphics` (14), discouraged | `cxfx`, cgo | graphics 601 to 605 | no |
| `sys/gltext` | system | `graphics` (14), discouraged | `cxfx`, cgo | graphics 601 to 605 | no |
| `sys/glfw` | system | `graphics` (14), discouraged | `cxfx`, cgo | graphics 601 and 602, input 701 | no |
| `sys/al` (OpenAL audio) | system | `graphics` (14), discouraged | `cxfx`, cgo | none yet | no |
| `sys/js` (JavaScript of the page) | system | `js`, registered, discouraged | js/wasm only | none | no |
| `sys/cipher` | utility | `cipher` (4) | `cxcorelibrarycipher`, `nocipher` drops | none | no |
| `sys/string` | utility | none, core | every build | none | yes |
| `sys/regexp` | utility | none | `noregexp` drops | none | yes |
| `sys/reflect` | utility | `reflect` (6) | every core | none | no |
| `sys/serialize` | utility | `serialize` (7) | every core | none | no |
| `sys/meta` | utility | `meta` (8) | every core | none | no |
| `sys/cxir` | utility | `cxir` (9) | every core | none | no |
| `sys/compiler` | utility | `compiler` (10) | no core | none | no |
| `sys/cx_host_abi` | system | `cx-host-abi` (15) | every core | none | no |
| `sys/cx` (language constants) | utility | none | every build | none | yes |

`sys/gl` calls OpenGL 3.2 through go-gl on the desktop and WebGL2 through
t0-cx-library-webgl in the browser, with the same names. Both have float
render targets (`gl.RGBA32F`, `gl.R32F`, `gl.RG32F` and the 16F formats),
`gl.ReadPixels`, `gl.GetBufferSubData`, `gl.GetExtension` and transform
feedback, so a program can compute on the GPU. In the browser `gl.Init`
enables `EXT_color_buffer_float`, which the desktop has in core. See the
package documentation of t0-cx-library-webgl.

That is 19 import names, 10 system and 9 utility. `sys/js` is registered by cx for js/wasm and is not in `LibraryTable`, and so are the `sys/go<package>` bindings of the Go standard library, 28 packages from `sys/gomath` and `sys/gostrings` to `sys/gogzip` and `sys/goflate`, see [GoStandardLibrary.md](GoStandardLibrary.md). `sys/os` holds three
system areas. Printing is core and maps to `TerminalOutputWrite` (503). The
`i8.rand` to `f64.rand` opcodes are the `random` library (13), off unless
`--enable=random`, and draw from
`CXProgram.ProgramRandomSource`, which maps to `RandomSeedRead` (901) once
every run is seeded.

Discouraged, because they break self-containment (#822). Each is off by
default and has a deterministic alternative.

| library | why | instead |
|---|---|---|
| `clock` | reads the host clock, nothing is recorded | take the time as a program argument, or read `net.Clock` under `--net-replay` |
| `random` | draws from `math/rand` unless the run seeds it | a generator written in CX from a seed argument. Chain mode seeds it and allows it |
| `graphics` | opens host windows and reads host input, nothing is recorded | the `terminal` library for a text interface |
| `js` | reaches the page, its network, camera and microphone, nothing is recorded | none, it is for programs that run in a browser on purpose, see [JavascriptLibrary.md](JavascriptLibrary.md) |

CX does not load external libraries. Each library is wrapped by hand and
gated with `--enable`, so every one of the table above, `osproc` included,
needs only its own `--enable`. An `--unsafe` flag to load outside code is
not planned (#822).

Not libraries of skycoin-cx:

- math is the type functions of the core, such as `f64.sqrt` and
  `i32.abs`, with no import. Chain mode refuses the host dependent float
  functions, and every float from spec version 2 (D194).
- json was the built-in `sys/json` until 2611240002 (D46). A CX source
  package is in skywire-cx, `dmsg-cx/json`.
- lz4 is the Go package `t0-cx-compiler-compression`, used for package files
  and manifests. A program cannot import it.
- dsp exists in neither skycoin-cx nor skywire-cx.

Utilities that still read the host:

- `cipher.KeyPairGenerate`, `cipher.SignatureSign` (secp256k1 with a random
  nonce), `cipher.MlKem768KeyPairGenerate` and `cipher.MlKem768Encapsulate`
  draw host entropy through Go.
- `cxir` writes its text to `os.Stdout` and `regexp` reports a bad
  expression on `os.Stderr`, past the terminal output. Both are in
  `packagekind-allowlist.txt`.

The core vm (`t3-cx-runtime-vm`) imports `t1-cx-core-networkbatch` for
`net.Update`. That goes away when `NetUpdate` becomes a command (T55f).

## 2. Proposal

### One prefix for the host

`sys/` holds only system packages, and they are the only packages that
issue host commands and that a policy gates. Utilities lose the prefix and
their names are reserved. The full table is in skycoin-cx#698 and in
`PackageClassNamesProposed`.

| today | proposed |
|---|---|
| `sys/os` | `sys/fs`, `sys/term`, and `os.Exit` in `sys/proc` |
| `sys/osproc` | `sys/proc`, and `EnvironmentVariableRead` in `sys/env` |
| `sys/cxshell` | `sys/shell` |
| `sys/net`, `sys/time` | unchanged |
| `sys/gl`, `sys/gltext`, `sys/glfw`, `sys/al` | `sys/gpu`, `sys/gputext`, `sys/window`, `sys/audio`, optional |
| `sys/string`, `sys/regexp`, `sys/cipher`, `sys/reflect`, `sys/serialize`, `sys/meta`, `sys/cxir`, `sys/compiler`, `sys/cx` | the same names without `sys/` |

That gives 11 system packages and 9 utilities. Opcode numbers, library
numbers and `--enable` names stay, so images, chain state and command lines
do not change.

### Enforcement

- Go side, built now. `TestFunctionalPackageKindUtilityImports` fails when a utility's
  Go package imports a system package, the host command layer or a host
  standard package, under every build tag. A new built-in package without a
  row fails `TestFunctionalPackageClassTableCoversDefaultPackages`.
- Compiler side, with the rename. A built-in utility has no host opcodes, so
  `ImportCheck` only has to refuse a `sys/` path that is not a system row.
  A CX source package declared as a utility in its `cx.project` that imports
  a `sys/` package, directly or through another package, is a compile
  error. The loader reports the `sys/` packages the whole program uses, and
  the policy of T55d must allow each of them.
- Run side. Host commands are built only by system opcodes, and the policy
  step sits in front of the provider (Sandbox.md section 3), so a utility
  cannot reach the host even through a bug in the compiler check.

### Local dependencies

Today an import resolves only under `$CXPATH/src` (`--cxpath`, else
`CXPATH`, else `~/cx`, in `t8-cx-command-cx/source-parse-compile.go`). That is one
global workspace per user, outside the project and not versioned with it.

```
myproject/
  cx.project        name, language version, one line per dependency: path, version, BLAKE3 of its tree
  main.cx
  geometry/         a package of the project, import "geometry"
  vendor/
    github.com/someone/json/   copied source, committed with the project
```

An import resolves in this order, and nothing else is searched:

1. a package of the project, the directory under the project root;
2. `vendor/<path>` under the project root;
3. the standard library inside the cx binary, the built-in packages and any
   CX source library embedded with `go:embed`.

The project root is the nearest directory with `cx.project`, from the first
source file up, else the directory of the source file. `cx vendor` copies a
dependency from a local path or a git URL into `vendor/` and records its
hash. It is the only step that fetches, and a build checks the hashes and
runs offline. `CXPATH`, `--cxpath` and `~/cx` are removed, and `cx --new`
makes a project in the current directory.

cx already works this way for Go. Its modules are vendored in `vendor/`,
the toolchain is pinned, `make check-reproducible` compares two builds, and
docs/dependencies.md lists every module with its reason.

### Compatibility

The rename is a new language version. Old paths are refused with a compile
error that names the new path, as the `osproc` move did in 2611290003, with
no warning period (no migration shims). Chain specs pin `language_version`
and replay compiled images, which store opcode numbers, so existing chains
keep their behaviour.
