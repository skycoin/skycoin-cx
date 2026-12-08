package packagestore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	bbolt "go.etcd.io/bbolt"

	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
)

func TestEmptyKey(t *testing.T) {
	if err := Add("", []byte("v")); err == nil {
		t.Error("Add with an empty key: want an error, got nil")
	}
	if _, err := BucketValueGet(""); err == nil {
		t.Error("Get with an empty key: want an error, got nil")
	}
}

func TestDatabaseAtGivenPathHeldOpen(t *testing.T) {
	if err := Add("k", []byte("v")); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "program_list.db")); err == nil {
		t.Errorf("program_list.db was written next to the executable in %s", filepath.Dir(exe))
	}
	if _, err := os.Stat(testDBPath); err != nil {
		t.Errorf("no database at the path given to Init: %v", err)
	}
	other, err := bbolt.Open(testDBPath, 0644, &bbolt.Options{Timeout: 100 * time.Millisecond})
	if err == nil {
		other.Close()
		t.Error("the database is not held open between calls, a second open got the lock")
	}
}

func TestInitNeedsPath(t *testing.T) {
	if err := Init(hostpath.DatabaseFile{}); err == nil {
		t.Error("Init with an empty path: want an error, got nil")
	}
	databaseFile, err := hostpath.DatabaseFileNew(testDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := Init(databaseFile); err == nil {
		t.Error("Init while open: want an error, got nil")
	}
}
