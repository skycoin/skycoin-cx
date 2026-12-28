package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A host package uses the computer without a code, and a code in it still
// counts, as it marks a defect.
func TestFunctionalHostLayerScan(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "t0-cx-host-clock")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	source := "package clock\n\nimport \"time\"\n\nfunc Read() { time.Now() }\n\n// VIOLATION HOST-007: T, gives a program the wrong clock.\nfunc Local() { time.Now() }\n"
	if err := os.WriteFile(filepath.Join(folder, "clock.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	sites, comments, err := sourceScan(root)
	if err != nil || len(sites) != 1 || sites[0].siteCode != "HOST-007" || comments["HOST-007"] == "" {
		t.Errorf("sites %v, comments %v, %v", sites, comments, err)
	}
}
