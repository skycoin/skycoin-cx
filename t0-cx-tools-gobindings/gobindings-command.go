// Command gobindings writes the CX bindings of Go standard library packages
// into t5-cx-library-gostd. It reads the exported functions of each package
// listed in t5-cx-library-gostd/package-list.txt with go/types, keeps those
// whose inputs and outputs are CX types, and writes their handlers, a CX test
// program that calls each one and the output Go gives for the same calls.
//
//	go run ./t0-cx-tools-gobindings -root .                  regenerate every package
//	go run ./t0-cx-tools-gobindings -root . -add encoding/base32 add a package and regenerate
//
// See docs/GoStandardLibrary.md.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := flag.String("root", ".", "the skycoin-cx repository")
	add := flag.String("add", "", "a Go import path to add to the package list before generating")
	flag.Parse()
	if err := bindingsGenerate(*root, *add); err != nil {
		fmt.Fprintln(os.Stderr, "gobindings:", err)
		os.Exit(1)
	}
}

// bindingsGenerate adds importPath to the package list when it is not "",
// then writes the bindings, tests and report of every listed package.
func bindingsGenerate(root string, importPath string) error {
	listPath := filepath.Join(root, libraryDirectory, packageListFileName)
	entries, err := packageListRead(listPath)
	if err != nil {
		return err
	}
	if importPath != "" {
		if packageListed(entries, importPath) {
			return fmt.Errorf("%s is already listed in %s", importPath, listPath)
		}
		entries = append(entries, packageListEntry{EntryImportPath: importPath})
		if err := packageListWrite(listPath, entries); err != nil {
			return err
		}
	}
	codes, err := strhotCodeTableRead(root)
	if err != nil {
		return err
	}
	var report strings.Builder
	var cxNames []string
	report.WriteString(reportHeader)
	for _, entry := range entries {
		bindings, err := packageBindingsRead(entry)
		if err != nil {
			return err
		}
		if err := bindingsWrite(root, &bindings, codes); err != nil {
			return err
		}
		reportPackageWrite(&report, bindings)
		cxNames = append(cxNames, bindings.BindingsCXName)
	}
	if err := codes.write(root); err != nil {
		return err
	}
	if err := libraryWrite(root, cxNames); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, libraryDirectory, reportFileName), []byte(report.String()), 0o644)
}
