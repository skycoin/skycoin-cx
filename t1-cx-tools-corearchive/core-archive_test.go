package corearchive_test

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-corearchive"
)

// TestFunctionalLibrarySetsMakefile checks that LibrarySets are the CORE_LIBRARY_SETS
// of the Makefile, which make build and make release-archives build.
func TestFunctionalLibrarySetsMakefile(t *testing.T) {
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout ends the lines with \r\n.
	makefile = bytes.ReplaceAll(makefile, []byte("\r\n"), []byte("\n"))
	match := regexp.MustCompile(`(?m)^CORE_LIBRARY_SETS := ((?:.*\\\n)*.*)$`).FindSubmatch(makefile)
	if match == nil {
		t.Fatal("no CORE_LIBRARY_SETS in the Makefile")
	}
	var want []string
	for _, libraries := range corearchive.LibrarySets {
		if len(libraries) == 0 {
			want = append(want, "none")
			continue
		}
		want = append(want, strings.Join(librarySetNames(libraries), ","))
	}
	got := strings.Fields(strings.ReplaceAll(string(match[1]), "\\\n", " "))
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("CORE_LIBRARY_SETS of the Makefile is\n%v\nLibrarySets is\n%v", got, want)
	}
}

// librarySetNames returns the names of libraries as text.
func librarySetNames(libraries []syspackages.PackageLibraryName) []string {
	names := make([]string, len(libraries))
	for index, library := range libraries {
		names[index] = string(library)
	}
	return names
}
