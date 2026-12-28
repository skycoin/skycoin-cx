package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testSource = `package clock

import (
	"os"
	"time"
)

// VIOLATION HOST-001: T, reads the clock of the host.
func ClockRead() time.Time { return time.Now() }

func StopSend(stops chan bool) { stops <- true }

func PathRead(os pathTable) string { return os.Name }
`

// testSites scans source as a file of a core package.
func testSites(t *testing.T, fileName string, source string) ([]hostSite, map[string]string) {
	t.Helper()
	root := t.TempDir()
	folder := filepath.Join(root, "t0-cx-core-clock")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, fileName), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	sites, comments, err := sourceScan(root)
	if err != nil {
		t.Fatal(err)
	}
	return sites, comments
}

func TestFunctionalSourceScanFindsUses(t *testing.T) {
	sites, comments := testSites(t, "clock-read.go", testSource)
	var found []string
	for _, site := range sites {
		found = append(found, site.siteFunction+" "+site.siteUse+" "+site.siteCode)
	}
	want := "ClockRead time.Now HOST-001,StopSend channel ,StopSend channel send "
	if got := strings.Join(found, ","); got != want {
		t.Errorf("sites %q, want %q", got, want)
	}
	if comments["HOST-001"] != "t0-cx-core-clock/clock-read.go" {
		t.Errorf("comments %v", comments)
	}
}

func TestFunctionalReportComparesCodes(t *testing.T) {
	file := "t0-cx-core-clock/clock-read.go"
	coded := []hostSite{{siteFile: file, siteLine: 9, siteUse: "time.Now", siteCode: "HOST-001", siteCodeClass: "T"}}
	uncoded := []hostSite{{siteFile: file, siteLine: 9, siteUse: "time.Now"}}
	comments := map[string]string{"HOST-001": file}
	tests := []struct {
		name     string
		sites    []hostSite
		comments map[string]string
		code     hostCode
		want     string
	}{
		{"listed", coded, comments, hostCode{codeClass: "T", codeSiteCount: 1, codeFile: file}, ""},
		{"no code", append(uncoded, coded...), comments, hostCode{codeClass: "T", codeSiteCount: 1, codeFile: file}, "without a HOST code"},
		{"more uses", append(coded, coded...), comments, hostCode{codeClass: "T", codeSiteCount: 1, codeFile: file}, "allows 1"},
		{"fewer uses", coded, comments, hostCode{codeClass: "T", codeSiteCount: 2, codeFile: file}, "lower the 2"},
		{"other class", coded, comments, hostCode{codeClass: "F", codeSiteCount: 1, codeFile: file}, "says class"},
		{"removed", nil, comments, hostCode{codeClass: "T", codeRemoved: true, codeFile: file}, "marked removed"},
		{"no comment", nil, nil, hostCode{codeClass: "T", codeFile: file}, "no comment left"},
	}
	for _, test := range tests {
		var output bytes.Buffer
		passed := report(&output, test.sites, test.comments, map[string]hostCode{"HOST-001": test.code})
		if passed != (test.want == "") || !strings.Contains(output.String(), test.want) {
			t.Errorf("%s: passed %v, output %q", test.name, passed, output.String())
		}
	}
}

func TestFunctionalGeneratedSitesTakeTheListedCode(t *testing.T) {
	sites, comments := testSites(t, "clock-read_gen.go", "package clock\n\nimport \"os\"\n\nvar exit = os.Exit\n")
	file := "t0-cx-core-clock/clock-read_gen.go"
	generatedSitesCode(sites, comments, map[string]hostCode{"HOST-002": {codeClass: "P", codeSiteCount: 1, codeFile: file}})
	if len(sites) != 1 || sites[0].siteCode != "HOST-002" || comments["HOST-002"] != file {
		t.Errorf("sites %v, comments %v", sites, comments)
	}
}

func TestFunctionalCFileCodeCoversItsHeaders(t *testing.T) {
	sites, _ := testSites(t, "runtime.c.txt", "// VIOLATION HOST-003: S, uses the host.\n#include <math.h>\n#include <stdio.h>\n")
	if len(sites) != 1 || sites[0].siteUse != "stdio.h" || sites[0].siteCode != "HOST-003" {
		t.Errorf("sites %v", sites)
	}
}
