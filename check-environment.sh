#!/bin/sh
# Fails on os.Getenv, os.LookupEnv or os.Environ in a library package, every
# package but vendor, tests, the t*-cx-command-* commands and the t*-cx-tools-*
# developer tools. The command resolves the environment and passes it in. The
# path:count entries of environment-allowlist.txt, each with its reason, only shrink.
export LC_ALL=C
A=environment-allowlist.txt
F=$(mktemp)
L=$(mktemp)
find . \( -path '*/vendor' -o -path ./.git -o -path ./.claude -o -path './t*-cx-command-*' -o -path './t*-cx-tools-*' \) -prune -o -name '*.go' ! -name '*_test.go' -print |
	xargs grep -E '(^|[^A-Za-z0-9_.])os\.(Getenv|LookupEnv|Environ)\(' | grep -v -E '^[^:]*:[[:space:]]*//' |
	cut -d: -f1 | sed 's#^\./##' | sort | uniq -c | awk '{print $2 ":" $1}' >"$F"
rc=0
awk 'NF < 2 { print "environment-allowlist.txt entry without a reason: " $0; bad = 1 } END { exit bad }' "$A" || rc=1
cut -d' ' -f1 "$A" | sort >"$L"
comm -23 "$F" "$L" | while read -r l; do echo "environment read in a library package, resolve it in the command and pass it in: $l"; done
comm -13 "$F" "$L" | while read -r l; do echo "changed or fixed, update $A: $l"; done
[ -n "$(comm -3 "$F" "$L")" ] && rc=1
echo "$(awk -F: '{ n += $2 } END { print n + 0 }' "$F") environment reads in $(wc -l <"$F") allowlisted library files"
rm -f "$F" "$L"
exit $rc
