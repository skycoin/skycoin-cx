# Cross-platform determinism evidence

The `check` workflow collects measurements in its existing four native jobs
and Go wasm job, with 386 on the Linux amd64 job. ARM64 runs natively on
`ubuntu-24.04-arm`. One small final job compares all six lanes. It does not
replace `make check`, the VM/LLVM tests, or `make test-wasm`.

## The profile and corpus

`TestChainDeterminismEvidence` runs alone in a freshly built test executable,
using the same old loop and default four-byte CX pointers on every target.
It resets compiler state and preserves the source basename for each example.
It publishes and replays counter, genetic, slices and contract, exporting
every previous hash, resulting SHA-256 state hash and step count. The test
also checks semantic refusal codes, re-signed false step counts, unchanged
input states, exact/one-less step limits and recovery after refusal. It
exports 29 case rows. A refused step has no resulting candidate state or
step count: its row identifies the retained state and uses `-` for the count.

This is the old-loop **test-driver** profile. Existing CLI publish/replay
checks in `check-chain-386.sh` and `check-chain-wasm.sh` remain in place.
VM, LLVM and `ptr64` are different profiles and are not compared to it.
Spec version 2 excludes floats and host operations. The exact spec and
language version come from the tested code, not illustrative documentation.

`TestRecordDeterminismEvidence` regenerates the unsigned T55a golden record,
checks its bytes and head, reads it back and exports its format, entry count,
SHA-256 of the encoded bytes and BLAKE3-256 head. It never writes fixtures.
This qualifies command encoding, not recording providers or T55c.

TinyGo has a separate capability artifact. Its MCU smoke test runs the image
VM; its wasm build lacks the required argument/file bridge. Neither is
claimed as chain agreement, and no placeholder hashes are compared.

## Collection

From a clean committed checkout, with a current Node for wasm:

```
make determinism-evidence DETERMINISM_LANE=ubuntu-latest
make determinism-evidence DETERMINISM_LANE=linux-386 DETERMINISM_TARGET=386
make determinism-evidence DETERMINISM_LANE=go-wasm DETERMINISM_TARGET=wasm
```

Native lane names must match the host; macOS and Windows record the actual
architecture. `DETERMINISM_DIR` overrides the output location. It must not
already exist: stale data must not be mistaken for a new run.

The standard-library-only `t0-cx-tools-determinism` builds the two test
executables with the same tags, cgo off, empty GOFLAGS/GOEXPERIMENT and the
baseline Go architecture features (amd64 v1, arm64 v8.0, 386 sse2). It runs
wasm directly with Node and Go's matching `wasm_exec_node.js`. Temporary
executables are hashed and removed; they are not uploaded. No publisher
secret key is written or uploaded. Random signing nonces are not equality
fields; replay checks signatures and semantics locally.

Each lane contains `manifest.json`, `chain.tsv`, `chain-spec.txt`, `chain-output.txt`,
`record.tsv`, `chain-test.log` and `record-test.log`. The manifest binds the
commit, repository, workflow/run/attempt/job, runner image, host/target,
Go/Node versions, build tags, profile, corpus hash, binary SHA-256 values,
file sizes/hashes and producer completion. A failed preceding CI step keeps
the producer incomplete even if these measurements themselves pass.

The corpus hash binds the names and byte hashes of the chain examples,
calls, record fixtures and evidence/fixture construction tests. The commit
binds the remaining runtime/compiler sources. `.gitattributes` preserves
fixture line endings; output and state bytes are never normalized.

## Comparison and failure

```
make determinism-compare DETERMINISM_DIR=bin/determinism-artifacts
```

Use the checkout of the exact tested commit. The comparator always requires
the four native lanes, linux-386 and go-wasm. It rejects missing/duplicate
lanes or cases, incomplete producers, changed checksums, malformed or
truncated rows, unknown schemas, incompatible profiles and mixed provenance.
It compares counts, refusal codes and hashes exactly and names the first
different lane/case. It only parses artifacts; it never executes their code.
File sizes are bounded, symlinks are refused, and file names are fixed.

CI uploads available diagnostics even after failures, retains artifacts for
14 days, and does not convert cancelled or incomplete coverage into success.
The final job also requires the original producer jobs to succeed. Action
versions are pinned and workflow permissions remain `contents: read`.

Comparator unit tests use synthetic six-host reports to exercise corruption
and missing-evidence controls. They do not claim those hosts were executed.
Actual cross-platform qualification comes only from the six CI producers.
Unexpected differences are findings to reproduce and review, never reasons
to loosen equality or regenerate fixtures automatically. Agreement applies
to this corpus/profile; it does not prove all-input or future equivalence.

CX09 contribution: Abdullah Yuri Kang / DeepKang-Labs. Architectural
guidance and technical review: Skycoin CX Project; acceptance remains with
the project lead and maintainers.

For offline comparison, explicitly set `GITHUB_REPOSITORY`, `GITHUB_SHA`,
`GITHUB_RUN_ID`, `GITHUB_RUN_ATTEMPT` and `GITHUB_WORKFLOW` to the intended
run values. Missing context deliberately fails.
