# Prefix and order

Rules R4, R12, R15 and R17 of
[NamingStandard.md](../../../docs/NamingStandard.md).

## Share a prefix, not a folder (R12)

"related things share prefix, not folder." `cxos.file`, `cxos.file-block`
and `cxos.file-log` sort together because they share `cxos.file`, not because
they sit in one directory. Systems are "separate, independent".

## General to specific (R4)

Each level and each word narrows the one before it. `cxos.network-ordered`
and `cxos.network-unordered` sort next to each other. `cxos.ordered-network`
would not.

## Number in import order (R15)

Projects and systems carry a number in import order, 01, 01.01, 01.02, 02.
An item imports only items with a smaller number. The projects are

| Number | Project |
|---|---|
| 01 | cxos |
| 02 | websh |
| 03 | cx |
| 04 | cx-server |
| 05 | cx-agent |
| 06 | cx-playground |

## Numbers and names agree (R17)

Sort the items by number and by name. Where the two orders disagree the item
is banned until a rename or a reorder fixes it. The general name comes first
in both orders. `cx` (03) is numbered before the more specific `cx-server`
(04), `cx-agent` (05) and `cx-playground` (06), which extend its words. A
more specific name with a lower number than the name it extends is a
finding. Inside one system the same holds for objects, so if
`cxos.file-log.un` imports `cxos.file-log.re`, `re` takes the lower number.
Fix a finding by renaming or by renumbering, never by leaving it.

Compare whole words, not letters. `cxos` does not extend `cx`, because
`cxos` is one word and `cx-server` is `cx` plus `server`.
