package packagegraph

import (
	"errors"
	"strconv"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

// ImportGraphText is the import graph of a stored program, one line per
// package with its id, module and the ids it imports.
type ImportGraphText string

func ImportGraphGet(programKey packagestore.BucketKeyText) (output ImportGraphText, err error) {
	if programKey == "" {
		return output, errors.New("GetImportGraph: empty program name")
	}
	stored, err := packageloader.ProgramRead(programKey)
	if err != nil {
		return output, err
	}

	var importMap = make(map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText)
	var indexList = make([]syspackages.PackageImportPathText, 0)
	var importIndexMap = make(map[syspackages.PackageImportPathText]int)
	for _, pkg := range stored {
		imports, err := pkg.Imports()
		if err != nil {
			return output, err
		}
		indexList = append(indexList, pkg.Package.PackageName)
		importIndexMap[pkg.Package.PackageName] = len(indexList) - 1
		importMap[pkg.Package.PackageName] = imports
	}
	var otherImports []ImportGraphText
	for i, module := range indexList {
		output += ImportGraphText("id=" + strconv.Itoa(i) + ", ")
		output += ImportGraphText("module=" + module + ", ")
		var importIDs ImportGraphText = "imports="
		imports := importMap[module]
		for _, importPath := range imports {
			importIndex, ok := importIndexMap[importPath]
			if !ok {
				importIndex = len(indexList) + len(otherImports)
				importIndexMap[importPath] = importIndex
				otherImports = append(otherImports, ImportGraphText("id="+strconv.Itoa(importIndex)+", module=")+ImportGraphText(importPath)+", imports=,\n")
			}
			importIDs += ImportGraphText(strconv.Itoa(importIndex) + ",")
		}
		output += importIDs + "\n"
	}
	for _, otherImport := range otherImports {
		output += otherImport
	}
	return output, nil
}
