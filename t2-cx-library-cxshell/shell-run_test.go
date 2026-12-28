package cxshell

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

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// shellTestRun runs script on a fresh ram disk with input as standard input.
func shellTestRun(t *testing.T, script string, input string) (int, string, string) {
	t.Helper()
	code, stdout, stderr := RunText(context.Background(), ScriptText(script), Options{OptionsFileSystem: sandbox.FileSystemMemoryMake(), OptionsStdin: strings.NewReader(input), OptionsClock: 86400})
	return code, string(stdout), string(stderr)
}

func TestFunctionalBuiltins(t *testing.T) {
	cases := []struct {
		name, script, input, stdout string
		code                        int
	}{
		{"echo", `echo hello world`, "", "hello world\n", 0},
		{"printf", `printf '%s-%d\n' a 3`, "", "a-3\n", 0},
		{"variables", `x=5; y=$((x*2)); echo "$x $y"`, "", "5 10\n", 0},
		{"if", `if [ 3 -gt 2 ]; then echo yes; else echo no; fi`, "", "yes\n", 0},
		{"for", `for i in a b c; do echo -n $i; done; echo`, "", "abc\n", 0},
		{"while", `i=0; while [ $i -lt 3 ]; do i=$((i+1)); done; echo $i`, "", "3\n", 0},
		{"function", `greet() { echo "hi $1"; }; greet cx`, "", "hi cx\n", 0},
		{"andor", `false && echo a || echo b; true && echo c`, "", "b\nc\n", 0},
		{"truefalse", `false`, "", "", 1},
		{"cat redirect", `echo one > f; echo two >> f; cat f`, "", "one\ntwo\n", 0},
		{"cat stdin", `cat`, "in\n", "in\n", 0},
		{"pipe", `printf 'b\na\nc\n' | sort`, "", "a\nb\nc\n", 0},
		{"ls", `mkdir -p d/e; touch d/b d/a; ls d`, "", "a\nb\ne/\n", 0},
		{"ls long", `printf abc > f; mkdir g; ls -l`, "", "-rw-r--r--\tcx\tcx\t3\tJan  1 00:00\tf\ndrwxr-xr-x\tcx\tcx\t0\tJan  1 00:00\tg\n", 0},
		{"cp", `echo x > a; cp a b; cat b`, "", "x\n", 0},
		{"cp r", `mkdir -p s/t; echo y > s/t/f; cp -r s u; cat u/t/f`, "", "y\n", 0},
		{"mv", `echo x > a; mv a b; ls; cat b`, "", "b\nx\n", 0},
		{"mv into", `mkdir d; echo x > a; mv a d; ls d`, "", "a\n", 0},
		{"rm", `touch a b; rm a; ls`, "", "b\n", 0},
		{"rm r", `mkdir -p d/e; touch d/e/f; rm -r d; ls`, "", "", 0},
		{"rm missing", `rm nope`, "", "", 1},
		{"rm f", `rm -f nope`, "", "", 0},
		{"mkdir", `mkdir a; mkdir a`, "", "", 1},
		{"head", `seq 1 20 | head -n 3`, "", "1\n2\n3\n", 0},
		{"head dash", `seq 5 | head -2`, "", "1\n2\n", 0},
		{"tail", `seq 1 20 | tail -n 2`, "", "19\n20\n", 0},
		{"tail plus", `seq 5 | tail -n +4`, "", "4\n5\n", 0},
		{"head c", `printf abcdef | head -c 2`, "", "ab", 0},
		{"wc", `printf 'a b\nc\n' | wc`, "", "2 3 6\n", 0},
		{"wc l", `printf 'a\nb\n' > f; wc -l f`, "", "2 f\n", 0},
		{"grep", `printf 'apple\nbanana\ncherry\n' | grep an`, "", "banana\n", 0},
		{"grep miss", `echo a | grep z`, "", "", 1},
		{"grep flags", `printf 'Apple\nbanana\n' | grep -in apple`, "", "1:Apple\n", 0},
		{"grep v c", `printf 'a\nb\na\n' | grep -vc a`, "", "1\n", 0},
		{"grep basic", `echo 'a(b)' | grep 'a(b)'`, "", "a(b)\n", 0},
		{"grep extended", `printf 'ab\naab\n' | grep -E '^a+b$'`, "", "ab\naab\n", 0},
		{"grep o", `echo 'x1y22z' | grep -oE '[0-9]+'`, "", "1\n22\n", 0},
		{"grep r", `mkdir -p d/e; echo hit > d/e/f; echo miss > d/g; grep -r hit d`, "", "d/e/f:hit\n", 0},
		{"grep l", `echo hit > a; echo no > b; grep -l hit a b`, "", "a\n", 0},
		{"sed s", `echo hello | sed 's/l/L/'`, "", "heLlo\n", 0},
		{"sed g", `echo hello | sed 's/l/L/g'`, "", "heLLo\n", 0},
		{"sed groups", `echo 'ab cd' | sed -E 's/(\w+) (\w+)/\2 \1/'`, "", "cd ab\n", 0},
		{"sed basic groups", `echo 'ab' | sed 's/\(a\)\(b\)/\2\1&/'`, "", "baab\n", 0},
		{"sed n p", `seq 5 | sed -n '2,3p'`, "", "2\n3\n", 0},
		{"sed d", `seq 4 | sed '/3/d'`, "", "1\n2\n4\n", 0},
		{"sed last", `seq 3 | sed '$d'`, "", "1\n2\n", 0},
		{"sed i", `printf 'a\nb\n' > f; sed -i 's/a/z/' f; cat f`, "", "z\nb\n", 0},
		{"sed q", `seq 9 | sed 2q`, "", "1\n2\n", 0},
		{"sed y", `echo abc | sed 'y/abc/xyz/'`, "", "xyz\n", 0},
		{"sort n r", `printf '10\n9\n100\n' | sort -nr`, "", "100\n10\n9\n", 0},
		{"sort u", `printf 'b\na\nb\n' | sort -u`, "", "a\nb\n", 0},
		{"sort k", `printf 'x 2\ny 1\n' | sort -k 2`, "", "y 1\nx 2\n", 0},
		{"sort t k n", `printf 'a,10\nb,9\n' | sort -t, -k2 -n`, "", "b,9\na,10\n", 0},
		{"uniq", `printf 'a\na\nb\na\n' | uniq`, "", "a\nb\na\n", 0},
		{"uniq c", `printf 'a\na\nb\n' | uniq -c`, "", "      2 a\n      1 b\n", 0},
		{"uniq d", `printf 'a\na\nb\n' | uniq -d`, "", "a\n", 0},
		{"cut f", `echo 'a:b:c' | cut -d: -f2,3`, "", "b:c\n", 0},
		{"cut c", `echo 'abcdef' | cut -c2-4`, "", "bcd\n", 0},
		{"tr", `echo hello | tr a-z A-Z`, "", "HELLO\n", 0},
		{"tr class", `echo 'Hello 1' | tr '[:lower:]' '[:upper:]'`, "", "HELLO 1\n", 0},
		{"tr d", `echo 'a1b2' | tr -d 0-9`, "", "ab\n", 0},
		{"tr s", `echo 'aaabbb' | tr -s ab`, "", "ab\n", 0},
		{"find", `mkdir -p a/b; touch a/x.go a/b/y.go a/b/z.txt; find a -name '*.go'`, "", "a/b/y.go\na/x.go\n", 0},
		{"find type", `mkdir -p a/b; touch a/f; find . -type d`, "", ".\n./a\n./a/b\n", 0},
		{"find maxdepth", `mkdir -p a/b/c; find a -maxdepth 1`, "", "a\na/b\n", 0},
		{"pwd cd", `pwd; mkdir -p d/e; cd d/e; pwd; cd ..; pwd; cd; pwd`, "", "/\n/d/e\n/d\n/\n", 0},
		{"cd missing", `cd nope`, "", "", 1},
		{"test file", `touch f; mkdir d; [ -f f ] && [ -d d ] && [ ! -e g ] && test -s f || echo empty`, "", "empty\n", 0},
		{"export env", `export B=2 A=1; env | grep -E '^(A|B)='`, "", "A=1\nB=2\n", 0},
		{"env fixed", `env | grep -E '^(HOME|USER)='`, "", "HOME=/\nUSER=cx\n", 0},
		{"glob", `touch b.txt a.txt c.md; echo *.txt`, "", "a.txt b.txt\n", 0},
		{"command subst", `echo "n=$(seq 3 | wc -l)"`, "", "n=3\n", 0},
		{"subshell", `(cd /; mkdir x); ls`, "", "x/\n", 0},
		{"heredoc", "cat <<EOF\nline $((1+1))\nEOF", "", "line 2\n", 0},
		{"case", `case foo in f*) echo match;; esac`, "", "match\n", 0},
		{"basename dirname", `basename /a/b/c.txt .txt; dirname /a/b/c.txt`, "", "c\n/a/b\n", 0},
		{"tee", `echo t | tee f > /dev/null; cat f`, "", "t\n", 0},
		{"sleep moves the clock", `date +%s; sleep 100; date +%s`, "", "86400\n86500\n", 0},
		{"identity", `hostname; uname`, "", "cxshell\ncxshell\n", 0},
		{"awk jq", `echo "a 1" | awk '{print $2}'; echo '{"k":3}' | jq .k`, "", "1\n3\n", 0},
		{"left out", `edit f; less f; clear`, "", "", 127},
		{"date", `date; date +%s; date -u +%F`, "", "Fri Jan  2 00:00:00 UTC 1970\n86400\n1970-01-02\n", 0},
		{"sh c", `X=1; export X; sh -c 'echo $X $0 $1' zero one`, "", "1 zero one\n", 0},
		{"sh file", `echo 'echo from $1' > s.sh; sh s.sh arg`, "", "from arg\n", 0},
		{"source", `echo 'V=7' > v.sh; . ./v.sh; echo $V`, "", "7\n", 0},
		{"xargs", `printf 'a\nb\n' | xargs echo got`, "", "got a b\n", 0},
		{"xargs n", `printf 'a b c\n' | xargs -n 1 echo`, "", "a\nb\nc\n", 0},
		{"read", `read a b; echo "$b,$a"`, "x y\n", "y,x\n", 0},
		{"exit", `echo a; exit 3; echo b`, "", "a\n", 3},
		{"dev null", `echo x > /dev/null; cat /dev/null; ls`, "", "", 0},
		{"set e", `set -e; false; echo no`, "", "", 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := shellTestRun(t, test.script, test.input)
			if code != test.code || stdout != test.stdout {
				t.Errorf("%s\ngave exit %d and %q, want exit %d and %q\nstderr %q", test.script, code, stdout, test.code, test.stdout, stderr)
			}
		})
	}
}

