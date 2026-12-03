package packagetree

import (
	"errors"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-packagestore"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader"
)

// ImportTreeText is the import tree of a stored program as printed, one
// package per line under the package that imports it.
type ImportTreeText string

func ImportTreeGet(programKey packagestore.BucketKeyText) (output ImportTreeText, err error) {
	if programKey == "" {
		return output, errors.New("GetImportTree: empty program name")
	}
	stored, err := packageloader.ProgramRead(programKey)
	if err != nil {
		return output, err
	}

	var importMap = make(map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText)
	for _, pkg := range stored {
		imports, err := pkg.Imports()
		if err != nil {
			return output, err
		}
		importMap[pkg.Package.PackageName] = imports
	}
	output += "main\n"
	var layers = make(map[int]bool)
	for i, mainImport := range importMap["main"] {
		if i == len(importMap["main"])-1 {
			output += "`--" + ImportTreeText(mainImport) + "\n"
			layers[0] = false
		} else {
			output += "|--" + ImportTreeText(mainImport) + "\n"
			layers[0] = true
		}
		onPath := map[syspackages.PackageImportPathText]bool{"main": true, mainImport: true}
		output += addDependencies(importMap, importMap[mainImport], 1, layers, onPath)
	}
	return output, nil
}

func DependenciesRecursiveAdd(importMap map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText, dependencies []syspackages.PackageImportPathText, depth int, layers map[int]bool) (output ImportTreeText) {
	return addDependencies(importMap, dependencies, depth, layers, map[syspackages.PackageImportPathText]bool{})
}

// addDependencies is DependenciesRecursiveAdd with the packages on the current
// branch in onPath. The import map comes from stored data, so a cycle is
// printed once with a marker instead of recursing forever.
func addDependencies(importMap map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText, dependencies []syspackages.PackageImportPathText, depth int, layers map[int]bool, onPath map[syspackages.PackageImportPathText]bool) (output ImportTreeText) {
	for i, dependencyImport := range dependencies {
		for l := 0; l < depth; l++ {
			if layers[l] {
				output += "|  "
			} else {
				output += "   "
			}
		}
		var branch ImportTreeText = "|--"
		layers[depth] = true
		if i == len(dependencies)-1 {
			branch = "`--"
			layers[depth] = false
		}
		if onPath[dependencyImport] {
			output += branch + ImportTreeText(dependencyImport) + " (import cycle)\n"
			continue
		}
		output += branch + ImportTreeText(dependencyImport) + "\n"
		onPath[dependencyImport] = true
		output += addDependencies(importMap, importMap[dependencyImport], depth+1, layers, onPath)
		delete(onPath, dependencyImport)
	}
	return output
}
