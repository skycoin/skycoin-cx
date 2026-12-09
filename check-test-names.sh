#!/bin/sh
# Checks the test name rule of docs/Testing.md. A Go test in a tier folder is
# named TestFunctional<Subject>, TestIntegration<Subject> or TestUnreachableAssert<Subject>.
# TestMain and the Benchmark, Fuzz and Example functions are not checked. The
# tests listed in test-names-allowlist.txt are still to be renamed or removed,
# and the list only shrinks.
export LC_ALL=C
A=test-names-allowlist.txt
F=$(mktemp)
find . -path './t[0-9]*-*/*_test.go' | sed 's#^\./##' | sort | xargs awk '
/^func Test[A-Za-z0-9_]*\(/ {
	name = $2; sub(/\(.*$/, "", name)
	if (name != "TestMain" && name !~ /^Test(Functional|Integration|UnreachableAssert)/) print FILENAME " " name
}' | sort >"$F"
rc=0
comm -23 "$F" "$A" | while read -r f; do echo "test is not named TestFunctional<Subject>, TestIntegration<Subject> or TestUnreachableAssert<Subject>, see docs/Testing.md: $f"; done
comm -13 "$F" "$A" | while read -r f; do echo "fixed, remove from $A: $f"; done
[ -z "$(comm -3 "$F" "$A")" ] || rc=1
echo "$(wc -l <"$A") allowlisted Go test names still to rename or remove"
rm -f "$F"
exit $rc
