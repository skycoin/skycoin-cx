# Naming workflow

This is the working procedure for names in skycoin-cx and the repositories
that follow it, such as skycoin-cx-agents. The rules and their sources are in
[NamingStandard.md](NamingStandard.md) (R1 to R10). The plan for the renames
still to do is in [NamingPlan.md](NamingPlan.md). This page says how to apply
them to each kind of name, and how to scan, check, export and normalize.

## Names by kind

Every name follows R1 to R10. What changes by kind is the last word and where
the verb goes.

| Kind | Form | Example |
|---|---|---|
| Go package folder | `t<N>-cx-<layer>-<subject>`, the tier first | `t0-cx-tools-names` |
| Go file | lower case words joined by hyphens, named after the one type it declares, so the files of a system sort together. Methods and `<Type>...` functions sit beside the type (`make check-file-types`) | `ir-opcode.go` |
| CX project folder | `t<N>-<project>-cx`, the tier first | `t0-cxtui-cx` |
| CX file | `N` and five digits, the system times 100 plus the object, then `-<project>-<system>-<object>.cx`. Systems are numbered in import order, one type per file | `N00202-tui-terminal-input-line-read.cx` |
| Struct or class, Go type | noun phrase, subject first, no verb (R4, R5) | `AgentChatReplyQueue` |
| One-field text type | noun phrase ending in a representation word (R6) | `AgentChatUserRequestText` |
| Function or method | subject first, verb last (R4, R5) | `ProgramCompile`, `RouteGroupClose` |
| Constructor | `<Type>New` | `CXProgramNew` |
| Field | what it holds and its representation (R6, R7) | `TimeoutMilliseconds`, `AgentName` |
| Variable or parameter | the same as a field. A receiver or loop index keeps its short name | `sandboxName`, not `name` |
| Constant or code set | the set as subject, the member last | `CommandCodeQuit` |
| Boolean | a state with no `is` or `has` prefix | `connected` |

Two rules apply to every kind. No word from the R2 noise list appears, and
`Value`, `Result`, `Object`, `Tool` and `Name` appear only with what they belong
to. Nothing that leaves the process is renamed (R10). That covers CX keywords,
opcode and library names, JSON keys, flags and file formats. Such a word is
held in a typed value whose own name follows the rules.

## Scan and export

`make names-csv` writes one CSV row for every declared Go and CX name.

```
make names-csv
make names-csv NAMES_CSV=bin/names.csv REPOS="../skycoin-cx-agents"
```

The columns are `repository, language, module_or_package, file, line, column,
name, kind, parent, exported, test_file`. The kinds include package, import,
struct, field, function, method, receiver, parameter, result, local_variable,
loop_variable, constant, enum_value, global_variable and opcode. The CSV is
the input for counts, reviews and rename tables. For example

```
awk -F, 'NR>1{print $2" "$8}' bin/names.csv | sort | uniq -c | sort -rn
awk -F, 'NR>1 && $7 ~ /Info|Data|Message/' bin/names.csv
```

## Check

`make check-names` checks every Go name outside tests against the rules that
a tool can decide. These are the noise words, the bare `Value`, `Result`,
`Object`, `Tool` and `Name`, the bare `Get`, the `is` and `has` prefixes, verb
first exported functions, the package name repeated, underscores and short
abbreviations at package level, and the package folder pattern. For R6 it
reports a type, field, variable, constant, parameter or result whose last
word is a representation outside the closed list, such as `Str`, `String`,
`Id`, `Uri`, `Json`, `Num`, `Number`, `Len`, `Length`, `Size`, `Ms` and
`Sec`, or a time quantity with no unit, such as `Timeout`, `Duration`,
`Delay` and `Interval`. Another repository runs the same checker with its
own allowlist.

```
make check-names
go run github.com/skycoin/skycoin-cx/t0-cx-tools-names -check naming-rule-exceptions.txt .
```

A finding is keyed as `file|kind|parent|name`, without the line, so an edit
elsewhere in the file does not move it. `naming-rule-exceptions.txt` lists the
findings that are left, each with its reason in a comment. The check fails on
a finding that is not listed and on a listed entry that is fixed, so the
allowlist only shrinks. Never add a new name to it. Rename the name instead.

The tool cannot decide meaning. R3 (one word per concept), R7 (the kind and
the owner) and R8 (every word in the glossary) are checked by a person, using
the three questions in the procedure of NamingStandard.md. The tool also does
not know types, so whether a value name that ends in another word needs a
representation word is a person's check too.

## Usage and call stack

Before a name changes, every use of it has to be known. `-references` lists
every definition and use of each name in the Go and CX files of the scanned
repositories, with the function or `Type.Method` each use is in.

```
go run ./t0-cx-tools-names -references CXProgramRun,CXProgramStep .
go run ./t0-cx-tools-names -check naming-rule-exceptions.txt . > bin/findings.txt
go run ./t0-cx-tools-names -references-file bin/findings.txt -format csv -out bin/references.csv .
```

The file takes one name per line, an allowlist key, or a line that
`-check` prints. Text output gives `path:line:column`, then `definition`
with the declaration kind and parent, or `use` with where it is. The CSV
columns are `repository, language, file, line, column, name, role, kind,
parent, enclosing, test_file`. Comments and string literals are skipped.
The match is by token, so a local name such as `size` is listed wherever it
is declared, and the enclosing column picks the one to rename.

## Normalize

A rename batch goes as follows.

1. Take the findings for one package or one tier from `make check-names`, or
   the rows of one kind from the CSV.
2. Find every use of each name (Usage and call stack above).
3. Propose the new name and list the rules it satisfies, for example
   `Agent.Name -> AgentName (R2, R6)`. Pick words already in the glossary and
   in use in the repository.
4. Post the batch table to the dev group before it merges. An objection is
   either a broken rule, so the name is fixed, or a missing rule, so
   NamingStandard.md is amended with the objection's wording. A name is never
   just renamed again.
5. Rename. A Go struct field keeps its JSON tag, and a field without a tag
   gets one with its old name, so the JSON stays the same. Regenerate any
   generated code, such as the jsoncodec methods.
6. Run `make check`. The allowlist shrinks by the renamed entries.
7. Open one pull request per batch, with the old to new table in its
   description.
