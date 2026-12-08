package opcodetable

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

const opcodesCSVPath = "../docs/opcodes.csv"

func TestFunctionalOpcodeLifecycleTableConsistent(t *testing.T) {
	live := map[CXBuiltinName]int{}
	byNumber := map[int][]OpcodeLifecycle{}
	previous := 0
	for _, row := range OpcodeLifecycleTable {
		if row.Code <= 0 || row.Code < previous || row.BuiltinName == "" {
			t.Errorf("row %+v: numbers must be positive and in order", row)
		}
		previous = row.Code
		byNumber[row.Code] = append(byNumber[row.Code], row)
		if row.VersionAdded != 0 && (!LanguageVersionValid(row.VersionAdded) || row.VersionAdded > LanguageVersionCurrent) {
			t.Errorf("row %+v: bad version added", row)
		}
		if row.VersionDeprecated == 0 {
			if row.VersionReassignable != 0 {
				t.Errorf("row %+v: live row with a reassignable version", row)
			}
			if other, found := live[row.BuiltinName]; found {
				t.Errorf("row %+v: name is also live on %d", row, other)
			}
			live[row.BuiltinName] = row.Code
			continue
		}
		if !LanguageVersionValid(row.VersionDeprecated) || row.VersionDeprecated > LanguageVersionCurrent || row.VersionDeprecated < row.VersionAdded {
			t.Errorf("row %+v: bad version deprecated", row)
		}
		if !LanguageVersionValid(row.VersionReassignable) || row.VersionReassignable < row.VersionDeprecated {
			t.Errorf("row %+v: bad version reassignable", row)
		}
	}
	for number, rows := range byNumber {
		for i := 0; i < len(rows)-1; i++ {
			if rows[i].VersionDeprecated == 0 {
				t.Errorf("number %d: live row %q is followed by another row", number, rows[i].BuiltinName)
			} else if rows[i+1].VersionAdded < rows[i].VersionReassignable {
				t.Errorf("number %d: %q is assigned in %d, inside the window of %q until %d", number, rows[i+1].BuiltinName, rows[i+1].VersionAdded, rows[i].BuiltinName, rows[i].VersionReassignable)
			}
		}
	}
}

func opcodeLifecycleTableCSV() string {
	var b strings.Builder
	b.WriteString("number,name,version_assigned,version_deprecated,version_reassignment_allowed,former_names\n")
	for _, row := range OpcodeLifecycleTable {
		var former []string
		for _, rename := range opcodeRenamesOf(row) {
			former = append(former, fmt.Sprintf("%s@%d", rename.BuiltinNameOld, rename.Version))
		}
		fmt.Fprintf(&b, "%d,%s,%d,%d,%d,%s\n", row.Code, row.BuiltinName, row.VersionAdded, row.VersionDeprecated, row.VersionReassignable, strings.Join(former, ";"))
	}
	return b.String()
}

