#!/bin/sh
# Checks the layout rule in README.md. Every package is t<N>-<name>, imports
# only lower tiers (tests and every build tag set included), N is 1 + the
# highest tier it imports, and no .go file is deeper than <dir>/<file>.go.
# A package of the t0-cx-library-driver or t12-cx-runtime-cxos module sits
# at <module>/<dir>/<file>.go and keeps the tier of its <dir>.
M=$(go list -m)
D=t0-cx-library-driver
C=t12-cx-runtime-cxos
E=$(mktemp)
# tiers_check reads the packages on stdin and their import edges from $E.
tiers_check() {
	awk -v E="$E" '
	function tier(p) { if (p !~ /^t[0-9]+-/) return -1; return substr(p, 2, index(p, "-") - 2) + 0 }
	{ pk[$0] = 1; mx[$0] = -1; if (tier($0) < 0) { print "untiered package: " $0; bad = 1 } }
	END {
		while ((getline l < E) > 0) {
			split(l, a, " "); n++
			if (tier(a[1]) <= tier(a[2])) { print "import of an equal or higher tier: " l; bad = 1 }
			if (tier(a[2]) > mx[a[1]]) mx[a[1]] = tier(a[2])
		}
		for (p in pk) if (tier(p) != mx[p] + 1) { print "tier is not 1 + highest import: " p; bad = 1 }
		printf "%d packages, %d import edges, tiers ok unless listed above\n", length(pk), n
		exit bad
	}'
}
edges='.ImportPath as $p | ((.Imports//[])+(.TestImports//[])+(.XTestImports//[]))[] | select(startswith($m+"/")) | select(. != $p) | "\($p) \(.)"'
# js/wasm builds packages of their own, such as sys/js, and other imports.
{
	for tags in "" cxfx ptr64 "nocipher,nocxos,noregexp" cxcore "cxcore,cxcorelibrarynet,cxcorelibraryfile"; do
		go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "$edges"
	done
	for tags in "" cxfx; do
		GOOS=js GOARCH=wasm go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "$edges"
	done
} | sed "s#$M/##g; s#$D/##g; s#^$M #t9-cx-root #" | sort -u >"$E"
go list -e ./... | sed "s#^$M/##; s#^${M}\$#t9-cx-root#" | tiers_check
rc=$?
(cd $C && go list -e -json ./... | jq -r --arg m "$M" "$edges") | sed "s#$M/##g; s#$D/##g; s#$C/##g" | sort -u >"$E"
(cd $C && go list -e ./...) | sed "s#^$M/$C/##" | tiers_check || rc=1
deep=$( (find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -path ./$D -prune -o -path ./$C -prune -o -name '*.go' -print | awk -F/ 'NF > 3'; find ./$D ./$C -name '*.go' | awk -F/ 'NF > 4') )
[ -n "$deep" ] && { echo "go files deeper than <dir>/<file>.go:"; echo "$deep"; rc=1; }
# The root cx.go is a copy of t9-cx-command-main/cx-command-run.go apart from its first line.
tail -n +2 t9-cx-command-main/cx-command-run.go >"$E"
tail -n +2 cx.go | cmp -s - "$E" || { echo "cx.go is not a copy of t9-cx-command-main/cx-command-run.go"; rc=1; }
rm -f "$E"
exit $rc
