# Levels and separators

Rule R11 of [NamingStandard.md](../../../docs/NamingStandard.md#the-structure-rules).

A name has one, two or three levels.

| Level | Form | Example |
|---|---|---|
| project | `project` | `cxos` |
| system | `project.system` | `cxos.network-ordered` |
| object | `project.system.object` | `cxos.file-log.re` |

- The dot separates levels and means nothing else. At most two dots.
- A hyphen joins words inside one level. `file-log` is one system.
- Every name starts with its project.
- No org prefix. `skycoin.cxos` adds a dot and is wrong.

Good

- `cxos.file-block`
- `cxos.host-execution`
- `cxos.terminal`

Bad, and why

- `blockimage`. No project prefix, and the words run together.
- `skycoin.cxos.file`. The org prefix adds a level.
- `cxos.file.log.re`. Three dots. `file.log` should be the one system `file-log`.
- `cxos-network-ordered`. The hyphen hides the level. Write `cxos.network-ordered`.
- `file-log.re`. Project missing as prefix.

Identifiers inside the code keep UpperCamelCase (R4, R5), for example
`FileLogReOperationSequence`. R11 is for project, system and object names,
such as modules, package folders, CX packages and CX files.
