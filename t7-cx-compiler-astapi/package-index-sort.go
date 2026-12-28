package astapi

import (
	"maps"
	"slices"

	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// packageIndexesSorted returns the packages of packages in the order they were
// added to the program, as a loop over a Go map has another order every time.
func packageIndexesSorted(packages map[stringpool.StringGid]ast.CXPackageIndex) []ast.CXPackageIndex {
	return slices.Sorted(maps.Values(packages))
}
