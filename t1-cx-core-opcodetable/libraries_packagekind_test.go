package opcodetable

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
)

// TestLibraryTablePackageClassified fails when a library of LibraryTable is
// not named by exactly one row of syspackages.PackageClassTable, or a row
// names a library that does not exist.
func TestLibraryTablePackageClassified(t *testing.T) {
	rows := map[syspackages.PackageLibraryName]int{}
	for _, class := range syspackages.PackageClassTable {
		for _, name := range class.PackageClassLibraryNames {
			if _, found := LibraryByName(string(name)); !found {
				t.Errorf("package %s names the unknown library %s", class.PackageClassName, name)
			}
			rows[name]++
		}
	}
	for _, library := range LibraryTable {
		if rows[syspackages.PackageLibraryName(library.LibraryName)] != 1 {
			t.Errorf("library %s is named by %d rows of PackageClassTable, want 1", library.LibraryName, rows[syspackages.PackageLibraryName(library.LibraryName)])
		}
	}
}
