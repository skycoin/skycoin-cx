package packagestore

import (
	"testing"
)

// The package command refuses an empty -name before it opens the database,
// and the loader keys every file and package by its hash.
func TestUnreachableAssertBucketKeyEmpty(t *testing.T) {
	if err := Add("", []byte("v")); err == nil {
		t.Error("Add with an empty key: want an error, got nil")
	}
	if _, err := BucketValueGet(""); err == nil {
		t.Error("Get with an empty key: want an error, got nil")
	}
}

// The package command refuses an empty -db and calls Init once a run.
func TestUnreachableAssertInitPathEmptyOrOpen(t *testing.T) {
	if err := Init(testDatabaseFile("")); err == nil {
		t.Error("Init with an empty path: want an error, got nil")
	}
	if err := Init(testDatabaseFile(testDBPath)); err == nil {
		t.Error("Init while open: want an error, got nil")
	}
}
