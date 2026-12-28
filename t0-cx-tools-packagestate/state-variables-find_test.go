package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFunctionalStateVariablesFind(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{
		"t0-cx-core-sample/sample.go": `package sample

import "errors"

var Unset int
var Counted = 0
var Elsewhere = 1
var addressed = 2
var parts = [2]int{1, 2}
var cache = make(map[string]int)
var constantTable = [2]int{1, 2}
var ErrMissing = errors.New("missing")
var shadowed = 3

func change() *int {
	Counted++
	parts[1] = 4
	shadowed := 5
	shadowed = 6
	_ = shadowed
	return &addressed
}
`,
		"t0-cx-core-sample/sample_test.go": "package sample\n\nvar testOnly int\n",
		"t1-cx-library-other/other.go":     "package other\n\nimport \"github.com/skycoin/skycoin-cx/t0-cx-core-sample\"\n\nvar notCore int\n\nfunc change() { sample.Elsewhere = 2 }\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	variables, err := StateVariablesFind(root)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, name := range []string{"Counted", "Elsewhere", "Unset", "addressed", "cache", "parts"} {
		want = append(want, "t0-cx-core-sample/sample.go|"+name)
	}
	if !slices.Equal(variables, want) {
		t.Errorf("found %q, want %q", variables, want)
	}
}
