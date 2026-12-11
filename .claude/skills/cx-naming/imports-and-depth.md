# Imports and depth

Rules R13 to R18 of
[NamingStandard.md](../../../docs/NamingStandard.md#the-structure-rules).

| Rule | Check |
|---|---|
| R13 | A system never imports another system of the same project. Objects inside one system may import each other. |
| R14 | Import chains are short, and the same length for items at the same level. |
| R15 | No item imports one with a higher number. |
| R16 | No cycle. |
| R18 | No import that skips a layer of its own project. Discouraged, report it. |

## Listing the graph with go list

Run from the module root. The repository has more than one module, so run it
in each, such as the root, `t0-cx-library-driver` and `t12-cx-runtime-cxos`.

```
mkdir -p bin && go list -f '{{.ImportPath}}{{range .Imports}} {{.}}{{end}}' ./... > bin/imports.txt
```

Keep only edges inside the project, one `from to` pair per line.

```
awk '{for (i = 2; i <= NF; i++) if ($i ~ /^github.com\/skycoin\//) print $1, $i}' bin/imports.txt | sort -u > bin/edges.txt
```

Map each package to its project.system and number by hand or with a small
table, then read the edges.

- Cross-system (R13). An edge whose two ends are different systems of one project.
- Upward (R15). An edge whose `to` has a higher number than its `from`.
- Cycle (R16). `go build` already refuses a package cycle. A cycle between systems, which no single package shows, appears when the edges are mapped to systems. `tsort bin/system-edges.txt` prints `input contains a loop` for one.
- Depth (R14). The longest chain from each item, in system edges. Items at one level should have the same depth.
- Skipped layer (R18). An edge from layer N to layer N minus 2 or lower inside one project.

`go list -deps` gives the full closure of one package when a single chain
needs tracing. `make check-tiers` checks the tier numbers of folder names,
which are a depth and not the R15 order number.
