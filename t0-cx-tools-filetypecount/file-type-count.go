// Command filetypecount prints the path of every Go file of a tier folder
// that declares two or more package level types, one per line.
// check-file-types.sh compares the output with file-types-allowlist.txt.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	tierFiles, err := filepath.Glob("t[0-9]*-*/*.go")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// The packages of the t0-cx-library-driver and t9-cx-command-cxos modules.
	modulePackageFiles, err := filepath.Glob("t[0-9]*-*/t[0-9]*-*/*.go")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tierFiles = append(tierFiles, modulePackageFiles...)
	var multipleTypeFiles []string
	for _, tierFile := range tierFiles {
		typeCount, err := fileTypeCount(tierFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if typeCount > 1 {
			multipleTypeFiles = append(multipleTypeFiles, filepath.ToSlash(tierFile))
		}
	}
	slices.Sort(multipleTypeFiles)
	fmt.Print(strings.Join(multipleTypeFiles, "\n"))
	if len(multipleTypeFiles) > 0 {
		fmt.Println()
	}
}

// fileTypeCount counts the type declarations at package level, so a type
// declared inside a function or in a string literal is not counted.
func fileTypeCount(tierFile string) (int, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), tierFile, nil, parser.SkipObjectResolution)
	if err != nil {
		return 0, err
	}
	typeCount := 0
	for _, declaration := range parsed.Decls {
		if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.TYPE {
			typeCount += len(general.Specs)
		}
	}
	return typeCount, nil
}