// TestFunctionalRefused checks that what needs a process, the network, the host or
// its clock fails with a message saying it is not available in cxshell.
func TestFunctionalRefused(t *testing.T) {
	for _, script := range []string{
		`curl http://example.com`, `ls / | nc host 80`, `./prog`, `ssh host`,
		`echo $$`, `echo $PPID`, `echo $RANDOM`, `echo $(( PPID + 1 ))`, `true &`, `time true`,
		`cat <(echo x)`, `kill 1`, `wait`, `jobs`, `exec ls`, `command -v ls`, `type ls`, `times`,
		`eval 'echo $$'`, `trap 'echo $PPID' EXIT`, `x=PPID; echo ${!x}`, `declare -n r=PPID`,
		`[ -O / ]`, `[[ -t 1 ]]`, `coproc true`,
	} {
		code, stdout, stderr := shellTestRun(t, script, "")
		if code == 0 || !strings.Contains(stderr, "not available") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q, want a not available failure", script, code, stdout, stderr)
		}
	}
}

func TestFunctionalBudget(t *testing.T) {
	code, _, stderr := RunText(context.Background(), `while :; do :; done`, Options{OptionsFileSystem: sandbox.FileSystemMemoryMake(), OptionsCommandBudget: 1000})
	if code != ExitCodeBudget || !strings.Contains(string(stderr), "budget") {
		t.Errorf("endless loop: exit %d, stderr %q", code, stderr)
	}
	code, _, stderr = RunText(context.Background(), `seq 100000`, Options{OptionsFileSystem: sandbox.FileSystemMemoryMake(), OptionsOutputLimit: 100})
	if code == 0 || !strings.Contains(string(stderr), "limit") {
		t.Errorf("long output: exit %d, stderr %q", code, stderr)
	}
}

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
	osBacking, fileError := sandbox.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError)
	}
	defer func() {
		if err := sandbox.FileSystemClose(osBacking); err != nil {
			t.Error(err)
		}
	}()
	backings := []sandbox.FileSystem{sandbox.FileSystemMemoryMake(), osBacking}
	var firstStdout RunOutputText
	var firstHash string
	for i, fileSystem := range backings {
		code, stdout, stderr := RunText(context.Background(), shellTestScript, Options{OptionsFileSystem: fileSystem, OptionsClock: 1764547200})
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
	osBacking, fileError := sandbox.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError)
	}
	defer func() {
		if err := sandbox.FileSystemClose(osBacking); err != nil {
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
		code, stdout, stderr := RunText(context.Background(), ScriptText(script), Options{OptionsFileSystem: osBacking})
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
