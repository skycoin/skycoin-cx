package main

import (
	"errors"
	"path/filepath"
	"testing"
)

// CXPathSourceDirectory fell back to os/user only and panicked where
// user.Current fails, as on js/wasm.
func TestCXPathSourceDirectoryWithoutUser(t *testing.T) {
	saved := cxPathHomeDirectory
	defer func() { cxPathHomeDirectory = saved }()
	t.Setenv("CXPATH", "")

	cxPathHomeDirectory = func() (string, error) { return "/home/tester", nil }
	if source, err := CXPathSourceDirectory(cxCmdFlags{}); err != nil || source != filepath.Join("/home/tester", "cx", "src") {
		t.Errorf("from the home directory: %v, source %q", err, source)
	}

	cxPathHomeDirectory = func() (string, error) { return "", errors.New("no home") }
	if _, err := CXPathSourceDirectory(cxCmdFlags{}); err == nil {
		t.Error("CXPathSourceDirectory without CXPATH and home returned no error")
	}

	t.Setenv("CXPATH", "/opt/cx")
	if source, err := CXPathSourceDirectory(cxCmdFlags{}); err != nil || source != filepath.Join("/opt/cx", "src") {
		t.Errorf("with CXPATH: %v, source %q", err, source)
	}
}

// --cxpath comes before CXPATH.
func TestCXPathSourceDirectoryFlagFirst(t *testing.T) {
	t.Setenv("CXPATH", "/opt/cx")
	workspace := t.TempDir()
	source, err := CXPathSourceDirectory(cxCmdFlags{cxpath: workspace})
	if err != nil || source != filepath.Join(workspace, "src") {
		t.Errorf("with --cxpath: %v, source %q", err, source)
	}
}