func TestFunctionalOpcodeLifecycleTableMatchesCSV(t *testing.T) {
	want := opcodeLifecycleTableCSV()
	if os.Getenv("CX_UPDATE_OPCODES_CSV") == "1" {
		if err := os.WriteFile(opcodesCSVPath, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(opcodesCSVPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(got), "\r\n", "\n") != want {
		t.Errorf("%s differs from OpcodeLifecycleTable, run CX_UPDATE_OPCODES_CSV=1 go test ./t1-cx-core-opcodetable", opcodesCSVPath)
	}
}

func TestFunctionalOpcodeLifecycleHistoryMatchesTable(t *testing.T) {
	var want []string
	for _, row := range OpcodeLifecycleTable {
		if row.VersionAdded != 0 {
			want = append(want, fmt.Sprintf("%010d 0 assigned %d %s", row.VersionAdded, row.Code, OpcodeNameAt(row, row.VersionAdded)))
		}
		if row.VersionDeprecated != 0 {
			name := OpcodeNameAt(row, row.VersionDeprecated)
			want = append(want, fmt.Sprintf("%010d 1 deprecated %d %s", row.VersionDeprecated, row.Code, name))
			want = append(want, fmt.Sprintf("%010d 2 reassignable %d %s", row.VersionReassignable, row.Code, name))
		}
	}
	for _, rename := range OpcodeRenameTable {
		want = append(want, fmt.Sprintf("%010d 3 renamed %d %s %s", rename.Version, rename.Code, rename.BuiltinNameOld, rename.BuiltinNameNew))
	}
	sort.Strings(want)
	order := map[string]string{"assigned": "0", "deprecated": "1", "reassignable": "2", "renamed": "3"}
	f, err := os.Open("opcode-history-language-version.go")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var got []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(strings.TrimPrefix(scanner.Text(), "//"))
		if len(fields) < 4 || len(fields[0]) != 10 || order[fields[1]] == "" || fields[0] == "0000000000" {
			continue
		}
		if fields[1] == "renamed" && len(fields) == 5 {
			got = append(got, fmt.Sprintf("%s %s %s %s %s %s", fields[0], order[fields[1]], fields[1], fields[2], fields[3], fields[4]))
		} else if len(fields) == 4 {
			got = append(got, fmt.Sprintf("%s %s %s %s %s", fields[0], order[fields[1]], fields[1], fields[2], fields[3]))
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("opcode-history-language-version.go events differ from OpcodeLifecycleTable, want\n%s", strings.Join(want, "\n"))
	}
}

func TestFunctionalLanguageVersionReassignable(t *testing.T) {
	for deprecated, want := range map[int64]int64{
		2611200001: 2711200001,
		2611209999: 2711200001,
		2802290003: 2903010001,
		2702280001: 2802280001,
		2712310002: 2812310001,
	} {
		if got := LanguageVersionReassignable(deprecated); got != want {
			t.Errorf("LanguageVersionReassignable(%d) = %d, want %d", deprecated, got, want)
		}
	}
}

func TestFunctionalLanguageVersionValid(t *testing.T) {
	for version, want := range map[int64]bool{
		LanguageVersionCurrent: true,
		2802290001:             true,
		2702290001:             false,
		2611200000:             false,
		2613010001:             false,
		2611310001:             false,
		0:                      false,
	} {
		if got := LanguageVersionValid(version); got != want {
			t.Errorf("LanguageVersionValid(%d) = %v, want %v", version, got, want)
		}
	}
}

func TestFunctionalOpcodeRenameTableConsistent(t *testing.T) {
	former := map[CXBuiltinName]bool{}
	var previous int64
	for _, rename := range OpcodeRenameTable {
		if !LanguageVersionValid(rename.Version) || rename.Version > LanguageVersionCurrent || rename.Version < previous {
			t.Errorf("rename %+v: bad version or out of order", rename)
		}
		previous = rename.Version
		if rename.BuiltinNameOld == "" || rename.BuiltinNameOld == rename.BuiltinNameNew || former[rename.BuiltinNameOld] {
			t.Errorf("rename %+v: old name empty, unchanged or renamed twice", rename)
		}
		former[rename.BuiltinNameOld] = true
	}
	for _, row := range OpcodeLifecycleTable {
		if former[row.BuiltinName] {
			t.Errorf("row %+v: name is a former name", row)
		}
		renames := opcodeRenamesOf(row)
		for i, rename := range renames {
			next := row.BuiltinName
			if i+1 < len(renames) {
				next = renames[i+1].BuiltinNameOld
			}
			if rename.BuiltinNameNew != next {
				t.Errorf("rename %+v: new name is not %q", rename, next)
			}
		}
	}
	for _, rename := range OpcodeRenameTable {
		if row, found := OpcodeLifecycleLiveByCode(rename.Code); !found || len(opcodeRenamesOf(row)) == 0 {
			t.Errorf("rename %+v: no row of number %d takes it", rename, rename.Code)
		}
	}
	if rename, found := OpcodeRenamed("str.concat"); !found || rename.BuiltinNameNew != "string.Concatenation" {
		t.Errorf("OpcodeRenamed(str.concat) = %+v, %v", rename, found)
	}
	if row, found := OpcodeLifecycleLiveByCode(586); !found || OpcodeNameAt(row, 2611200001) != "str.equal_by_value" || OpcodeNameAt(row, LanguageVersionCurrent) != "string.EqualityByByteValue" {
		t.Errorf("OpcodeNameAt of 586 is wrong")
	}
}

func TestFunctionalParseOpsBoundTheConversions(t *testing.T) {
	first, _ := OpcodeLifecycleLiveByName("i8.str")
	last, _ := OpcodeLifecycleLiveByName("f64.f32")
	if StartParseOps != first.Code-1 || EndParseOps != last.Code+1 {
		t.Errorf("START_PARSE_OPS %d and END_PARSE_OPS %d do not bound i8.str %d to f64.f32 %d", StartParseOps, EndParseOps, first.Code, last.Code)
	}
}
