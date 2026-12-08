// Command t0-cx-tools-names writes one CSV row per declared name in the Go
// and CX sources of one or more repositories, for the naming review of
// AGENTS.md. Usage: go run ./t0-cx-tools-names [-out file.csv] repo...
// With -check allowlist it fails on a Go name that breaks the Naming rules
// and is not in the allowlist, or on an allowlist entry that is fixed.
// With -references names or -references-file file it lists every definition
// and use of each name, as text or with -format csv.
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// NameRepositoryName is the directory name of a scanned repository.
type NameRepositoryName string

// NameLanguageName is the language a name is declared in.
type NameLanguageName string

// The languages of the scanned files.
const (
	NameLanguageGo NameLanguageName = "go"
	NameLanguageCX NameLanguageName = "cx"
)

// NamePackageName is the Go package clause or the CX package of a name.
type NamePackageName string

// NameDirectoryName is the top level directory of a Go package, such as
// t0-cx-tools-names.
type NameDirectoryName string

// NameFilePathText is the slash separated path of a file from the root of
// its repository.
type NameFilePathText string

// NameDeclaredIdentifier is a declared name as written in the source.
type NameDeclaredIdentifier string

// NameKindName is what a declaration declares, such as function or
// local_variable, the kind column of the CSV.
type NameKindName string

// NameParentText is the declaration a name belongs to, such as a type, a
// function or Type.Method, empty at package level.
type NameParentText string

// NameWordText is one lower case word of a name.
type NameWordText string

// NameFindingText says why a name breaks the Naming rules.
type NameFindingText string

// NameCheckKeyText is the allowlist key of a finding,
// file|kind|parent|name.
type NameCheckKeyText string

// NameCheckReportLineText is a key with its finding, as the check prints it.
type NameCheckReportLineText string

// NameRowFlagText is a bool as the CSV spells it.
type NameRowFlagText string

// The spellings of a bool in the CSV.
const (
	NameRowFlagYes NameRowFlagText = "yes"
	NameRowFlagNo  NameRowFlagText = "no"
)

// NameRow is one declared name and where it is declared.
type NameRow struct {
	Repository   NameRepositoryName
	Language     NameLanguageName
	Package      NamePackageName
	File         NameFilePathText
	Line         int
	Column       int
	DeclaredName NameDeclaredIdentifier
	Kind         NameKindName
	Parent       NameParentText
	Exported     bool
	TestFile     bool
}

// NameRowHeader is the CSV header, in NameRow field order.
var NameRowHeader = []string{"repository", "language", "module_or_package", "file", "line", "column", "name", "kind", "parent", "exported", "test_file"}

func main() {
	os.Exit(NamesCommandRun(os.Args[1:], os.Stdout, os.Stderr))
}

// NamesCommandRun runs the command with its arguments and returns the exit
// code, so a test runs it as a user does.
func NamesCommandRun(arguments []string, output, errorOutput io.Writer) int {
	flags := flag.NewFlagSet("t0-cx-tools-names", flag.ContinueOnError)
	flags.SetOutput(errorOutput)
	outPath := flags.String("out", "", "file to write, standard output when empty")
	allowlistPath := flags.String("check", "", "allowlist file, check the Go names against it instead of writing CSV")
	referenceNames := flags.String("references", "", "comma separated names, list every definition and use of each")
	referenceNamesFile := flags.String("references-file", "", "file of names, allowlist keys or check output lines, list every definition and use of each name")
	referenceFormat := flags.String("format", string(NameReferenceFormatText), "references output format, text or csv")
	if err := flags.Parse(arguments); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		fmt.Fprintln(errorOutput, "usage: t0-cx-tools-names [-out file] [-check allowlist | -references names | -references-file file [-format text|csv]] repository...")
		return 2
	}
	var rows []NameRow
	for _, repositoryPath := range flags.Args() {
		repositoryRows, err := RepositoryNames(repositoryPath)
		if err != nil {
			fmt.Fprintln(errorOutput, err)
			return 1
		}
		rows = append(rows, repositoryRows...)
	}
	NameRowsSort(rows)
	if *allowlistPath != "" {
		clean, err := NameCheckRun(rows, *allowlistPath, output)
		if err != nil {
			fmt.Fprintln(errorOutput, err)
		}
		if err != nil || !clean {
			return 1
		}
		return 0
	}
	format := NameReferenceFormatName(*referenceFormat)
	if format != NameReferenceFormatText && format != NameReferenceFormatCSV {
		fmt.Fprintln(errorOutput, "unknown -format", format, "want text or csv")
		return 2
	}
	if *outPath != "" {
		file, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintln(errorOutput, err)
			return 1
		}
		defer file.Close()
		output = file
	}
	if *referenceNames != "" || *referenceNamesFile != "" {
		names, err := NameReferenceNamesRead(*referenceNames, *referenceNamesFile)
		if err != nil {
			fmt.Fprintln(errorOutput, err)
			return 1
		}
		if err := NameReferencesRun(names, flags.Args(), rows, format, output); err != nil {
			fmt.Fprintln(errorOutput, err)
			return 1
		}
		return 0
	}
	if err := NameRowsWrite(output, rows); err != nil {
		fmt.Fprintln(errorOutput, err)
		return 1
	}
	return 0
}

