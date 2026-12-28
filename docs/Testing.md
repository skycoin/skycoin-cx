# Testing

This is the test policy for skycoin-cx and the repositories that follow it.
Synth, the lead developer, set it in the dev group on 2026-12-05: "Prefer
functional and intergration tests. And remove unit tests."

## Classes

Every test belongs to one class.

| Class | What it does | Policy |
|---|---|---|
| trivial | Checks nothing meaningful, such as a constant equal to itself, a non-nil constructor or a call with no check on its output | removed |
| unit | Calls one internal function, method or type directly with hand-built input and checks its return value | removed |
| functional | Exercises one feature through its public entry point and checks what a caller sees, for example compiling and running CX source and checking the output | kept |
| integration | Runs several parts or processes together, such as built binaries on files, HTTP servers and clients, a browser, wasm under Node or a replay of a whole session | kept |
| unreachable assert | Checks a defensive assert that no real input can reach, see Unreachable-assert tests below | kept |

A unit test is removed only after the behavior it checks is covered by a
functional or integration test. Where nothing covers it, the functional or
integration test is written first, in the same pull request.

The static `check-*.sh` guards check source, not behavior, so they are not
tests in this sense and stay.

### Unreachable-assert tests

An unreachable-assert test checks a defensive assert that no real input can
reach, such as the misuse, retirement and assert tests that
t0-cx-tools-objmodelgen generates beside each `_mng` file, or a lookup of an
unknown Gid. No CX program can trigger these asserts, so a functional test
cannot cover them, and the unreachable-assert test is the only thing that
keeps them working. It is named `TestUnreachableAssert<Subject>`.

A test qualifies only when the path it checks is unreachable from any program
or public entry point. An unreachable-assert test is not a substitute for
functional coverage. Behavior a program can reach is covered by a functional
or integration test, even when an unreachable-assert test exercises the same
code.

### Benchmarks and fuzz targets

Benchmark and Fuzz functions are measurements, not tests, so they are kept
and are not classed. A benchmark measures speed or allocations and a fuzz
target searches for crashing input. Example functions are documentation and
are kept too.

Source text is untrusted, so it must never make the compiler panic. `make
test-fuzz` gives random text to the two lexers and to the whole compile for
15 seconds each, and CI runs it. Text that made one panic is added to the seeds
of its target, which every `go test` runs.

## Inventory

[TestInventory](TestInventory/summary.md) lists every test in skycoin-cx,
skycoin-cx-agents, skycoin-cx-fiber, skycoin-cx-playground, skycoin-cx-forth,
skycoin-cx-playground-android and skywire-cx as of 2026-12-05, one CSV per
repository. Each row gives the class, a confidence, what the test checks and,
for a unit or trivial test, the test that already covers the same behavior or
`none`. The classes of the larger Go groups were decided per file, so a row
marked `confidence=low` is checked by hand before its test is removed.

## Layout

A kept test says its class by its name or its folder. A Go test is named
`TestFunctional<Subject>`, `TestIntegration<Subject>` or
`TestUnreachableAssert<Subject>`, so `go test -run TestIntegration` selects one class. `make check-test-names` runs
[check-test-names.sh](../check-test-names.sh) on the Go tests of the tier
folders, leaving out TestMain and the Benchmark, Fuzz and Example functions.
The tests in [test-names-allowlist.txt](../test-names-allowlist.txt) are still
to be renamed or removed, and the list only shrinks. A test that is a folder of fixtures or a
CX program goes under `functional/` or `integration/` in its `<project>.test`
or `tests` folder. The summary gives the layout proposed for each repository.

skycoin-cx uses this layout, approved on 2026-12-05:

- Go tests stay beside the code they test, named `TestFunctional<Subject>`
  or `TestIntegration<Subject>`.
- CX test programs live in `tests/functional/` or `tests/integration/` by
  their class, with the fixture folders they read beside them.
- `tests/examples/` holds the example programs. cxtest runs them too.
- cxtest and the execution records run each program in the folder that
  holds it (`ProgramDirectoryPathFind` in t0-cx-tools-testrunner), so the
  paths a program prints and opens do not name the class folder, and a
  record names its program without it.

## Order

The removal goes one repository per pull request, with the list of removed
tests and the tests added to replace them: skycoin-cx-agents first, then the
smaller repositories, and skycoin-cx last as the largest.
