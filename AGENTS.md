# AGENTS.md

Rules for anyone changing this repository, people and coding agents alike.
The full list is [docs/Conventions.md](docs/Conventions.md). `make check`
enforces the tier, init, interface, naming and recover rules.

## Naming

Every name describes itself. Names are hierarchical and lexicographically
prefixed, and they use Java type name style (UpperCamelCase).

- The most general part comes first, and each later part narrows it:
  `Struct`, `StructDefine`, `StructDefineFieldAdd`.
- Related names share a prefix, so they sort next to each other:
  `RegisterClear`, `RegisterFocusLeft`, `RegisterTypeSet`.
- A name that does not say what it is is invalid. That includes single
  letters, `Tmp`, `Data`, `Info`, `Handler`, `Do`, `Get`, and the method
  names `Error`, `Unwrap`, `Code`, `Is` and `As`. The words `Temp`, `Item`,
  `Thing`, `Stuff`, `Misc`, `Handle`, `Process`, `Manager`, `Helper` and
  `Util` are invalid as well, alone or as part of a name, and no package is
  named `util`.
- Booleans, and functions that return one, take no `is` or `has` prefix.
- Words are whole words, so `Identifier` and not `ID` (rule R1). The only
  abbreviations are the usual acronyms rule R1 lists, such as `JSON`,
  `UDP`, `URL` and `CX`.

The full standard, with the source behind each rule, is
[docs/NamingStandard.md](docs/NamingStandard.md).

`make check-names` fails on a Go name that breaks these rules, as listed in
[docs/NamingPlan.md](docs/NamingPlan.md). The exceptions are listed with their
reasons in `naming-rule-exceptions.txt`, which only shrinks.

`make names-csv` lists every declared Go and CX name with its file, line and
kind, for review. Add `REPOS="../skycoin-cx-forth"` to scan more repositories.

## Tests

Tests are functional or integration tests. Unit and trivial tests are removed
once what they check is covered by a functional or integration test. The
classes, the inventory and the layout are in [docs/Testing.md](docs/Testing.md).

## Host paths

A host path is a base directory and a relative part. The part inside the
project or working folder is printable ASCII of at most 255 bytes, and the
system part above it may hold other bytes, with a warning. The policy, with
Synth's decision of 2026-12-09, is [docs/HostPaths.md](docs/HostPaths.md).

## Changes

- `make check` passes before every push.
- One branch and one pull request per change, merged into `main`.
- No coding tool attribution in commits or pull requests.

## Decisions

A question that needs the project lead's decision is a decision request.

- A progress report only says that decisions are open. The requests go in a
  separate message, one per message or all of them grouped in one.
- Every request has a number that never changes and is never reused, and a
  self describing name, for example `D12 GlobalSamePackageDeclarationDecision`.
  The lead can answer by number.
- Each request states what exists now with real names and files, asks one
  question, gives the options as full sentences that each say what changes,
  and ends with a recommendation and its reason.
- An unanswered request that the lead leaves to us takes the recommended
  option, and the report says so.
- The answer is recorded on the matching issue, or in the pull request that
  carries it out.
