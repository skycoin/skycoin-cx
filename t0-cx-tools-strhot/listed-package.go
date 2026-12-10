package main

// listedPackage is the part of `go list -json` the tool reads.
type listedPackage struct {
	ImportPath packageImportPathText
	Dir        packageDirectoryPathText
	GoFiles    []packageGoFileName
	Export     packageExportPathText
	Module     *struct{ Path packageModulePathText }
}
