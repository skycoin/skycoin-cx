package astapi

import (
	"errors"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PackageFind returns the package named packageName. It does not intern
// the name, since a name that was never interned names no package.
func PackageFind(cxprogram *ast.CXProgram, packageName ast.CXNameText) (*ast.CXPackage, error) {
	packageNameGid, found := cxprogram.CXProgramNameFind(packageName)
	if !found {
		return nil, errors.New("package not found")
	}
	if _, ok := cxprogram.Packages[packageNameGid]; !ok {
		return nil, errors.New("package not found")
	}
	// OBJMODEL: state.CXPackageMng.CXPackageGet(gid), phase 5 #362.
	// Now an arena getter, site S1615.
	return cxprogram.PackageGet(packageNameGid)
}

// FunctionFind returns the function named functionName in any package.
// VIOLATION HOST-144: D, a Go map decides which of two functions with one name is found, needs the order of the
// packages.
func FunctionFind(cxprogram *ast.CXProgram, functionName ast.CXNameText) (*ast.CXFunction, error) {
	functionNameGid, found := cxprogram.CXProgramNameFind(functionName)
	if !found {
		return nil, errors.New("function not found")
	}
	for _, pkgIdx := range cxprogram.Packages {
		// OBJMODEL: state.CXPackageMng.CXPackageGet(gid), phase 5 #362.
		// Now an arena getter, site S1616.
		pkg, err := cxprogram.PackageFromArrayGet(pkgIdx)
		if err != nil {
			return nil, err
		}

		if fnIdx, ok := pkg.Functions[functionNameGid]; ok {
			return cxprogram.CxIrState.CXFunctionMng.CXFunctionGet(fnIdx), nil
		}
	}
	return nil, errors.New("function not found")
}
