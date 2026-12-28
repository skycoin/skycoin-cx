package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"golang.org/x/crypto/blake2b"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-compression"
	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

// packageSourceWrite writes files, keyed by slash separated path under src,
// into a new directory and returns the path of src.
func packageSourceWrite(t *testing.T, files map[string]string) string {
	t.Helper()
	source := filepath.Join(t.TempDir(), "src")
	for path, content := range files {
		fullPath := filepath.Join(source, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return source
}

// packageStoreText returns the text form of the value of key in the database
// at path, which the command keeps as an LZ4 block.
func packageStoreText(t *testing.T, key string) string {
	t.Helper()
	block, err := packagestore.BucketValueGet(packagestore.BucketKeyText(key))
	if err != nil {
		t.Fatalf("key %s: %v", key, err)
	}
	var codec compression.Codec
	if err := codec.Init(compression.Config{MaxInput: 1, MaxOutput: compression.MaxRatio*len(block) + 64}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := codec.Close(); err != nil {
			t.Error(err)
		}
	}()
	text, err := codec.Decompress(block)
	if err != nil {
		t.Fatalf("key %s: %v", key, err)
	}
	return string(text)
}

// packageHashHexText reports whether text is a BLAKE2b-512 in hex. A key is
// the hash of a gob encoding, whose type numbers follow the process, so the
// test checks its form only.
func packageHashHexText(text string) bool {
	if len(text) != 2*blake2b.Size {
		return false
	}
	for _, character := range text {
		if !strings.ContainsRune("0123456789abcdef", character) {
			return false
		}
	}
	return true
}

// A loaded program is stored as the text form, one record per file keyed by
// its hash, one per package and one for the program, and -save writes every
// file back with its content, also files of one name in two packages.
func TestIntegrationPackageLoadStoresTextForm(t *testing.T) {
	files := map[string]string{
		"main.cx":    "package main\nimport \"lib\"\nimport \"other\"\nfunc main() {\n}\n",
		"second.cx":  "package main\nimport \"sys/os\"\nimport \"lib\"\n",
		"lib/x.cx":   "package lib\n",
		"other/x.cx": "package other\n// \"quoted\", a tab\t and é\n",
	}
	source := packageSourceWrite(t, files)
	database := filepath.Join(t.TempDir(), "p.db")
	if out, ok := packageCommandRun(t, "-db", database, "-load", "-name", "P", "-path", source); !ok {
		t.Fatalf("-load: %s", out)
	}
	saved := filepath.Join(t.TempDir(), "saved")
	if out, ok := packageCommandRun(t, "-db", database, "-save", "-name", "P", "-path", saved); !ok {
		t.Fatalf("-save: %s", out)
	}
	for path, content := range files {
		got, err := os.ReadFile(filepath.Join(saved, "src", filepath.FromSlash(path)))
		if err != nil || string(got) != content {
			t.Errorf("saved %s holds %q, %v, want %q", path, got, err, content)
		}
	}

	databaseFile, err := hostpath.DatabaseFileNew(database)
	if err != nil {
		t.Fatal(err)
	}
	if err := packagestore.Init(databaseFile); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := packagestore.Close(); err != nil {
			t.Error(err)
		}
	}()
	programText := packageStoreText(t, "P")
	packageKeys := strings.Split(strings.TrimSuffix(strings.TrimPrefix(programText, "[packages] key\n"), "\n"), "\n")
	if !strings.HasPrefix(programText, "[packages] key\n") || len(packageKeys) != 3 {
		t.Fatalf("program record:\n%s", programText)
	}
	var stored []string
	for _, packageKey := range packageKeys {
		packageText := packageStoreText(t, packageKey)
		var hash, name string
		var fileKeys []string
		for index, line := range strings.Split(strings.TrimSuffix(packageText, "\n"), "\n") {
			switch {
			case index == 0 && line != "[package] blake2-hash name", index == 3 && line != "[files] key", index == 2 && line != "":
				t.Fatalf("package record:\n%s", packageText)
			case index == 1:
				if _, err := fmt.Sscanf(line, "%q %q", &hash, &name); err != nil {
					t.Fatalf("package record %q: %v", line, err)
				}
			case index > 3:
				fileKeys = append(fileKeys, line)
			}
		}
		if !packageHashHexText(hash) || len(fileKeys) == 0 {
			t.Errorf("package %s record:\n%s", name, packageText)
		}
		for _, fileKey := range fileKeys {
			fileText := packageStoreText(t, fileKey)
			header, _, _ := strings.Cut(strings.TrimPrefix(fileText, "[file] length blake2-hash name\n"), "\n")
			var length int
			var fileHash, fileName string
			if _, err := fmt.Sscanf(header, "%d %q %q", &length, &fileHash, &fileName); err != nil || !packageHashHexText(fileKey) {
				t.Fatalf("file record %q, key %s: %v", fileText, fileKey, err)
			}
			path := fileName
			if name != "main" {
				path = name + "/" + fileName
			}
			content := files[path]
			wantText := fmt.Sprintf("[file] length blake2-hash name\n%d %q %q\n\n[content] quoted\n%q\n", len(content), fmt.Sprintf("%x", blake2b.Sum512([]byte(content))), fileName, content)
			if fileText != wantText {
				t.Errorf("file record\n%q, want\n%q", fileText, wantText)
			}
			stored = append(stored, path)
		}
	}
	sort.Strings(stored)
	if strings.Join(stored, " ") != "lib/x.cx main.cx other/x.cx second.cx" {
		t.Errorf("stored files %v", stored)
	}
}

// -load refuses a program whose packages, files or imports are wrong, and
// says why.
func TestIntegrationPackageLoadRefusals(t *testing.T) {
	cases := []struct {
		scenario string
		files    map[string]string
		want     string
	}{
		{"another package in the main directory", map[string]string{"a.cx": "package main\n", "b.cx": "package main2\n"}, "b.cx: package error: package main2 found in main"},
		{"two packages in one directory", map[string]string{"a.cx": "package main\nimport \"lib\"\n", "lib/a.cx": "package lib\n", "lib/b.cx": "package lib2\n"}, "b.cx: package error: package lib2 found in lib"},
		{"no main package", map[string]string{"lib/a.cx": "package lib\n"}, "package main not found"},
		{"a file with no package", map[string]string{"a.cx": "package main\n", "b.cx": "func main() {\n}\n"}, "file doesn't contain a package name"},
		{"an import that is not there", map[string]string{"a.cx": "package main\nimport \"lib\"\n", "lib/a.cx": "package lib\nimport \"missing\"\n"}, "package missing not found"},
		{"a package that imports itself", map[string]string{"a.cx": "package main\nimport \"lib\"\n", "lib/a.cx": "package lib\nimport \"lib\"\n"}, "Module lib imports itself"},
		{"a loop of two packages", map[string]string{"a.cx": "package main\nimport \"a\"\n", "a/a.cx": "package a\nimport \"b\"\n", "b/b.cx": "package b\nimport \"a\"\n"}, "Dependency loop between modules a -> b -> a"},
		{"a loop of three packages", map[string]string{"a.cx": "package main\nimport \"a\"\n", "a/a.cx": "package a\nimport \"b\"\n", "b/b.cx": "package b\nimport \"c\"\n", "c/c.cx": "package c\nimport \"a\"\n"}, "Dependency loop between modules a -> b -> c -> a"},
		{"an import with no path", map[string]string{"a.cx": "package main\nimport os\n"}, "import"},
		{"an unterminated import path", map[string]string{"a.cx": "package main\nimport \"os\n"}, "import"},
		{"a scope word and no path", map[string]string{"a.cx": "package main\nimport file os\n"}, "import"},
		{"a path among the names", map[string]string{"a.cx": "package main\nimport (\"a\") \"b\"\n"}, "import"},
	}
	for _, testCase := range cases {
		t.Run(testCase.scenario, func(t *testing.T) {
			source := packageSourceWrite(t, testCase.files)
			database := filepath.Join(t.TempDir(), "p.db")
			out, ok := packageCommandRun(t, "-db", database, "-load", "-name", "P", "-path", source)
			if ok || !strings.Contains(out, testCase.want) {
				t.Errorf("exit 0 %v, output %q, want an error with %q", ok, out, testCase.want)
			}
		})
	}
	database := filepath.Join(t.TempDir(), "p.db")
	if out, ok := packageCommandRun(t, "-db", database, "-load", "-name", "P", "-path", filepath.Join(t.TempDir(), "missing")); ok {
		t.Errorf("a missing path loaded: %q", out)
	}
}

// -load reads only real imports: not those in comments or strings, every
// scope form, several on a line and each once, and every built in package;
// -tree and -graph show what it read.
func TestIntegrationPackageLoadReadsImports(t *testing.T) {
	source := packageSourceWrite(t, map[string]string{
		"main.cx": "package main\n" +
			"/*\nimport \"fromcomment\"\n*/\n" +
			"// import \"linecomment\"\n" +
			"import \"sys/os\" // import \"aftercomment\"\n" +
			"import \"sys/os\"\n" +
			"var s str = \"a\nimport \\\"instring\\\"\"\n" +
			"var r str = `import\n\"inraw\"`\n" +
			"var e str = \"\\\" import \\\"inescape\"\n" +
			"import \"left\"; import \"right\";\n" +
			"func main() {\n\tprintf(\"import \\\"incall\\\"\")\n}\n",
		"left/left.cx":         "package left\nimport . \"shared\"\nimport file (Point) \"geometry\"\n",
		"right/right.cx":       "package right\nimport file . \"shared\"\nimport (Point, Distance) \"geometry\"\n/* import \"unterminated\"\n",
		"shared/shared.cx":     "package shared\nimport \"sys/os\"\nvar t str = \"import \\\"unterminated\\\"\n",
		"geometry/geometry.cx": "package geometry\n",
	})
	database := filepath.Join(t.TempDir(), "p.db")
	if out, ok := packageCommandRun(t, "-db", database, "-load", "-name", "P", "-path", source); !ok {
		t.Fatalf("-load: %s", out)
	}
	tree, ok := packageCommandRun(t, "-db", database, "-tree", "-name", "P")
	wantTree := "main\n|--sys/os\n|--left\n|  |--shared\n|  |  `--sys/os\n|  `--geometry\n`--right\n   |--shared\n   |  `--sys/os\n   `--geometry\n"
	if !ok || tree != wantTree {
		t.Errorf("-tree:\n got %q\nwant %q", tree, wantTree)
	}
	graph, ok := packageCommandRun(t, "-db", database, "-graph", "-name", "P")
	wantGraph := "id=0, module=main, imports=5,1,4,\nid=1, module=left, imports=2,3,\nid=2, module=shared, imports=5,\nid=3, module=geometry, imports=\nid=4, module=right, imports=2,3,\nid=5, module=sys/os, imports=,\n"
	if !ok || graph != wantGraph {
		t.Errorf("-graph:\n got %q\nwant %q", graph, wantGraph)
	}
}

// packageStorePut stores the text form of value under key in the database
// that is open.
func packageStorePut(t *testing.T, key string, value interface{ MarshalBinary() ([]byte, error) }) {
	t.Helper()
	encoded, err := value.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := packagestore.Add(packagestore.BucketKeyText(key), encoded); err != nil {
		t.Fatal(err)
	}
}

// -save of a database whose file or package names leave the output
// directory refuses, and writes nothing outside it.
func TestIntegrationPackageSaveRefusesUnsafeNames(t *testing.T) {
	cases := []struct {
		fileName    string
		packageName string
	}{
		{"../escape.cx", "main"}, {"..", "main"}, {"a/b.cx", "main"}, {`a\b.cx`, "main"}, {"", "main"}, {".", "main"},
		{"x.cx", "../up"}, {"x.cx", ".."}, {"x.cx", "a/b"},
	}
	for _, testCase := range cases {
		database := filepath.Join(t.TempDir(), "p.db")
		databaseFile, err := hostpath.DatabaseFileNew(database)
		if err != nil {
			t.Fatal(err)
		}
		if err := packagestore.Init(databaseFile); err != nil {
			t.Fatal(err)
		}
		packageStorePut(t, "file", packageloader.File{FileName: packageloader.SourceFileName(testCase.fileName), Content: []byte("package main\n")})
		packageStorePut(t, "package", packageloader.Package{PackageName: syspackages.PackageImportPathText(testCase.packageName), Files: []string{"file"}})
		packageStorePut(t, "P", packageloader.PackageList{Packages: []packagestore.BucketKeyText{"package"}})
		if err := packagestore.Close(); err != nil {
			t.Fatal(err)
		}
		outside := t.TempDir()
		if err := os.Mkdir(filepath.Join(outside, "deep"), 0o755); err != nil {
			t.Fatal(err)
		}
		out, ok := packageCommandRun(t, "-db", database, "-save", "-name", "P", "-path", filepath.Join(outside, "deep", "out"))
		if ok || !strings.Contains(out, "unsafe name") {
			t.Errorf("file %q package %q: exit 0 %v, output %q", testCase.fileName, testCase.packageName, ok, out)
		}
		entries, err := os.ReadDir(filepath.Join(outside, "deep"))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) > 1 {
			t.Errorf("file %q package %q: wrote %d entries beside the output directory", testCase.fileName, testCase.packageName, len(entries))
		}
	}
}
