#!/bin/sh
# Runs the file opcodes on the localstorage backing of cx.wasm under Node. It
# gives the results of the OS backing, and a file outlives the run that wrote it.
# Usage: check-wasm-localstorage.sh path/to/cx path/to/cx.wasm
set -e
cx=$1
wasm=$2
exec_node="$(go env GOROOT)/lib/wasm/wasm_exec_node.js"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

# localstorage_run runs cx.wasm on the localstorage backing that the file
# $1 holds, with the rest of the arguments.
localstorage_run() {
	storage=$1
	shift
	node --experimental-webstorage --localstorage-file="$storage" "$exec_node" "$wasm" --enable=file --file-system=localstorage "$@"
}

if [ "$(node --experimental-webstorage --localstorage-file="$dir/probe" -e "console.log(typeof localStorage)" 2>/dev/null)" != object ]; then
	echo "localstorage: needs Node 22.4 or later for --experimental-webstorage and --localstorage-file, have $(node --version)"
	exit 1
fi
mkdir "$dir/sandbox"
"$cx" --enable=file --file-system=os --sandbox "$dir/sandbox" tests/functional/test-file-system-backing.cx >"$dir/os"
localstorage_run "$dir/storage" tests/functional/test-file-system-backing.cx >"$dir/localstorage"
diff "$dir/os" "$dir/localstorage"

printf 'package main\nimport "sys/os"\nfunc main() {\n\tvar f i32\n\tvar ok bool\n\tf = os.Create("kept.txt")\n\tok = os.WriteStr(f, "outlives")\n\tok = os.Close(f)\n}\n' >"$dir/write.cx"
printf 'package main\nimport "sys/os"\nfunc main() {\n\tvar f i32\n\tvar text str\n\tvar ok bool\n\tf = os.Open("kept.txt")\n\ttext, ok = os.ReadStr(f)\n\tif ok {\n\t\tprintf("%%s\\n", text)\n\t}\n}\n' >"$dir/read.cx"
localstorage_run "$dir/kept" "$dir/write.cx"
kept=$(localstorage_run "$dir/kept" "$dir/read.cx")
if [ "$kept" != "outlives" ]; then
	echo "localstorage: a new run reads \"$kept\", want outlives"
	exit 1
fi
echo "localstorage: the results of the OS backing, and a file outlives its run"
