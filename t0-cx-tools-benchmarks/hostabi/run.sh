#!/usr/bin/env bash
# Times host-abi.cx on both loops and prints the median nanoseconds of several
# builds with RUNS runs each. Give a folder with cx-1, cx-2 and so on to run
# builds made elsewhere, by default BUILDS builds of this checkout are made. The
# linker orders the functions of each build differently, see AGENTS.md.
set -eu
cd "$(dirname "$0")"
BUILDS=${BUILDS:-5}
RUNS=${RUNS:-3}
CPU=${CPU:-2}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/sandbox" "$work/cxpath"
export CXPATH="$work/cxpath"

builds=${1:-}
if [ -z "$builds" ]; then
	builds=$work
	for build in $(seq "$BUILDS"); do
		CGO_ENABLED=0 go build -trimpath -tags="netgo osusergo" -ldflags="-s -w -randlayout=$build" -o "$work/cx-$build" ../..
	done
fi
echo "load before: $(cut -d' ' -f1-3 /proc/loadavg)"
for _ in $(seq "$RUNS"); do
	for cx in "$builds"/cx-*; do
		for executor in old vm; do
			taskset -c "$CPU" "$cx" --enable=file,clock,random,cx-host-abi --executor="$executor" --sandbox "$work/sandbox" host-abi.cx >>"$work/$executor.txt"
		done
	done
done
echo "load after: $(cut -d' ' -f1-3 /proc/loadavg)"
printf '%-24s %10s %10s\n' ns old vm
awk '!seen[$1]++ { print $1 }' "$work/vm.txt" | while read -r name; do
	printf '%-24s' "$name"
	for executor in old vm; do
		awk -v n="$name" '$1 == n { print $2 }' "$work/$executor.txt" | sort -n | awk '{ v[NR] = $1 } END { printf " %10.0f", v[int((NR + 1) / 2)] }'
	done
	echo
done
