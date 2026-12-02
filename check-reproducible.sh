#!/bin/sh
# Builds cx and cx-core with the release flags twice, the second time with an
# empty build cache, for each platform of $1 (default linux/amd64), and fails
# when a binary differs. make check-reproducible runs it with GOTOOLCHAIN set
# to the Go of the go line of go.mod and TAGS set to the tags of the Makefile.
# Usage: check-reproducible.sh [platform ...]
set -e
dir=$(mktemp -d)
trap 'chmod -R u+w "$dir"; rm -rf "$dir"' EXIT
platforms=${*:-linux/amd64}
for round in 1 2; do
	cache=$(go env GOCACHE)
	if [ "$round" = 2 ]; then cache="$dir/cache"; fi
	for platform in $platforms; do
		out="$dir/$round/${platform%/*}-${platform#*/}"
		mkdir -p "$out"
		GOCACHE="$cache" GOOS=${platform%/*} GOARCH=${platform#*/} CGO_ENABLED=0 \
			go build -trimpath -ldflags="-s -X main.VERSION=0.0.0-reproducible" -tags="$TAGS" -o "$out/cx" .
		GOCACHE="$cache" GOOS=${platform%/*} GOARCH=${platform#*/} CGO_ENABLED=0 \
			go build -trimpath -buildvcs=false -mod=readonly -ldflags=-s -tags="$TAGS cxcore" -o "$out/cx-core" ./t6-cx-command-core
	done
done
(cd "$dir/1" && find . -type f | sort | xargs sha256sum) >"$dir/1.sums"
(cd "$dir/2" && find . -type f | sort | xargs sha256sum) >"$dir/2.sums"
cat "$dir/1.sums"
if ! diff "$dir/1.sums" "$dir/2.sums"; then
	echo "a second build with an empty cache gives other binaries"
	exit 1
fi
echo "both builds give the same binaries"
