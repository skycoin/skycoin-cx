package corearchive_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-corearchive"
)

// coresWrite writes a small stand-in for every core of goos into a new
// directory and returns it with the cores by file name.
func coresWrite(t *testing.T, goos corearchive.PlatformOperatingSystemName) (string, map[corearchive.EntryFileName][]byte) {
	t.Helper()
	directory := t.TempDir()
	cores := map[corearchive.EntryFileName][]byte{}
	for index, libraries := range corearchive.LibrarySets {
		name := corearchive.FileName(libraries, goos)
		core := bytes.Repeat([]byte("shared core code "), 4096)
		core = append(core, []byte(strings.Repeat(string(name), index+1))...)
		if err := os.WriteFile(filepath.Join(directory, string(name)), core, 0o755); err != nil {
			t.Fatal(err)
		}
		cores[name] = core
	}
	return directory, cores
}

func TestArchiveCoreExtract(t *testing.T) {
	directory, cores := coresWrite(t, "linux")
	var archive bytes.Buffer
	if err := corearchive.Write(&archive, directory, "linux", "amd64"); err != nil {
		t.Fatal(err)
	}
	platform, err := corearchive.Platform(archive.Bytes())
	if err != nil || platform != "linux/amd64" {
		t.Fatalf("Platform = %q, %v, want linux/amd64", platform, err)
	}
	for name, want := range cores {
		core, err := corearchive.CoreExtract(archive.Bytes(), name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.Equal(core, want) {
			t.Fatalf("%s: extracted %d bytes, not the %d written", name, len(core), len(want))
		}
	}
	if _, err := corearchive.CoreExtract(archive.Bytes(), "cx-core-gl"); err == nil {
		t.Fatal("CoreExtract of a core the archive lacks gave no error")
	}
	var total int
	for _, core := range cores {
		total += len(core)
	}
	if archive.Len()*10 > total {
		t.Errorf("archive of %d bytes for %d bytes of cores that share their code, want one solid stream", archive.Len(), total)
	}
}

func TestArchiveSameForSameCores(t *testing.T) {
	directory, _ := coresWrite(t, "windows")
	var first, second bytes.Buffer
	if err := corearchive.Write(&first, directory, "windows", "arm64"); err != nil {
		t.Fatal(err)
	}
	if err := corearchive.Write(&second, directory, "windows", "arm64"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("two archives of the same cores differ")
	}
	if _, err := corearchive.CoreExtract(first.Bytes(), "cx-core-file-net.exe"); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveWriteMissingCore(t *testing.T) {
	directory, _ := coresWrite(t, "linux")
	if err := os.Remove(filepath.Join(directory, "cx-core-net-cipher")); err != nil {
		t.Fatal(err)
	}
	if err := corearchive.Write(&bytes.Buffer{}, directory, "linux", "amd64"); err == nil {
		t.Fatal("Write with a core missing gave no error")
	}
}

func TestSumsRefuseChangedCore(t *testing.T) {
	sums := corearchive.SumsFormat(map[corearchive.EntryFileName][]byte{"cx-core": []byte("core")})
	hashes, err := corearchive.SumsParse(sums)
	if err != nil {
		t.Fatal(err)
	}
	if !corearchive.SumMatches(hashes, "cx-core", []byte("core")) {
		t.Fatal("the core does not match its own sum")
	}
	if corearchive.SumMatches(hashes, "cx-core", []byte("corf")) || corearchive.SumMatches(hashes, "cx-core-file", []byte("core")) {
		t.Fatal("a changed core or another name matches")
	}
	if _, err := corearchive.SumsParse([]byte("abc  cx-core\n")); err == nil {
		t.Fatal("SumsParse took a short hash")
	}
}

// TestLibrarySetsMakefile checks that LibrarySets are the CORE_LIBRARY_SETS
// of the Makefile, which make build and make release-archives build.
func TestLibrarySetsMakefile(t *testing.T) {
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
