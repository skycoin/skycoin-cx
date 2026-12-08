package opcodetable

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
)

// TestFunctionalLibraryTablesConsistent fails when a library or function number breaks
// the numbering rules in library-table.go.
func TestFunctionalLibraryTablesConsistent(t *testing.T) {
	names := map[syspackages.PackageLibraryName]bool{}
	for i, library := range LibraryTable {
		if library.LibraryCode != i+1 || library.LibraryCode >= LibraryCount || library.LibraryName == "" || names[library.LibraryName] {
			t.Errorf("library %+v: numbers must start at 1 and be dense below LibraryCount, names unique", library)
		}
		names[library.LibraryName] = true
		if !LanguageVersionValid(library.LibraryVersionAdded) || library.LibraryVersionAdded > LanguageVersionCurrent {
			t.Errorf("library %+v: bad version added", library)
		}
	}
	if len(LibraryTable) != LibraryCount-1 {
		t.Errorf("%d libraries, LibraryCount is %d", len(LibraryTable), LibraryCount)
	}

	live := map[CXBuiltinName]bool{}
	previousLibrary, previousNumber := 0, 0
	for _, row := range LibraryFunctionLifecycleTable {
		if row.LibraryCode != previousLibrary {
			if row.LibraryCode < previousLibrary {
				t.Errorf("row %+v: libraries out of order", row)
			}
			previousLibrary, previousNumber = row.LibraryCode, 0
		}
		if LibraryNameOf(row.LibraryCode) == "" || row.FunctionCode <= 0 || row.FunctionCode < previousNumber || row.BuiltinName == "" {
			t.Errorf("row %+v: unknown library, or numbers not positive and in order", row)
		}
		previousNumber = row.FunctionCode
		if !LanguageVersionValid(row.VersionAdded) || row.VersionAdded > LanguageVersionCurrent {
			t.Errorf("row %+v: bad version added", row)
		}
		if row.VersionDeprecated == 0 {
			if row.VersionReassignable != 0 || live[row.BuiltinName] {
				t.Errorf("row %+v: live row with a reassignable version, or a name live twice", row)
			}
			live[row.BuiltinName] = true
			if opcode, found := OpcodeLifecycleLiveByName(row.BuiltinName); found {
				t.Errorf("row %+v: name is also the live opcode %d", row, opcode.Code)
			}
			continue
		}
		if row.VersionDeprecated < row.VersionAdded || row.VersionReassignable != LanguageVersionReassignable(row.VersionDeprecated) {
			t.Errorf("row %+v: bad version deprecated or reassignable", row)
		}
	}
}
