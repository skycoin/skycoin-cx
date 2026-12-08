#!/bin/sh
# Checks the file name rule of docs/Conventions.md (#754). A Go file in a tier
# folder is lower case words joined by hyphens, two or more, before any _suffix
# such as _test, _js or _tinygo. The files listed in file-names-allowlist.txt
# are still to be renamed, and the list only shrinks.
export LC_ALL=C
A=file-names-allowlist.txt
F=$(mktemp)
find . -path './t[0-9]*-*/*.go' | sed 's#^\./##' | awk '{
	base = $0; sub(/^.*\//, "", base); sub(/\.go$/, "", base)
	subject = base; sub(/_.*$/, "", subject)
	if (subject !~ /^[a-z0-9]+(-[a-z0-9]+)+$/) print
}' | sort >"$F"
rc=0
for f in $(comm -23 "$F" "$A"); do echo "file name is not two or more lower case words joined by hyphens, name it after what it declares: $f"; rc=1; done
for f in $(comm -13 "$F" "$A"); do echo "fixed, remove from $A: $f"; rc=1; done
echo "$(wc -l <"$A") allowlisted Go file names still to rename"
rm -f "$F"
exit $rc
