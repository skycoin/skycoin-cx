# Conventions

Every rule of this repository in one list. Each item links to its detailed
document or check script.

1. **Tiers.** Every Go package sits one level below the root as
   `t<N>-<name>`, where N is 1 plus the highest tier it imports. It imports
   no package of a higher layer, `core` and `host`, then `runtime`, `library`
   and `compiler`, then `command` and `tools`, and the systems of one layer do
   not import each other in a circle. A `core` package is used by more than
   one system or by another core package, without counting tests. Only
   `library`, `command` and `tools` packages import a `host` package. `make
   check-tiers` runs [check-tiers.sh](../check-tiers.sh). See the layout
   section of the [README](../README.md#repository-layout). The packages of
   the `t0-cx-library-driver` and `t9-cx-command-cxos` modules sit one
   level below their folder.
2. **Explicit Init.** No `func init()` outside package main. Setup is an
   exported Init function that the cx command (`t8-cx-command-cx`) calls in order. `make
   check-inits` runs [check-inits.sh](../check-inits.sh) against
   [init-allowlist.txt](../init-allowlist.txt), which only shrinks.
3. **No interface embedding.** An interface lists its methods and never
   embeds another interface. `make check-ifaces` runs
   [check-ifaces.sh](../check-ifaces.sh) against
   [iface-allowlist.txt](../iface-allowlist.txt).
4. **No recover.** No code outside `vendor/` calls `recover`. `make
   check-recovers` runs [check-recovers.sh](../check-recovers.sh) against
   [recover-allowlist.txt](../recover-allowlist.txt).
   `make check-panic` runs [check-panic.sh](../check-panic.sh) against
   [panic-allowlist.txt](../panic-allowlist.txt), which only shrinks and
   gives the reason each remaining file still panics.
   `make check-assert` runs [check-assert.sh](../check-assert.sh) against
   [assert-allowlist.txt](../assert-allowlist.txt) the same way for asserts.
5. **Two classes of error.** Path, file and network failures return their
   module's error struct, and every other failure is a crashing assert from
   `t0-cx-core-assert`. See [ErrorHandling.md](ErrorHandling.md).
6. **Naming.** Self describing, hierarchical, lexicographically prefixed
   names in Java type name style. See the Naming section of
   [AGENTS.md](../AGENTS.md#naming) and
   [skycoin-cx#212](https://github.com/skycoin/skycoin-cx/issues/212).
   A Go file of a tier folder is named after what it declares, subject
   first, in lower case words joined by hyphens, with Go's suffixes such as
   `_test`, `_js` and `_tinygo` kept after an underscore. `make
   check-file-names` runs [check-file-names.sh](../check-file-names.sh)
   against [file-names-allowlist.txt](../file-names-allowlist.txt), which
   only shrinks. See
   [skycoin-cx#754](https://github.com/skycoin/skycoin-cx/issues/754).
   A Go file declares at most one package level type and is named after it,
   with the type's methods and its `<Type>...` functions beside it, so the
   files of a system sort together. `make check-file-types` runs
   [check-file-types.sh](../check-file-types.sh) against
   [file-types-allowlist.txt](../file-types-allowlist.txt), which only
   shrinks. See
   [skycoin-cx#756](https://github.com/skycoin/skycoin-cx/issues/756).
7. **Opcode numbers are fixed.** Every opcode has a fixed number in
   `constants.OpcodeLifecycleTable` in
   [t1-cx-core-opcodetable/opcode-lifecycle-table.go](../t1-cx-core-opcodetable/opcode-lifecycle-table.go), mirrored in
   [opcodes.csv](opcodes.csv). A new opcode takes the next number after the
   highest. A deleted opcode keeps its row as deprecated, gets no handler, and
   its number is never reused before the row's reassignable version.
   Every live opcode also has a row in `constants.OpcodeDefinitionTable` in
   [t1-cx-core-opcodetable/opcode-definitions.go](../t1-cx-core-opcodetable/opcode-definitions.go)
   with its handler and signature. `make generate-opcodes` writes the
   signature tables from it and `make check-opcodes` fails when they are out
   of date (decision D21).
8. **Opcode lifecycle.** Each row records the version the number was added,
   deprecated and becomes reassignable, 0 for the last two while live and 0
   added for opcodes older than versioning. Reassignable is the deprecated
   version plus one year (`OpcodeReassignmentIntervalYears`), same month and
   day, release 0001, so deprecated 2611200001 is reassignable from
   2711200001, and 29 February moves to 1 March. Every event is listed in
   order in [t1-cx-core-opcodetable/opcode-history-language-version.go](../t1-cx-core-opcodetable/opcode-history-language-version.go).
   A renamed opcode keeps its number and row, which takes the new name, and
   `constants.OpcodeRenameTable` records the old name and the version as a
   `renamed` event. An old name is a compile error and is never reused.
   `go test ./t1-cx-core-opcodetable` fails when the table, the CSV and the history
   disagree.
9. **Language version.** The integer `yymmddnnnn`, the release date and the
   release number that day, for example 2611200001 is 2026-11-20 release
   0001. `constants.LanguageVersionCurrent` is stored in every serialized
   program and `Deserialize` rejects any other version. See the Language
   versions section of [LanguageGuide.md](../LanguageGuide.md#language-versions).
10. **Branching.** `main` is the only long-lived branch. One branch and one
    pull request per change, merged into `main` after the `check` jobs pass.
    See [CONTRIBUTING.md](../CONTRIBUTING.md#git-branching-model).
11. **Changelog.** Every user visible change adds a line under `Unreleased`
    in [CHANGELOG.md](../CHANGELOG.md) with its issue or pull request number.
12. **Compiler IR.** What the compiler emits, the in-memory program and its
    serialized form, is described in [IR.md](IR.md). A change to the IR or
    the serialized form updates it.
13. **Object model.** Every IR object type has a Def file, an `<Obj>Mng`
    manager that is the only place objects are allocated and released, and
    an `<Obj>Gid` generational index. One `CxIrState` owns every manager,
    no pointer to an object is kept at rest, and every manager's Len is 0
    after teardown. Files are named `<obj>_def.go`, `<obj>_mng.go`,
    `<obj>_gid.go`, `<obj>_fon.go` and `<obj>_fof.go`. The Gid and manager
    files are generated by `make generate-objmodel`, and `make
    check-objmodel` runs [check-objmodel.sh](../check-objmodel.sh). See
    [ObjectModel.md](ObjectModel.md).
14. **Built-in libraries live under `sys/`.** A library implemented inside
    the compiler and runtime is a system library named `sys/<name>`, for
    example `sys/string`. It is marked as built in where it is documented,
    and a program must still import it explicitly (`import "sys/string"`).
    Using a `sys/` package without the import, or importing it without
    `sys/`, is a compile error. Its functions have verbose upper camel case
    names, for example `string.OrderingByByteValue`, and are never exposed
    as operators. `packages.DefaultPackages` in t0-cx-core-syspackages lists them. See
    #380 and #379.
15. **GC reach.** The vm executor (`t3-cx-runtime-vm`) and the IR base
    (`t2-cx-runtime-ir`) never import t3-cx-core-ast or the collector
    (`t2-cx-core-gc`), which only t3-cx-core-ast imports. Every other place that
    allocates on the heap, ticks the collector or touches a GC root table
    has a two line `GCREACH:` comment above it or above its function. `make
    check-gcreach` runs [check-gcreach.sh](../check-gcreach.sh). See
    [GarbageCollector.md](GarbageCollector.md).
16. **System libraries.** File access, networking, processes and the hash and
    signatures of `sys/cipher` (see [CipherLibrary.md](CipherLibrary.md))
    are system libraries. Each function of a library that is hardcoded as
    opcodes, `file`, `net` and `cipher`, is its own row of the opcode table, in the
    opcode group of its library with the build tag of its package, named
    from the library down, `constants.OpcodeCipherHashStateNew`. Nothing is
    loaded or registered at run time (decision D119). The loader refuses a
    program that uses an opcode of a library its run does not enable, once
    before the run, so the run loop never checks a library. `osproc.Run` of the
    osproc library is still called through the opcode `LibraryCall` with a
    library number and a function number, and the run checks at every
    call that the library is enabled. The other osproc functions are
    opcodes 978 to 983 in `OpcodeGroupOsproc`, whose handlers share the
    package of the file library, so opcodegen tells them apart by number.
    Library numbers (`constants.LibraryTable`) and the function numbers of
    each library (`constants.LibraryFunctionLifecycleTable`) in
    [t1-cx-core-opcodetable/library-table.go](../t1-cx-core-opcodetable/library-table.go) follow rules 7
    and 8: fixed for life, a new one takes the next number, a deleted one is
    deprecated and not reused before its reassignable version, 0 is never
    assigned. `constants.LibraryPolicyEnabledWhenImported` is the default
    for a library `--enable` does not name. Each live function called
    through `LibraryCall` has a row of
    `constants.LibraryFunctionDefinitionTable` with its handler and
    signature, from which t2-cx-core-opcodegen writes one switch per library
    (decision D96). See the System libraries section
    of [LanguageGuide.md](../LanguageGuide.md#system-libraries) and #492.
17. **Variable scoping.** A name in a function body is a local, a
    parameter or result, or a global the function declares, and nothing
    else. Every function lists the globals it uses in a `global`
    statement at the top of its body, its own package's included, and
    reaches a global of another package as `package.name` or through an
    import into scope. No name may shadow another: a local, parameter,
    result, loop variable or `:=` name never has the name of a global, an
    imported package, a function or a type of its package, or a variable
    of an enclosing block. The compiler keeps the statements in
    `t4-cx-compiler-astbuild/scope-global-declare.go`, checks each use where a body resolves
    a global (`GlobalSymbolGet`) and each declaration where it enters the
    symbol table (`SymbolsTableUpdate`).
    `import "pkg"` reaches the members of `pkg` only as `pkg.name`. An
    import into scope, `import . "pkg"` or `import (a, b) "pkg"` for the
    package and `import file . "pkg"` or `import file (a, b) "pkg"` for
    its file, adds the names as shorthands that compile to `pkg.name`. A
    name brought into scope never masks a local, parameter, result,
    global, function, type, imported package or name of another import.
    Masking is a compile error, and a warning in a function under a
    `//cx:masking warning` directive on the line before it. The compiler
    keeps the imports in `t4-cx-compiler-astbuild/scope-import-directive.go`, resolves a
    shorthand where a body names an identifier (`PrimaryIdentifier`) or
    a type (`DeclarationSpecifiersStruct`), and checks masking once the
    declarations of a package are known (`ImportScopedCheck`) and where a
    local enters the symbol table. See the Global variables, Scopes and
    shadowing and Imports into scope sections of
    [LanguageGuide.md](../LanguageGuide.md), #486 and #487.
18. **Strings on the run path.** The old loop does no string operation
    on its run path outside printing, failure branches and the boundaries
    to Go and the OS. Every one it can reach has a `VIOLATION STRHOT-nnn:`
    comment above it or above its function, with the code and class of
    [strhot-codes.txt](../strhot-codes.txt). `make check-strhot` runs
    [check-strhot.sh](../check-strhot.sh). See
    [StringsHotPath.md](StringsHotPath.md) and #412.
19. **Execution records.** Every program of `tests/` is either an execution
    record in [tests/execution-records.txt](../tests/execution-records.txt),
    its program, input and output hashes and exit code, or excluded there
    with a reason. `TestIntegrationExecutionRecords`, part of `make check`, runs each
    record on the old loop, vm, the round trip through the image and the
    built executable and fails on any other result. `make records` writes
    the file from the old loop and is never part of `make check`. See
    [ExecutionRecords.md](ExecutionRecords.md) and #507.
20. **Host separation.** Only the host reaches files, sockets, the clock,
    random numbers, processes, the terminal and windows. Every other place
    that does has a `VIOLATION HOST-nnn:` comment with the code and class of
    [host-codes.txt](../host-codes.txt), and `make check-hostseparation`
    fails on a new one. See [HostSeparation.md](HostSeparation.md).
