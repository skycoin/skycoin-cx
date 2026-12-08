package packagestore

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

var testDBPath string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "plbolt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	testDBPath = filepath.Join(dir, "program_list.db")
	if err := Init(testDatabaseFile(testDBPath)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer Close()
	return m.Run()
}

// testDatabaseFile stands in for hostpath.DatabaseFile, which a tier 0 test
// cannot import.
type testDatabaseFile string

func (databaseFile testDatabaseFile) Text() string {
	return string(databaseFile)
}
