# Dependencies

The modules outside the Go standard library that cx imports, written by
`make dependencies` from `go list` for linux/amd64. `make check` fails when
this file is out of date or when cx needs cgo. The reason of each module is in
dependencies-reasons.txt.

A package is on the compiler path when t5-cx-compiler-fullparsing imports it,
and on the executor path for t7-cx-command-core, the bare executor of cx build.
cx only means only the cx command links it. Vendored lines count the files
of the packages linked, in vendor/.

The chain of a signed log is in [cx-chain](https://github.com/skycoin/cx-chain).
The Skycoin fiber chain node, with the Skycoin daemon, visor, coin, params,
util/fee and util/useragent packages, is in
[skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber). No package
of this module imports the Skycoin daemon, daemon/gnet, daemon/pex or
util/iputil.

cx links the standard net package for the sys/net library
(t1-cx-core-networkbatch), and os/user through the shell of sys/cxshell.
The Makefile builds with the netgo and osusergo tags, so both use their pure
Go code and the default build has no cgo package.

## Default build of cx

| module | version | packages | imported by | path | cgo, asm | vendored lines | why |
|---|---|---|---|---|---|---|---|
| github.com/0magnet/afero | v1.15.1-0.20261003211811-482680d00992 | 3: github.com/0magnet/afero/internal/common github.com/0magnet/afero/mem github.com/0magnet/afero | via github.com/0magnet/websh | cx only | no | 4127 | the file system interface of websh, a fork of spf13/afero |
| github.com/0magnet/u-root | v0.16.1-0.20261223200536-a9545dcd90f3 | 1: github.com/0magnet/u-root/pkg/ls | via github.com/0magnet/websh | cx only | no | 230 | the ls and other core commands of websh |
| github.com/0magnet/websh | v0.0.1-0.20261228144129-e4183c19a239 | 4: github.com/0magnet/websh/progressive github.com/0magnet/websh/shell/sed github.com/0magnet/websh/shell github.com/0magnet/websh/shell/backingfs | t2-cx-library-cxshell | cx only | no | 8074 | the commands and the file system backing of sys/cxshell |
| github.com/benhoyt/goawk | v1.34.0 | 6: github.com/benhoyt/goawk/lexer github.com/benhoyt/goawk/internal/ast github.com/benhoyt/goawk/internal/resolver github.com/benhoyt/goawk/internal/compiler github.com/benhoyt/goawk/parser github.com/benhoyt/goawk/interp | via github.com/0magnet/websh | cx only | no | 11128 | the awk command of websh |
| github.com/clipperhouse/uax29/v2 | v2.7.0 | 1: github.com/clipperhouse/uax29/v2/graphemes | via github.com/mattn/go-runewidth | cx only | no | 2308 | the grapheme segmentation of go-runewidth |
| github.com/dustin/go-humanize | v1.1.0 | 1: github.com/dustin/go-humanize | via github.com/0magnet/u-root github.com/0magnet/websh | cx only | no | 1213 | the human sizes of the u-root ls |
| github.com/fatih/color | v1.19.0 | 1: github.com/fatih/color | via github.com/ivanpirog/coloredcobra | cx only | no | 867 | the colors of coloredcobra |
| github.com/itchyny/gojq | v0.12.21 | 1: github.com/itchyny/gojq | via github.com/0magnet/websh | cx only | no | 9601 | the jq command of websh |
| github.com/itchyny/timefmt-go | v0.1.9 | 1: github.com/itchyny/timefmt-go | via github.com/itchyny/gojq | cx only | no | 969 | the date formats of gojq |
| github.com/ivanpirog/coloredcobra | v1.0.2-0.20261108023330-9f19e1d2ab67 | 1: github.com/ivanpirog/coloredcobra | t8-cx-command-cx | cx only | no | 366 | the colors of the cx help, as in skywire and skycoin |
| github.com/klauspost/compress | v1.20.5 | 9: github.com/klauspost/compress github.com/klauspost/compress/fse github.com/klauspost/compress/internal/cpuinfo github.com/klauspost/compress/internal/le github.com/klauspost/compress/internal/regmask github.com/klauspost/compress/huff0 github.com/klauspost/compress/internal/snapref github.com/klauspost/compress/zstd/internal/xxhash github.com/klauspost/compress/zstd | t1-cx-tools-corearchive | cx only | asm | 29178 | the zstd coder of the core archive that a release cx carries (D233), in t1-cx-tools-corearchive; no core links it |
| github.com/klauspost/cpuid/v2 | v2.0.9 | 1: github.com/klauspost/cpuid/v2 | via lukechampine.com/blake3 | cx only | asm | 1362 | the CPU feature checks of the blake3 assembly |
| github.com/mattn/go-colorable | v0.1.16 | 1: github.com/mattn/go-colorable | via github.com/fatih/color | cx only | no | 89 | the colored output of fatih/color on Windows |
| github.com/mattn/go-isatty | v0.0.24 | 1: github.com/mattn/go-isatty | via github.com/mattn/go-colorable github.com/fatih/color | cx only | no | 26 | the terminal check of fatih/color |
| github.com/mattn/go-runewidth | v0.0.34 | 1: github.com/mattn/go-runewidth | via github.com/0magnet/websh | cx only | no | 1992 | the column widths of websh output |
| github.com/skycoin/skycoin | v0.28.9-0.20261202205804-946a7d56e0a5 | 7: github.com/skycoin/skycoin/src/cipher/base58 github.com/skycoin/skycoin/src/cipher/bech32 github.com/skycoin/skycoin/src/cipher/ripemd160 github.com/skycoin/skycoin/src/cipher/secp256k1-go/secp256k1-go2 github.com/skycoin/skycoin/src/cipher/secp256k1-go github.com/skycoin/skycoin/src/cipher github.com/skycoin/skycoin/src/util/calvin | t4-cx-library-cipher t8-cx-command-cx | cx only | no | 14247 | secp256k1 keys and signatures of the sys/cipher library, with their base58 and ripemd160 address encoding, and the banner font of the cx help |
| github.com/skycoin/skycoin-cx/t0-cx-library-driver | v0.0.0-20261228204513-1ab6f8cca4d2 | 4: github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox github.com/skycoin/skycoin-cx/t0-cx-library-driver/t2-cx-host-sandboxfiles | t1-cx-core-networkbatch t1-cx-runtime-profiling t1-cx-tools-corearchive t2-cx-library-cxshell t2-cx-core-fileprovider t3-cx-core-ast t3-cx-runtime-vm t4-cx-command-compilehost t6-cx-command-programrun t5-cx-library-fileopcodes t8-cx-command-cx | compiler, executor | no | 1998 | the base library layer of this repository, the file system driver of the sandbox, the host paths and the open file table |
| github.com/spf13/cobra | v1.10.2 | 1: github.com/spf13/cobra | t8-cx-command-cx | cx only | no | 6080 | the command tree and help of cx, as skywire and skycoin use it, so skywire can add the cx commands under its own root |
| github.com/spf13/pflag | v1.1.0 | 1: github.com/spf13/pflag | t8-cx-command-cx | cx only | no | 6511 | the flags of the cx help, through cobra |
| golang.org/x/crypto | v0.62.0 | 4: golang.org/x/crypto/internal/alias golang.org/x/crypto/chacha20 golang.org/x/crypto/internal/poly1305 golang.org/x/crypto/chacha20poly1305 | t4-cx-library-cipher | cx only | asm | 6645 | chacha20poly1305 of the sys/cipher Noise operations |
| golang.org/x/sys | v0.51.0 | 2: golang.org/x/sys/unix golang.org/x/sys/cpu | via github.com/mattn/go-isatty golang.org/x/term github.com/0magnet/u-root mvdan.cc/sh/v3 github.com/0magnet/websh golang.org/x/crypto | cx only | asm | 22119 | CPU feature checks of x/crypto and the terminal calls of x/term |
| golang.org/x/term | v0.49.0 | 1: golang.org/x/term | t1-cx-host-terminalos | cx only | no | 1247 | raw mode and terminal size of the sys/os terminal functions |
| golang.org/x/text | v0.45.0 | 3: golang.org/x/text/transform golang.org/x/text/runes golang.org/x/text/unicode/norm | via github.com/0magnet/afero | cx only | no | 11619 | the Unicode normalisation of afero |
| lukechampine.com/blake3 | v1.5.3 | 3: lukechampine.com/blake3/guts lukechampine.com/blake3/bao lukechampine.com/blake3 | t0-cx-core-digest | cx only | asm | 11550 | BLAKE3-256, the one hash of CX (D23), in the sys/cipher library and the execution records; TinyGo builds use the portable copy in t0-cx-core-digest |
| mvdan.cc/sh/v3 | v3.15.0 | 7: mvdan.cc/sh/v3/pattern mvdan.cc/sh/v3/internal mvdan.cc/sh/v3/fileutil mvdan.cc/sh/v3/syntax mvdan.cc/sh/v3/internal/arithm mvdan.cc/sh/v3/expand mvdan.cc/sh/v3/interp | t2-cx-library-cxshell | cx only | no | 23903 | the shell parser and interpreter of the sys/cxshell library |

## cx with the cxfx tag (cgo, make build-gui)

| module | version | packages | imported by | path | cgo, asm | vendored lines | why |
|---|---|---|---|---|---|---|---|
| github.com/0magnet/afero | v1.15.1-0.20261003211811-482680d00992 | 3: github.com/0magnet/afero/internal/common github.com/0magnet/afero/mem github.com/0magnet/afero | via github.com/0magnet/websh | cx only | no | 4127 | the file system interface of websh, a fork of spf13/afero |
| github.com/0magnet/u-root | v0.16.1-0.20261223200536-a9545dcd90f3 | 1: github.com/0magnet/u-root/pkg/ls | via github.com/0magnet/websh | cx only | no | 230 | the ls and other core commands of websh |
| github.com/0magnet/websh | v0.0.1-0.20261228144129-e4183c19a239 | 4: github.com/0magnet/websh/progressive github.com/0magnet/websh/shell/sed github.com/0magnet/websh/shell github.com/0magnet/websh/shell/backingfs | t2-cx-library-cxshell | cx only | no | 8074 | the commands and the file system backing of sys/cxshell |
| github.com/benhoyt/goawk | v1.34.0 | 6: github.com/benhoyt/goawk/lexer github.com/benhoyt/goawk/internal/ast github.com/benhoyt/goawk/internal/resolver github.com/benhoyt/goawk/internal/compiler github.com/benhoyt/goawk/parser github.com/benhoyt/goawk/interp | via github.com/0magnet/websh | cx only | no | 11128 | the awk command of websh |
| github.com/clipperhouse/uax29/v2 | v2.7.0 | 1: github.com/clipperhouse/uax29/v2/graphemes | via github.com/mattn/go-runewidth | cx only | no | 2308 | the grapheme segmentation of go-runewidth |
| github.com/dustin/go-humanize | v1.1.0 | 1: github.com/dustin/go-humanize | via github.com/0magnet/u-root github.com/0magnet/websh | cx only | no | 1213 | the human sizes of the u-root ls |
| github.com/fatih/color | v1.19.0 | 1: github.com/fatih/color | via github.com/ivanpirog/coloredcobra | cx only | no | 867 | the colors of coloredcobra |
| github.com/go-gl/gl | v0.0.0-20260331235117-4566fea9a276 | 1: github.com/go-gl/gl/v3.2-compatibility/gl | t5-cx-library-graphics | cx only | cgo | 35590 | OpenGL bindings of sys/gl |
| github.com/go-gl/glfw/v3.3/glfw | v0.0.0-20260823155953-d41da22a9587 | 1: github.com/go-gl/glfw/v3.3/glfw | t0-cx-host-glfw | cx only | cgo | 3083 | windows and input of sys/glfw |
| github.com/golang/freetype | v0.0.0-20170609003504-e2365dfdc4a0 | 3: github.com/golang/freetype/raster github.com/golang/freetype/truetype github.com/golang/freetype | via github.com/skycoin/gltext | cx only | no | 5698 | TrueType fonts of gltext |
| github.com/itchyny/gojq | v0.12.21 | 1: github.com/itchyny/gojq | via github.com/0magnet/websh | cx only | no | 9601 | the jq command of websh |
| github.com/itchyny/timefmt-go | v0.1.9 | 1: github.com/itchyny/timefmt-go | via github.com/itchyny/gojq | cx only | no | 969 | the date formats of gojq |
| github.com/ivanpirog/coloredcobra | v1.0.2-0.20261108023330-9f19e1d2ab67 | 1: github.com/ivanpirog/coloredcobra | t8-cx-command-cx | cx only | no | 366 | the colors of the cx help, as in skywire and skycoin |
| github.com/klauspost/compress | v1.20.5 | 9: github.com/klauspost/compress github.com/klauspost/compress/fse github.com/klauspost/compress/internal/cpuinfo github.com/klauspost/compress/internal/le github.com/klauspost/compress/internal/regmask github.com/klauspost/compress/huff0 github.com/klauspost/compress/internal/snapref github.com/klauspost/compress/zstd/internal/xxhash github.com/klauspost/compress/zstd | t1-cx-tools-corearchive | cx only | asm | 29178 | the zstd coder of the core archive that a release cx carries (D233), in t1-cx-tools-corearchive; no core links it |
| github.com/klauspost/cpuid/v2 | v2.0.9 | 1: github.com/klauspost/cpuid/v2 | via lukechampine.com/blake3 | cx only | asm | 1362 | the CPU feature checks of the blake3 assembly |
| github.com/madelynnblue/go-dsp | v1.0.0 | 1: github.com/madelynnblue/go-dsp/wav | t5-cx-library-graphics | cx only | no | 163 | WAV decoding of the sys/al audio functions |
| github.com/mattn/go-colorable | v0.1.16 | 1: github.com/mattn/go-colorable | via github.com/fatih/color | cx only | no | 89 | the colored output of fatih/color on Windows |
| github.com/mattn/go-isatty | v0.0.24 | 1: github.com/mattn/go-isatty | via github.com/mattn/go-colorable github.com/fatih/color | cx only | no | 26 | the terminal check of fatih/color |
| github.com/mattn/go-runewidth | v0.0.34 | 1: github.com/mattn/go-runewidth | via github.com/0magnet/websh | cx only | no | 1992 | the column widths of websh output |
| github.com/skycoin/gltext | v0.0.0-20200425002731-afdd8ff94e14 | 1: github.com/skycoin/gltext | t5-cx-library-graphics | cx only | no | 731 | text drawing of sys/gltext |
| github.com/skycoin/skycoin | v0.28.9-0.20261202205804-946a7d56e0a5 | 8: github.com/skycoin/skycoin/src/cipher/base58 github.com/skycoin/skycoin/src/cipher/bech32 github.com/skycoin/skycoin/src/cipher/ripemd160 github.com/skycoin/skycoin/src/cipher/secp256k1-go/secp256k1-go2 github.com/skycoin/skycoin/src/cipher/secp256k1-go github.com/skycoin/skycoin/src/cipher github.com/skycoin/skycoin/src/cipher/encoder github.com/skycoin/skycoin/src/util/calvin | t4-cx-library-cipher t5-cx-library-graphics t8-cx-command-cx | cx only | no | 15367 | secp256k1 keys and signatures of the sys/cipher library, with their base58 and ripemd160 address encoding, and the banner font of the cx help |
| github.com/skycoin/skycoin-cx/t0-cx-library-driver | v0.0.0-20261228204513-1ab6f8cca4d2 | 4: github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox github.com/skycoin/skycoin-cx/t0-cx-library-driver/t2-cx-host-sandboxfiles | t1-cx-core-networkbatch t1-cx-runtime-profiling t1-cx-tools-corearchive t2-cx-library-cxshell t2-cx-core-fileprovider t3-cx-core-ast t3-cx-runtime-vm t4-cx-command-compilehost t6-cx-command-programrun t5-cx-library-fileopcodes t5-cx-library-graphics t8-cx-command-cx | compiler, executor | no | 1998 | the base library layer of this repository, the file system driver of the sandbox, the host paths and the open file table |
| github.com/spf13/cobra | v1.10.2 | 1: github.com/spf13/cobra | t8-cx-command-cx | cx only | no | 6080 | the command tree and help of cx, as skywire and skycoin use it, so skywire can add the cx commands under its own root |
| github.com/spf13/pflag | v1.1.0 | 1: github.com/spf13/pflag | t8-cx-command-cx | cx only | no | 6511 | the flags of the cx help, through cobra |
| golang.org/x/crypto | v0.62.0 | 4: golang.org/x/crypto/internal/alias golang.org/x/crypto/chacha20 golang.org/x/crypto/internal/poly1305 golang.org/x/crypto/chacha20poly1305 | t4-cx-library-cipher | cx only | asm | 6645 | chacha20poly1305 of the sys/cipher Noise operations |
| golang.org/x/image | v0.48.0 | 2: golang.org/x/image/math/fixed golang.org/x/image/font | via github.com/golang/freetype github.com/skycoin/gltext | cx only | no | 764 | font and fixed point types of freetype and gltext |
| golang.org/x/mobile | v0.0.0-20261117202452-47699113848a | 1: golang.org/x/mobile/exp/audio/al | t5-cx-library-graphics | cx only | cgo | 890 | OpenAL bindings of the sys/al audio functions |
| golang.org/x/sys | v0.51.0 | 2: golang.org/x/sys/unix golang.org/x/sys/cpu | via github.com/mattn/go-isatty golang.org/x/term github.com/0magnet/u-root mvdan.cc/sh/v3 github.com/0magnet/websh golang.org/x/crypto | cx only | asm | 22119 | CPU feature checks of x/crypto and the terminal calls of x/term |
| golang.org/x/term | v0.49.0 | 1: golang.org/x/term | t1-cx-host-terminalos | cx only | no | 1247 | raw mode and terminal size of the sys/os terminal functions |
| golang.org/x/text | v0.45.0 | 3: golang.org/x/text/transform golang.org/x/text/runes golang.org/x/text/unicode/norm | via github.com/0magnet/afero | cx only | no | 11619 | the Unicode normalisation of afero |
| lukechampine.com/blake3 | v1.5.3 | 3: lukechampine.com/blake3/guts lukechampine.com/blake3/bao lukechampine.com/blake3 | t0-cx-core-digest | cx only | asm | 11550 | BLAKE3-256, the one hash of CX (D23), in the sys/cipher library and the execution records; TinyGo builds use the portable copy in t0-cx-core-digest |
| mvdan.cc/sh/v3 | v3.15.0 | 7: mvdan.cc/sh/v3/pattern mvdan.cc/sh/v3/internal mvdan.cc/sh/v3/fileutil mvdan.cc/sh/v3/syntax mvdan.cc/sh/v3/internal/arithm mvdan.cc/sh/v3/expand mvdan.cc/sh/v3/interp | t2-cx-library-cxshell | cx only | no | 23903 | the shell parser and interpreter of the sys/cxshell library |

## Other packages of this module

Modules that a tool or test runner of this module imports and cx does not link.

- github.com/pierrec/lz4/v4 v4.1.35: LZ4 compression of stored programs in t1-cx-tools-packageloader
- github.com/urfave/cli/v3 v3.14.0: the command line of t1-cx-tools-programtest
- go.etcd.io/bbolt v1.5.0: the program store of t0-cx-tools-packagestore
