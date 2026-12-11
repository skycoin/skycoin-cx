---
name: cx-naming
description: Load when naming or renaming anything in CX (skycoin-cx, skycoin-cx-agents and the projects that follow its standard), when reviewing names, or when checking project.system.object layering, numbering and imports. Applies docs/NamingStandard.md, R1 to R20.
---

# CX naming

The standard is [docs/NamingStandard.md](../../../docs/NamingStandard.md).
R1 to R10 govern identifiers, R11 to R20 govern projects, systems, objects
and their imports. These files say how to apply it. They cite the standard
by rule and do not restate it.

## Index

- [levels-and-separators.md](levels-and-separators.md): project.system.object, what the dot and the hyphen mean (R11).
- [prefix-and-order.md](prefix-and-order.md): shared prefix not folder, import order numbers, general to specific (R4, R12, R15, R17).
- [imports-and-depth.md](imports-and-depth.md): no cross-system imports, no upward imports, no cycles, constant depth, and the go list commands that check them (R13 to R18).
- [clean-core.md](clean-core.md): the compiler and interpreter use no file system, network or OS (R19).
- [vague-words.md](vague-words.md): the noise words and the names Synth rejected, each with its replacement (R2, R20).
- [review-checklist.md](review-checklist.md): the step by step review and the output format Synth asks for.

The working procedure for scans, checks and rename batches is
[docs/NamingWorkflow.md](../../../docs/NamingWorkflow.md).
