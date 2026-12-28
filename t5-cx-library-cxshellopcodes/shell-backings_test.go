package cxshellopcodes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	hostpath "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	sandboxfiles "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t2-cx-host-sandboxfiles"
	cxshell "github.com/skycoin/skycoin-cx/t2-cx-library-cxshell"
)

// shellTestScript exercises the builtins and leaves a tree of files.
const shellTestScript = `
set -e
mkdir -p src/pkg docs out
for name in alpha beta gamma delta; do
	printf 'package pkg\n\n// %s does one thing.\nfunc %s() int { return %d }\n' "$name" "$name" "${#name}" > "src/pkg/$name.go"
done
printf '# Notes\n\nbeta first\nalpha second\nbeta again\n' > docs/notes.md
cp -r src backup
mv backup/pkg/delta.go backup/pkg/epsilon.go
rm backup/pkg/gamma.go
sed -i 's/one thing/two things/' src/pkg/alpha.go
grep -rn 'func' src | sort > out/funcs.txt
# find runs beside sort, so create files.txt first or it may miss itself.
: > out/files.txt
find . -type f | sort > out/files.txt
cat docs/notes.md | grep beta | uniq -c > out/beta.txt
cut -d' ' -f1 docs/notes.md | sort | uniq | tr a-z A-Z > out/words.txt
wc -l src/pkg/*.go > out/lines.txt
ls -lR . > out/listing.txt
head -n 3 src/pkg/beta.go | tail -n 1
echo "total $(find src -name '*.go' | wc -l)"
date +%F >> out/files.txt
cat out/funcs.txt out/beta.txt out/words.txt out/lines.txt
`

// treeHash hashes every directory and file of fileSystem, by path, so two
// backings holding the same tree give the same hash.
func treeHash(t *testing.T, fileSystem sandbox.FileSystem) string {
	t.Helper()
	hash := sha256.New()
	var walk func(name string)
	walk = func(name string) {
		entries, err := fileSystem.FileSystemDirectoryEntriesRead(sandbox.FileSystemPathText(name))
		if err != nil {
			t.Fatal(err)
		}
		slices.SortFunc(entries, func(left, right sandbox.FileSystemEntry) int {
			return strings.Compare(string(left.FileSystemEntryName), string(right.FileSystemEntryName))
		})
		for _, entry := range entries {
			child := path.Join(name, string(entry.FileSystemEntryName))
			if entry.FileSystemEntryDirectory {
				hash.Write([]byte("d " + child + "\n"))
				walk(child)
				continue
			}
			file, err := fileSystem.FileSystemFileOpen(sandbox.FileSystemPathText(child), os.O_RDONLY)
			if err != nil {
				t.Fatal(err)
			}
			content, err := io.ReadAll(file)
			if closeError := file.Close(); err != nil || closeError != nil {
				t.Fatal(err, closeError)
			}
			sum := sha256.Sum256(content)
			hash.Write([]byte("f " + child + " " + hex.EncodeToString(sum[:]) + "\n"))
		}
	}
	walk(".")
	return hex.EncodeToString(hash.Sum(nil))
}

// TestFunctionalDeterministicBackings runs one script on the ram disk and on a host
// directory and compares the output and the file tree. make test-wasm runs
// it under Node too, where the host directory is the Node file system.
func TestFunctionalDeterministicBackings(t *testing.T) {
	sandboxRoot, err := hostpath.SandboxRootNew(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	osBacking, fileError := sandboxfiles.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError)
	}
	defer func() {
		if err := sandboxfiles.FileSystemClose(osBacking); err != nil {
			t.Error(err)
		}
	}()
	backings := []sandbox.FileSystem{sandbox.FileSystemMemoryMake(), osBacking}
	var firstStdout cxshell.RunOutputText
	var firstHash string
	for i, fileSystem := range backings {
		code, stdout, stderr := cxshell.RunText(context.Background(), shellTestScript, cxshell.Options{OptionsFileSystem: fileSystem, OptionsClock: 1764547200})
		if code != 0 {
			t.Fatalf("%s: exit %d, stderr %q", fileSystem.FileSystemName(), code, stderr)
		}
		hash := treeHash(t, fileSystem)
		t.Logf("%s on %s/%s: stdout sha256 %x, tree %s", fileSystem.FileSystemName(), runtime.GOOS, runtime.GOARCH, sha256.Sum256([]byte(stdout)), hash)
		if i == 0 {
			firstStdout, firstHash = stdout, hash
			continue
		}
		if stdout != firstStdout || hash != firstHash {
			t.Errorf("backing %s gave\n%s\ntree %s\nbut the ram disk\n%s\ntree %s", fileSystem.FileSystemName(), stdout, hash, firstStdout, firstHash)
		}
	}
	if want := "// beta does one thing.\ntotal 4\n"; !strings.HasPrefix(string(firstStdout), want) {
		t.Errorf("stdout starts %q, want %q", firstStdout, want)
	}
	// The hashes every host must give, linux, darwin, windows and js/wasm.
	if sum := sha256.Sum256([]byte(firstStdout)); hex.EncodeToString(sum[:]) != "5ebfc295c21e24a2d78039c71c9ffc2e496ff23f5cd5754c4f66bd88afd5091e" || firstHash != "020964447a311f9f2119c9fe5766f0adce140fc83457f6117ec4c7547a062d1e" {
		t.Errorf("stdout sha256 %x and tree %s differ from the other hosts", sum, firstHash)
	}
}