// RepositorySourceFilesWalk calls visit with the slash separated relative
// path and the full path of every Go and CX file of a repository. Hidden
// directories, vendor, testdata and node_modules are skipped.
func RepositorySourceFilesWalk(absolutePath string, visit func(relativePath NameFilePathText, fullPath string) error) error {
	return filepath.WalkDir(absolutePath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := entry.Name()
		if entry.IsDir() {
			if path != absolutePath && (strings.HasPrefix(base, ".") || base == "vendor" || base == "testdata" || base == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if extension := filepath.Ext(base); extension != ".go" && extension != ".cx" {
			return nil
		}
		relativePath, err := filepath.Rel(absolutePath, path)
		if err != nil {
			return err
		}
		return visit(NameFilePathText(filepath.ToSlash(relativePath)), path)
	})
}

// RepositoryNames walks one repository and returns the names of its Go and
// CX files.
func RepositoryNames(repositoryPath string) ([]NameRow, error) {
	absolutePath, err := filepath.Abs(repositoryPath)
	if err != nil {
		return nil, err
	}
	repository := NameRepositoryName(filepath.Base(absolutePath))
	goFiles := map[string][]NameFilePathText{}
	var rows []NameRow
	err = RepositorySourceFilesWalk(absolutePath, func(relativePath NameFilePathText, fullPath string) error {
		if path.Ext(string(relativePath)) == ".go" {
			directory := path.Dir(string(relativePath))
			goFiles[directory] = append(goFiles[directory], relativePath)
			return nil
		}
		source, err := os.ReadFile(fullPath)
		if err != nil {
			return err
		}
		rows = append(rows, CXFileNames(repository, relativePath, source)...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, files := range goFiles {
		directoryRows, err := GoDirectoryNames(repository, absolutePath, files)
		if err != nil {
			return nil, err
		}
		rows = append(rows, directoryRows...)
	}
	opcodeRows, err := OpcodeNames(repository, absolutePath)
	if err != nil {
		return nil, err
	}
	rows = append(rows, opcodeRows...)
	return rows, nil
}

// NameRowsSort orders rows by repository, file, line, column, then kind and
// name so the output is stable.
func NameRowsSort(rows []NameRow) {
	sort.Slice(rows, func(leftIndex, rightIndex int) bool {
		left, right := rows[leftIndex], rows[rightIndex]
		if left.Repository != right.Repository {
			return left.Repository < right.Repository
		}
		if left.File != right.File {
			return left.File < right.File
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		if left.Kind != right.Kind {
			return left.Kind < right.Kind
		}
		return left.DeclaredName < right.DeclaredName
	})
}

// NameRowsWrite writes the header and rows as RFC 4180 CSV.
func NameRowsWrite(output io.Writer, rows []NameRow) error {
	writer := csv.NewWriter(output)
	writer.UseCRLF = true
	if err := writer.Write(NameRowHeader); err != nil {
		return err
	}
	for _, row := range rows {
		record := []string{string(row.Repository), string(row.Language), string(row.Package), string(row.File), strconv.Itoa(row.Line), strconv.Itoa(row.Column), string(row.DeclaredName), string(row.Kind), string(row.Parent), string(YesNo(row.Exported)), string(YesNo(row.TestFile))}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

// YesNo spells a bool as the CSV does.
func YesNo(condition bool) NameRowFlagText {
	if condition {
		return NameRowFlagYes
	}
	return NameRowFlagNo
}
