package main

import (
	"regexp"
	"strings"
)

// sampleImport is a package whose functions a test sample calls, such as
// gobytes.NewBufferString for an io.Reader, in CX and in Go.
type sampleImport struct {
	importCXPath, importGoPath string
	importCXCall, importGoCall *regexp.Regexp
}

var sampleImports = []sampleImport{
	{"sys/gobytes", "bytes", regexp.MustCompile(`\bgobytes\.`), regexp.MustCompile(`(^|[^\w.])bytes\.`)},
	{"sys/gostrings", "strings", regexp.MustCompile(`\bgostrings\.`), regexp.MustCompile(`(^|[^\w.])strings\.`)},
}

// sampleImportsAdd adds after the line after the imports of source, the CX
// test when cx and else the Go oracle, of the packages its samples call,
// other than ownPath, the import path of the package under test.
func sampleImportsAdd(source string, after string, ownPath string, cx bool) string {
	var imports strings.Builder
	for _, imported := range sampleImports {
		importPath, call := imported.importGoPath, imported.importGoCall
		line := "\t" + `"` + importPath + `"` + "\n"
		if cx {
			importPath, call = imported.importCXPath, imported.importCXCall
			line = `import "` + importPath + `"` + "\n"
		}
		if importPath != ownPath && call.MatchString(source) {
			imports.WriteString(line)
		}
	}
	return strings.Replace(source, after, after+imports.String(), 1)
}