// TestFunctionalSandboxEscape checks that no host path outside the backing root is
// reachable, through .., an absolute path or a symlink.
func TestFunctionalSandboxEscape(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret")
	if err := os.WriteFile(secret, []byte("SECRET\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(outside, "root")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	links := runtime.GOOS != "js" && os.Symlink(secret, filepath.Join(root, "absolute")) == nil && os.Symlink("../secret", filepath.Join(root, "relative")) == nil && os.Symlink(outside, filepath.Join(root, "directory")) == nil
	sandboxRoot, err := hostpath.SandboxRootNew(root)
	if err != nil {
		t.Fatal(err)
	}
	osBacking, fileError := sandboxfiles.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError)
	}
	defer func() {
		if err := sandboxfiles.FileSystemClose(osBacking); err != nil {
			t.Error(err)
		}
	}()
	slashSecret := filepath.ToSlash(secret)
	scripts := []string{
		`cat ../secret`, `cat ../../secret`, `cat /../secret`, `cat ` + slashSecret, `cat /..` + slashSecret,
		`cd ..; cat secret`, `cd /; cd ../../..; cat secret; ls`, `ls ..`, `ls -R /`, `find / -name secret`,
		`grep -r SECRET /`, `cp ../secret here; cat here`, `echo x > ../escaped`, `mkdir ../made`, `touch ../touched`,
		`rm ../secret`, `mv ../secret here`, `cat < ../secret`, `sh -c 'cat ../secret'`, `. ../secret`,
		`cat absolute`, `cat relative`, `cat directory/secret`, `ls directory`, `cp absolute copy; cat copy`,
		`echo x > directory/escaped`, `rm -r directory/secret`, `cat ` + strings.ReplaceAll(slashSecret, "/", "//"),
		`awk 'BEGIN { while ((getline line < "` + slashSecret + `") > 0) print line }'`, `awk 'BEGIN { "cat ` + slashSecret + `" | getline line; print line }'`,
		`awk 'BEGIN { ARGV[1] = "` + slashSecret + `"; ARGC = 2 } { print }'`, `awk 'BEGIN { print "x" > "` + filepath.ToSlash(outside) + `/escaped" }'`,
		`awk 'BEGIN { system("echo x > ` + filepath.ToSlash(outside) + `/made") }'`, `awk 'BEGIN { print "x" | "cat > ` + filepath.ToSlash(outside) + `/touched" }'`,
	}
	for _, script := range scripts {
		code, stdout, stderr := cxshell.RunText(context.Background(), cxshell.ScriptText(script), cxshell.Options{OptionsFileSystem: osBacking})
		if strings.Contains(string(stdout+stderr), "SECRET") || strings.Contains(string(stdout), "secret") {
			t.Errorf("%s: exit %d leaked the host: stdout %q stderr %q", script, code, stdout, stderr)
		}
	}
	content, err := os.ReadFile(secret)
	if err != nil || string(content) != "SECRET\n" {
		t.Errorf("the secret outside the root changed: %q %v", content, err)
	}
	for _, name := range []string{"escaped", "made", "touched"} {
		if _, err := os.Lstat(filepath.Join(outside, name)); err == nil {
			t.Errorf("%s was created outside the root", name)
		}
	}
	t.Logf("symlinks tested: %v", links)
}
