#!/bin/sh
# Writes docs/dependencies.md, one line per module outside the standard
# library that cx or a tool of this module imports, and checks that cx builds
# without cgo. With -w it writes the file, without it fails when a module,
# its importers, path, cgo or assembly differ from what it would write. The reason of each module is in
# dependencies-reasons.txt, and a module without one fails.
set -e
export GOWORK=off GOOS=linux GOARCH=amd64 LC_ALL=C
M=$(go list -m)
doc=docs/dependencies.md
reasons=dependencies-reasons.txt
out=$(mktemp)
trap 'rm -f "$out" "$out".*' EXIT

# Packages of the build with tags $1 under the roots $2..: one line each of
# import path, module, version, cgo, assembly, files and the module imports.
packages() {
	tags=$1
	shift
	CGO_ENABLED=1 go list -tags "$tags" -deps -json "$@" | jq -r '
		select(.Standard | not) |
		[.ImportPath, (.Module.Path // "-"), (.Module.Version // "-"),
		 (if (.CgoFiles // []) | length > 0 then "cgo" else "" end),
		 (if (.SFiles // []) | length > 0 then "asm" else "" end),
		 (((.GoFiles // []) + (.CgoFiles // []) + (.SFiles // []) + (.CFiles // []) + (.HFiles // [])) | join(",")),
		 ((.Imports // []) | join(","))] | @tsv'
}

# One table of the modules of the build with tags $1 and title $2.
table() {
	tags=$1
	packages "$tags" ./t11-cx-command-cx >"$out.cx"
	for root in t8-cx-compiler-fullparsing:compiler t6-cx-command-core:executor; do
		packages "$tags" "./${root%%:*}" | awk -F'\t' -v p="${root#*:}" '{ print $2 "\t" p }'
	done | sort -u >"$out.paths"
	printf '\n## %s\n\n' "$2"
	echo '| module | version | packages | imported by | path | cgo, asm | vendored lines | why |'
	echo '|---|---|---|---|---|---|---|---|'
	awk -F'\t' -v m="$M" -v paths="$out.paths" -v reasons="$reasons" '
		BEGIN {
			while ((getline l < paths) > 0) { split(l, a, "\t"); path[a[1]] = path[a[1]] (path[a[1]] ? ", " : "") a[2] }
			while ((getline l < reasons) > 0) { if (l ~ /^#/ || l == "") continue; k = l; sub(/ .*/, "", k); r = l; sub(/^[^ ]* /, "", r); why[k] = r }
		}
		{ module[$1] = $2; version[$2] = $3; flags[$2] = flags[$2] " " $4 " " $5; files[$1] = $6; imports[$1] = $7; order[NR] = $1 }
		END {
			for (i = 1; i <= NR; i++) {
				p = order[i]; mod = module[p]
				if (mod == m) {
					n = split(imports[p], im, ",")
					for (j = 1; j <= n; j++) if (im[j] in module && module[im[j]] != m) { q = module[im[j]]; if (index(" " by[q] " ", " " short(p) " ") == 0) by[q] = by[q] (by[q] ? " " : "") short(p) }
					continue
				}
				pk[mod] = pk[mod] (pk[mod] ? " " : "") p; count[mod]++
				n = split(files[p], fl, ",")
				for (j = 1; j <= n; j++) { f = "vendor/" p "/" fl[j]; while ((getline line < f) > 0) lines[mod]++; close(f) }
				n = split(imports[p], im, ",")
				for (j = 1; j <= n; j++) if (im[j] in module && module[im[j]] != mod && module[im[j]] != m) { q = module[im[j]]; if (index(via[q], mod) == 0) via[q] = via[q] (via[q] ? " " : "") mod }
			}
			for (mod in count) {
				if (!(mod in why)) { print "no reason for " mod " in " reasons > "/dev/stderr"; bad = 1 }
				who = by[mod] ? by[mod] : "via " via[mod]
				f = (flags[mod] ~ /cgo/ ? "cgo" : "") (flags[mod] ~ /asm/ ? (flags[mod] ~ /cgo/ ? ", asm" : "asm") : "")
				printf "| %s | %s | %d: %s | %s | %s | %s | %d | %s |\n", mod, version[mod], count[mod], pk[mod], who, (path[mod] ? path[mod] : "cx only"), (f ? f : "no"), lines[mod], why[mod]
			}
			exit bad
		}
		function short(p) { sub("^" m "/", "", p); return p }' "$out.cx" | sort
}

{
	cat <<'EOF'
# Dependencies

The modules outside the Go standard library that cx imports, written by
`make dependencies` from `go list` for linux/amd64. `make check` fails when
this file is out of date or when cx needs cgo. The reason of each module is in
dependencies-reasons.txt.

A package is on the compiler path when t8-cx-compiler-fullparsing imports it,
and on the executor path for t6-cx-command-core, the bare executor of cx build.
cx only means only the cx command links it. Vendored lines count the files
of the packages linked, in vendor/.

The chain of a signed log is in [cx-chain](https://github.com/skycoin/cx-chain).
The Skycoin fiber chain node, with the Skycoin daemon, visor, coin, params,
util/fee and util/useragent packages, is in
[skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber). No package
of this module imports the Skycoin daemon, daemon/gnet, daemon/pex or
util/iputil.

cx links the standard net package for the sys/net library
(t1-cx-library-networkbatch), and os/user through the shell of sys/cxshell.
The Makefile builds with the netgo and osusergo tags, so both use their pure
Go code and the default build has no cgo package.
EOF
	table "netgo osusergo" "Default build of cx"
	table "netgo osusergo cxfx" "cx with the cxfx tag (cgo, make build-gui)"
	printf '\n## Other packages of this module\n\nModules that a tool or test runner of this module imports and cx does not link.\n\n'
	CGO_ENABLED=1 go list -tags "netgo osusergo" -deps -f '{{if not .Standard}}{{with .Module}}{{.Path}} {{.Version}}{{end}}{{end}}' ./... | sort -u >"$out.tools"
	CGO_ENABLED=1 go list -tags "netgo osusergo cxfx" -deps -f '{{if not .Standard}}{{with .Module}}{{.Path}}{{end}}{{end}}' ./t11-cx-command-cx | sort -u >"$out.cxmods"
	awk -v m="$M" -v reasons="$reasons" -v cxmods="$out.cxmods" '
		BEGIN {
			while ((getline l < cxmods) > 0) linked[l] = 1
			while ((getline l < reasons) > 0) { if (l ~ /^#/ || l == "") continue; k = l; sub(/ .*/, "", k); r = l; sub(/^[^ ]* /, "", r); why[k] = r }
		}
		$1 != m && !($1 in linked) {
			if (!($1 in why)) { print "no reason for " $1 " in " reasons > "/dev/stderr"; bad = 1 }
			print "- " $1 " " $2 ": " why[$1]
		}
		END { exit bad }' "$out.tools"
} >"$out.doc"

cgo=$(for os in linux darwin windows; do CGO_ENABLED=1 GOOS=$os go list -tags "netgo osusergo" -deps -f '{{if .CgoFiles}}{{.ImportPath}}{{end}}' ./t11-cx-command-cx; done | sort -u)
if [ -n "$cgo" ]; then
	echo "cx with the netgo and osusergo tags links packages with cgo files: $cgo"
	exit 1
fi
if [ "$1" = "-w" ]; then
	cp "$out.doc" "$doc"
	exit 0
fi
# The check compares the stable facts of each module: its importers, path, cgo
# and assembly and reason. Versions, package lists and line counts change with
# every bump of a dependency and are refreshed by make dependencies.
stable() {
	awk -F' \\| ' '/^\| / && NF == 8 { print $1 " | " $4 " | " $5 " | " $6 " | " $8; next } /^- / { sub(/ [^ ]*:/, ":"); print; next } { print }' "$1"
}
stable "$doc" >"$out.stable.doc"
stable "$out.doc" >"$out.stable.new"
if ! diff -u "$out.stable.doc" "$out.stable.new"; then
	echo "$doc is out of date in a module, importer, path, cgo or reason, run make dependencies"
	exit 1
fi
