#!/bin/sh
# Checks the one type per file rule of docs/Conventions.md (#756). A Go file
# in a tier folder declares at most one package level type. The files listed
# in file-types-allowlist.txt are still to be split, and the list only
# shrinks.
export LC_ALL=C
A=file-types-allowlist.txt
F=$(mktemp)
go run ./t0-cx-tools-filetypecount >"$F" || { rm -f "$F"; exit 1; }
rc=0
for f in $(comm -23 "$F" "$A"); do echo "file declares two or more types, give each type its own file named after it: $f"; rc=1; done
for f in $(comm -13 "$F" "$A"); do echo "fixed, remove from $A: $f"; rc=1; done
echo "$(wc -l <"$A") allowlisted Go files still to split"
rm -f "$F"
exit $rc
