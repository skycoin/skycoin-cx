#!/bin/sh
# Checks that the vm loop, (*Machine).loop, calls nothing outside the
# runtime. The Go inliner treats a function of 5000 or more nodes as big and
# inlines only callees of cost 20 or less into it, so a loop over that size
# calls the memory accessors and spills its state on every instruction,
# about 1.4 times the instructions (cmd/compile/internal/inline/inl.go,
# inlineBigFunctionNodes). Move cold opcodes to slow or share case bodies.
set -e
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go build -tags=cxcore -o "$dir/cx-core-image" ./t4-cx-command-image
go tool objdump -s 'vm\.\(\*Machine\)\.loop$' "$dir/cx-core-image" >"$dir/loop.s"
if ! grep -q 'machine-loop.go' "$dir/loop.s"; then
	echo "check-vmloop: (*Machine).loop not found in cx-core-image" >&2
	exit 1
fi
calls=$(grep -E '\sCALL\s' "$dir/loop.s" | grep -vE 'CALL runtime\.' || true)
if [ -n "$calls" ]; then
	echo "check-vmloop: (*Machine).loop calls out of the runtime, it is too big for the Go inliner:" >&2
	echo "$calls" | awk '{print $NF}' | sort | uniq -c | sort -rn >&2
	exit 1
fi
