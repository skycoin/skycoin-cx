#!/bin/sh
# Checks the layout rule in README.md. Every package is t<N>-<name>, imports
# only lower tiers (tests and every build tag set included), N is 1 + the
# highest tier it imports, and no .go file is deeper than <dir>/<file>.go.
# A package of the t0-cx-library-driver or t9-cx-command-cxos module sits
# at <module>/<dir>/<file>.go and keeps the tier of its <dir>.
# The systems in the names form three layers: core and host, then runtime,
# library and compiler, then command and tools. No package imports one of a
# higher layer, and the systems of one layer do not import each other in a
# circle. Core, compiler and runtime packages do not import a host package.
# A core package that the code of only one system imports belongs to that system,
# unless another core package imports it. Imports of tests do not count.
M=$(go list -m)
D=t0-cx-library-driver
C=t9-cx-command-cxos
E=$(mktemp)
U=$(mktemp)
# tiers_check reads the packages on stdin and their import edges from $E.
tiers_check() {
	awk '$3 == "code"' "$E" >>"$U"
	awk -v E="$E" '
	function tier(p) { if (p !~ /^t[0-9]+-/) return -1; return substr(p, 2, index(p, "-") - 2) + 0 }
	function systemof(p, a) { split(p, a, "-"); return a[3] }
	BEGIN { layer["core"] = layer["host"] = 1; layer["runtime"] = layer["library"] = layer["compiler"] = 2; layer["command"] = layer["tools"] = 3 }
	{ pk[$0] = 1; mx[$0] = -1; if (tier($0) < 0) { print "untiered package: " $0; bad = 1 } }
	!(systemof($0) in layer) { print "package of no known system: " $0; bad = 1 }
	END {
		while ((getline l < E) > 0) {
			if (split(l, a, " ") == 3) continue
			n++
			if (tier(a[1]) <= tier(a[2])) { print "import of an equal or higher tier: " l; bad = 1 }
			from = systemof(a[1]); to = systemof(a[2])
			if (layer[from] < layer[to]) { print "import of a higher layer: " l; bad = 1 }
			if (to == "host" && (from == "core" || from == "compiler" || from == "runtime")) { print "import of the host: " l; bad = 1 }
			if (from != to && layer[from] == layer[to]) { uses[from, to] = l; reach[from, to] = 1 }
			if (tier(a[2]) > mx[a[1]]) mx[a[1]] = tier(a[2])
		}
		for (p in pk) if (tier(p) != mx[p] + 1) { print "tier is not 1 + highest import: " p; bad = 1 }
		for (via in layer) for (from in layer) for (to in layer) if (reach[from, via] && reach[via, to]) reach[from, to] = 1
		for (from in layer) for (to in layer) if (from != to && uses[from, to] != "" && reach[to, from]) { print "systems of one layer import each other: " uses[from, to]; bad = 1 }
		printf "%d packages, %d import edges, tiers and layers ok unless listed above\n", length(pk), n
		exit bad
	}'
}
edges='.ImportPath as $p | ((.Imports//[])+(.TestImports//[])+(.XTestImports//[]))[] | select(startswith($m+"/")) | select(. != $p) | "\($p) \(.)"'
uses='.ImportPath as $p | (.Imports//[])[] | select(startswith($m+"/")) | select(. != $p) | "\($p) \(.) code"'
# js/wasm builds packages of their own, such as sys/js, and other imports.
{
	for tags in "" cxfx ptr64 "nocipher,nocxos,noregexp" cxcore "cxcore,cxcorelibrarynet,cxcorelibraryfile"; do
		go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "($edges), ($uses)"
	done
	for tags in "" cxfx; do
		GOOS=js GOARCH=wasm go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "($edges), ($uses)"
	done
} | sed "s#$M/##g; s#$D/##g; s#^$M #t9-cx-command-root #" | sort -u >"$E"
go list -e ./... | sed "s#^$M/##; s#^${M}\$#t9-cx-command-root#" | tiers_check
rc=$?
(cd $D && go list -e -json ./... | jq -r --arg m "$M" "($edges), ($uses)") | sed "s#$M/##g; s#$D/##g" | sort -u >"$E"
(cd $D && go list -e ./...) | sed "s#^$M/$D/##" | tiers_check || rc=1
(cd $C && go list -e -json ./... | jq -r --arg m "$M" "($edges), ($uses)") | sed "s#$M/##g; s#$D/##g; s#$C/##g" | sort -u >"$E"
(cd $C && go list -e ./...) | sed "s#^$M/$C/##" | tiers_check || rc=1
# A core package is for more than one system, or for another core package.
awk '
	function systemof(p, a) { split(p, a, "-"); return a[3] }
	systemof($2) == "core" && !(($2, systemof($1)) in seen) { seen[$2, systemof($1)] = 1; count[$2]++; user[$2] = systemof($1) }
	END { for (p in count) if (count[p] == 1 && user[p] != "core") { print "core package that only one system uses: " p " (" user[p] ")"; bad = 1 }; exit bad }
' "$U" || rc=1
deep=$( (find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -path ./$D -prune -o -path ./$C -prune -o -name '*.go' -print | awk -F/ 'NF > 3'; find ./$D ./$C -name '*.go' | awk -F/ 'NF > 4') )
[ -n "$deep" ] && { echo "go files deeper than <dir>/<file>.go:"; echo "$deep"; rc=1; }
# The root cx.go is a copy of t9-cx-command-main/cx-command-run.go apart from its first line.
tail -n +2 t9-cx-command-main/cx-command-run.go >"$E"
tail -n +2 cx.go | cmp -s - "$E" || { echo "cx.go is not a copy of t9-cx-command-main/cx-command-run.go"; rc=1; }
rm -f "$E" "$U"
exit $rc
