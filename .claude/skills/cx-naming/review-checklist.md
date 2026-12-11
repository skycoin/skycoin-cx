# Review checklist

Applies [NamingStandard.md](../../../docs/NamingStandard.md) R1 to R20. Work
through the steps in order and write findings as you go.

1. List the names. Every project, system and object under review, with its
   number. For Go identifiers use `make names-csv` and `make check-names`
   ([NamingWorkflow.md](../../../docs/NamingWorkflow.md)).
2. Check levels, dots and separators (R11,
   [levels-and-separators.md](levels-and-separators.md)). At most two dots,
   hyphens only inside a level, project prefix present, no org prefix.
3. Check prefixes and order (R4, R12, R15, R17,
   [prefix-and-order.md](prefix-and-order.md)). Related items share a prefix,
   numbers follow import order, number order and name order agree.
4. Check the import graph ([imports-and-depth.md](imports-and-depth.md)).
   Cross-system imports (R13), upward imports (R15), cycles (R16), depth
   (R14) and skipped layers (R18).
5. Check the clean core ([clean-core.md](clean-core.md)) for any change to
   the compiler or interpreter (R19).
6. List the vague names with fixes ([vague-words.md](vague-words.md)). One
   line each, the name, the rule it breaks and the proposed name.

## Output format

Synth asked for this form. The lines below show the form only, not real findings. First the items, numbered, one per line, project
level first and then project.system.

```
01 cxos
01.01 cxos.file
01.02 cxos.file-block
02 websh
03 cx
```

Then the imports as `(x, y)` tuples, meaning x imports y, ordered by x,
project level first and then project.system.

```
(02, 01)
(03, 01)
(03, 02)
(03.01, 01.01)
```

Then the findings, one per line with its rule, and the vague names with
their fixes.

```
R13 cross-system import (01.02, 01.01)
R20 programhost -> <proposal>
```
