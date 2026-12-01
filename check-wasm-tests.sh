#!/bin/sh
# Runs each test program on the old loop of the native cx and on cx.wasm
# under Node, and fails when the output or the exit code differ. A program
# of several files is one argument with the names apart by spaces. The cx
# program tests of make test check the exit codes and outputs themselves.
# Usage: check-wasm-tests.sh path/to/cx path/to/cx.wasm program...
set -e
cx=$1
wasm="node $(go env GOROOT)/lib/wasm/wasm_exec_node.js $2"
shift 2
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
for program in "$@"; do
	native=0
	(cd tests && "$cx" --executor=old $program) >"$dir/native" 2>&1 || native=$?
	other=0
	(cd tests && $wasm --executor=old $program) >"$dir/wasm" 2>&1 || other=$?
	if [ "$native" != "$other" ] || ! diff "$dir/native" "$dir/wasm"; then
		echo "$program: native exit $native, cx.wasm exit $other"
		exit 1
	fi
	echo "$program: native and cx.wasm agree, exit $native"
done
