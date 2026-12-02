# make test-wasm runs this with the native cx shell on the OS backing and
# with cx.wasm shell on the wasm ram disk, and diffs the output (D172).
set -e
mkdir -p src/pkg out
for name in alpha beta gamma; do
	printf 'func %s() int { return %d }\n' "$name" "${#name}" > "src/pkg/$name.go"
done
cp -r src copy
mv copy/pkg/beta.go copy/pkg/delta.go
sed -i 's/return/give/' copy/pkg/alpha.go
grep -rn 'func' src copy | sort > out/funcs.txt
find . -type f | sort
ls -lR .
cat out/funcs.txt | cut -d: -f1 | uniq -c
wc -c src/pkg/*.go | tail -n 1
echo "date $(date +%F)"
