package main

import (
	"strings"
	"testing"
)

func TestFunctionalDocumentTablesListCodes(t *testing.T) {
	codes := map[string]hostCode{
		"HOST-001": {codeClass: "T", codeStatus: "open", codeEffects: "DR", codeFile: "t0-cx-core-clock/clock-read.go", codeFunction: "ClockRead", codeNote: "reads the clock"},
		"HOST-002": {codeClass: "F", codeStatus: "removed", codeEffects: "-", codeFile: "t4-cx-library-files/file-open.go", codeFunction: "*", codeNote: "opens a file"},
	}
	page := "before\n" + documentTableBegin + "old\n" + documentTableEnd + "after\n"
	updated, err := documentTablesReplace([]byte(page), codes)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"before\n",
		"\nafter\n",
		"| core | 1 | 1 | 0 | 0 | 0 |",
		"| library | 1 | 0 | 0 | 0 | 1 |",
		"| all | 2 | 1 | 0 | 0 | 1 |",
		"| HOST-001 | `t0-cx-core-clock/clock-read.go` `ClockRead` | reads the clock | equal runs, replay | open |",
		"| HOST-002 | `t4-cx-library-files/file-open.go` | opens a file | none | removed |",
	} {
		if !strings.Contains(string(updated), want) {
			t.Errorf("no %q in\n%s", want, updated)
		}
	}
	if strings.Contains(string(updated), "old\n") {
		t.Error("the old tables are still there")
	}
	if _, err := documentTablesReplace([]byte("no marks"), codes); err == nil {
		t.Error("a page without marks is accepted")
	}
}
