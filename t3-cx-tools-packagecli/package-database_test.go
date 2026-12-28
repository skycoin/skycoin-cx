package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bbolt "go.etcd.io/bbolt"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-compression"
)

// packageDatabaseLoad loads the test tree as the program P into a new
// database file in a directory that does not exist yet, and returns its path.
func packageDatabaseLoad(t *testing.T) string {
	t.Helper()
	databasePath := filepath.Join(t.TempDir(), "store", "programs.db")
	if err := os.MkdirAll(filepath.Dir(databasePath), 0o750); err != nil {
		t.Fatal(err)
	}
	if out, ok := packageCommandRun(t, "-db", databasePath, "-load", "-name", "P", "-path", "../t2-cx-tools-packagetree/test_tree"); !ok {
		t.Fatalf("-load: %s", out)
	}
	return databasePath
}

// packageDatabaseValueWrite stores value under key, as a damaged or foreign
// database file would hold it.
func packageDatabaseValueWrite(t *testing.T, databasePath string, key string, value []byte) {
	t.Helper()
	database, err := bbolt.Open(databasePath, 0o600, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	}()
	err = database.Update(func(transaction *bbolt.Tx) error {
		return transaction.Bucket([]byte("program")).Put([]byte(key), value)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// packageDatabaseCompressed returns text as the LZ4 block the database
// stores, so the damage is in the text form and not in the compression.
func packageDatabaseCompressed(t *testing.T, text string) []byte {
	t.Helper()
	var codec compression.Codec
	if err := codec.Init(compression.Config{MaxInput: len(text), MaxOutput: len(text)}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := codec.Close(); err != nil {
			t.Error(err)
		}
	}()
	block, err := codec.Compress([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(nil), block...)
}

// TestIntegrationPackageDatabaseFile checks that the database is the file
// -db names, kept between runs, and that a name it does not hold is refused.
func TestIntegrationPackageDatabaseFile(t *testing.T) {
	databasePath := packageDatabaseLoad(t)
	if _, err := os.Stat(databasePath); err != nil {
		t.Fatalf("no database at the -db path: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(os.Args[0]), "program_list.db")); err == nil {
		t.Error("program_list.db was written next to the executable")
	}
	if out, ok := packageCommandRun(t, "-db", databasePath, "-tree", "-name", "P"); !ok || !strings.HasPrefix(out, "main\n") {
		t.Errorf("-tree of the loaded program in a second run: ok %v, output %q", ok, out)
	}
	out, ok := packageCommandRun(t, "-db", databasePath, "-tree", "-name", "Missing")
	if ok || !strings.Contains(out, `no value for key "Missing"`) {
		t.Errorf("-tree of a name the database does not hold: ok %v, output %q", ok, out)
	}
}

// TestIntegrationPackageDatabaseDamagedValue stores damaged values under the
// program name. Each run is refused with the reason, and none panics.
func TestIntegrationPackageDatabaseDamagedValue(t *testing.T) {
	cases := []struct {
		name   string
		value  []byte
		reason string
	}{
		{"empty value", nil, "empty value"},
		{"not an LZ4 block", []byte{0xff, 0xff}, "lz4codec: decompress"},
		{"entry outside a section", packageDatabaseCompressed(t, "entry\n"), "an entry outside a section"},
		{"header without a blank line", packageDatabaseCompressed(t, "[a] x\n1\n[b] y\n"), "a header without a blank line before it"},
		{"header without ]", packageDatabaseCompressed(t, "[a x\n"), "a header without ]"},
	}
	for _, damaged := range cases {
		t.Run(damaged.name, func(t *testing.T) {
			databasePath := packageDatabaseLoad(t)
			packageDatabaseValueWrite(t, databasePath, "P", damaged.value)
			out, ok := packageCommandRun(t, "-db", databasePath, "-tree", "-name", "P")
			if ok || !strings.Contains(out, damaged.reason) || strings.Contains(out, "panic") {
				t.Errorf("ok %v, output %q, want a refusal with %q", ok, out, damaged.reason)
			}
		})
	}
}

// TestIntegrationPackageDatabaseDamagedPackage stores a package whose header
// entry lacks a column. The refusal names the line of the entry.
func TestIntegrationPackageDatabaseDamagedPackage(t *testing.T) {
	databasePath := packageDatabaseLoad(t)
	packageDatabaseValueWrite(t, databasePath, "P", packageDatabaseCompressed(t, "[packages] key\nK\n"))
	packageDatabaseValueWrite(t, databasePath, "K", packageDatabaseCompressed(t, "[package] blake2-hash name\nhash\n\n[files] key\n"))
	out, ok := packageCommandRun(t, "-db", databasePath, "-tree", "-name", "P")
	if want := `line 2: want 2 columns: "hash"`; ok || !strings.Contains(out, want) {
		t.Errorf("ok %v, output %q, want a refusal with %q", ok, out, want)
	}
}

// TestIntegrationPackageLoadBuiltinImports loads programs that import
// built-in packages. A sys/ import of a built-in package loads, and a bare or
// unknown one is refused before any file is looked for.
func TestIntegrationPackageLoadBuiltinImports(t *testing.T) {
	cases := []struct {
		importPath string
		refusal    string
	}{
		{"sys/os", ""},
		{"os", `built-in package os is imported as "sys/os"`},
		{"sys/nosuch", `unknown built-in package "sys/nosuch"`},
	}
	for _, imported := range cases {
		t.Run(imported.importPath, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "src")
			if err := os.Mkdir(directory, 0o750); err != nil {
				t.Fatal(err)
			}
			source := "package main\n\nimport \"" + imported.importPath + "\"\n\nfunc main() {\n}\n"
			if err := os.WriteFile(filepath.Join(directory, "main.cx"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			out, ok := packageCommandRun(t, "-db", filepath.Join(t.TempDir(), "programs.db"), "-load", "-name", "P", "-path", directory)
			if imported.refusal == "" && !ok {
				t.Errorf("-load refused: %s", out)
			}
			if imported.refusal != "" && (ok || !strings.Contains(out, imported.refusal)) {
				t.Errorf("ok %v, output %q, want a refusal with %q", ok, out, imported.refusal)
			}
		})
	}
}

// TestIntegrationPackageDatabaseImportCycle stores a program whose packages a
// and b import each other, which -load refuses to write. -tree prints the
// cycle once on each branch with a marker, and b again under c and d.
func TestIntegrationPackageDatabaseImportCycle(t *testing.T) {
	databasePath := packageDatabaseLoad(t)
	packageDatabaseValueWrite(t, databasePath, "P", packageDatabaseCompressed(t, "[packages] key\nKmain\nKa\nKb\nKc\nKd\n"))
	for _, name := range []string{"main", "a", "b", "c", "d"} {
		imported := map[string]string{"main": "a\"\nimport \"c", "a": "b", "b": "a", "c": "b\"\nimport \"d", "d": "b"}[name]
		content := fmt.Sprintf("package %s\nimport \"%s\"\n", name, imported)
		packageDatabaseValueWrite(t, databasePath, "K"+name, packageDatabaseCompressed(t, fmt.Sprintf("[package] blake2-hash name\n\"h\" %q\n\n[files] key\nF%s\n", name, name)))
		packageDatabaseValueWrite(t, databasePath, "F"+name, packageDatabaseCompressed(t, fmt.Sprintf("[file] length blake2-hash name\n%d \"h\" %q\n\n[content] quoted\n%q\n", len(content), name+".cx", content)))
	}
	out, ok := packageCommandRun(t, "-db", databasePath, "-tree", "-name", "P")
	if want := "main\n|--a\n|  `--b\n|     `--a (import cycle)\n`--c\n   |--b\n   |  `--a\n   |     `--b (import cycle)\n   `--d\n      `--b\n         `--a\n            `--b (import cycle)\n"; !ok || out != want {
		t.Errorf("-tree: ok %v, output %q, want %q", ok, out, want)
	}
}
