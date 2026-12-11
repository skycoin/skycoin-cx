# Vague words

Rules R2, R7 and R20 of
[NamingStandard.md](../../../docs/NamingStandard.md).

## Noise words (R2)

Never used: Data, Info, Item, Thing, Stuff, Misc, Manager, Handler, Helper,
Util, Process, Do, Tmp, Temp and Message.

Only with what they belong to, never alone or with only a type word: Value,
Result, Object, Tool and Name. `ConstantValue` is fine, `value` and
`resultI32` are not.

Also rejected earlier (S11): Error, Code and Unwrap as generic names, tool
name, and Log, Record and Checkpoint for the file journal (use FileLogRe and
FileLogUn).

## Names Synth rejected on 2026-12-11 (R20)

| Rejected | Why | Replacement |
|---|---|---|
| cx-driver | says nothing about what it drives | cxos |
| cxshell | the project word stuck on a generic word | shellscript |
| blockimage | no project prefix (R11), words run together | cxos.file-block |
| cx.program, programhost, ProgramRun | "shit lang, vague", program names nothing specific | none set. Name the specific thing, and put the proposal to Synth |

## Spotting a vague name

Ask the three questions of the standard's procedure. What does it hold or do,
who produces it, what kind of thing is it. If the answer needs the code, the
name is vague. A name that would fit in any project (driver, shell, program,
host, core) is vague without its project and its object.
