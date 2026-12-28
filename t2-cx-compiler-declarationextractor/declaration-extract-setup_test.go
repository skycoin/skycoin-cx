package declarationextractor_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
)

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
	databaseFile, err := hostpath.DatabaseFileNew(filepath.Join(dir, "program_list.db"))
	if err == nil {
		err = packagestore.Init(databaseFile)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer packagestore.Close()
	return m.Run()
}
