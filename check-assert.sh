#!/bin/sh
# Fails on an assert of the process outside tests, vendor directories and the assert
# package, except the path:count entries of assert-allowlist.txt, which must
# only shrink. assert.SharedInvariantTrue ends the process, so a failure a
# program or its input can cause uses assert.RunInvariantTrue. Each entry gives
# the reason it remains after the count. Comment lines do not count.
export LC_ALL=C
A=assert-allowlist.txt
F=$(mktemp)
L=$(mktemp)
find . \( -path '*/vendor' -o -path ./.git -o -path ./.claude -o -path ./t0-cx-core-assert \) -prune -o -name '*.go' ! -name '*_test.go' -print |
	xargs grep -E 'assert\.SharedInvariantTrue\(' | grep -v -E '^[^:]*:[[:space:]]*//' |
	cut -d: -f1 | sed 's#^\./##' | sort | uniq -c | awk '{print $2 ":" $1}' >"$F"
rc=0
awk 'NF < 2 { print "assert-allowlist.txt entry without a reason: " $0; bad = 1 } END { exit bad }' "$A" || rc=1
cut -d' ' -f1 "$A" | sort >"$L"
comm -23 "$F" "$L" | while read -r l; do echo "assert of the process, use assert.RunInvariantTrue or return an error instead: $l"; done
comm -13 "$F" "$L" | while read -r l; do echo "changed or fixed, update $A: $l"; done
[ -n "$(comm -3 "$F" "$L")" ] && rc=1
echo "$(awk -F: '{ n += $2 } END { print n + 0 }' "$F") asserts of the process in $(wc -l <"$F") allowlisted files"
rm -f "$F" "$L"
exit $rc
