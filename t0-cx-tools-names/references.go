package main

import (
	"encoding/csv"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// NameReferenceRoleName says whether a reference declares a name or uses it.
type NameReferenceRoleName string

// The roles of a reference.
const (
	NameReferenceRoleDefinition NameReferenceRoleName = "definition"
	NameReferenceRoleUse        NameReferenceRoleName = "use"
)

// NameReferenceFormatName is the output format of -references.
type NameReferenceFormatName string

// The output formats of -references.
const (
	NameReferenceFormatText NameReferenceFormatName = "text"
	NameReferenceFormatCSV  NameReferenceFormatName = "csv"
)

// NameReferencePathText is the path of a file as the user passed its
// repository, so a text line opens from the working directory.
type NameReferencePathText string

// NameReference is one occurrence of a name in a Go or CX source file. Kind
// and Parent are the declaration's, set for a definition only. Enclosing is
// the function or Type.Method the occurrence is in, empty at package level.
type NameReference struct {
	Repository   NameRepositoryName
	Language     NameLanguageName
	File         NameFilePathText
	FilePath     NameReferencePathText
	Line         int
	Column       int
	DeclaredName NameDeclaredIdentifier
	Role         NameReferenceRoleName
	Kind         NameKindName
	Parent       NameParentText
	Enclosing    NameParentText
	TestFile     bool
}

// NameReferenceHeader is the CSV header of -references -format csv.
var NameReferenceHeader = []string{"repository", "language", "file", "line", "column", "name", "role", "kind", "parent", "enclosing", "test_file"}

// NameReferenceToken is an identifier or a bracket of a source file, the
// tokens that locate a name and the function around it.
type NameReferenceToken struct {
	Text   CXTokenText
	Line   int
	Column int
}

// NameReferencePosition is where a declaration starts in its repository.
type NameReferencePosition struct {
	Repository NameRepositoryName
	File       NameFilePathText
	Line       int
	Column     int
}

// NameReferenceNamesRead returns the names of -references, comma separated,
// followed by those of -references-file, without repeats. A file line is a
// name, an allowlist key file|kind|parent|name, or a line -check prints.
// A line that holds no name, such as the count line of -check, is skipped.
func NameReferenceNamesRead(commaSeparatedNames, namesFile string) ([]NameDeclaredIdentifier, error) {
	var lines []string
	if commaSeparatedNames != "" {
		lines = strings.Split(commaSeparatedNames, ",")
	}
	if namesFile != "" {
		content, err := os.ReadFile(namesFile)
		if err != nil {
			return nil, err
		}
		lines = append(lines, strings.Split(string(content), "\n")...)
	}
	var names []NameDeclaredIdentifier
	seen := map[NameDeclaredIdentifier]bool{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line, _, _ = strings.Cut(line, "  (")
		if index := strings.LastIndex(line, ": "); index >= 0 {
			line = line[index+2:]
		}
		if index := strings.LastIndex(line, "|"); index >= 0 {
			line = line[index+1:]
		}
		referenceName := NameDeclaredIdentifier(strings.TrimSpace(line))
		if referenceName != "" && !strings.ContainsAny(string(referenceName), " \t") && !seen[referenceName] {
			seen[referenceName] = true
			names = append(names, referenceName)
		}
	}
	return names, nil
}

// NameReferencesRun writes every definition and use of names in the
// repositories, as text or CSV.
func NameReferencesRun(names []NameDeclaredIdentifier, repositoryPaths []string, rows []NameRow, format NameReferenceFormatName, output io.Writer) error {
	var references []NameReference
	for _, repositoryPath := range repositoryPaths {
		repositoryReferences, err := RepositoryReferences(repositoryPath, names, rows)
		if err != nil {
			return err
		}
		references = append(references, repositoryReferences...)
	}
	order := map[NameDeclaredIdentifier]int{}
	for index, referenceName := range names {
		order[referenceName] = index
	}
	slices.SortStableFunc(references, func(left, right NameReference) int {
		return order[left.DeclaredName] - order[right.DeclaredName]
	})
	if format == NameReferenceFormatCSV {
		return NameReferencesCSVWrite(output, references)
	}
	return NameReferencesTextWrite(output, names, references)
}

// RepositoryReferences returns the occurrences of names in the Go and CX
// files of one repository, in file, line and column order.
func RepositoryReferences(repositoryPath string, names []NameDeclaredIdentifier, rows []NameRow) ([]NameReference, error) {
	absolutePath, err := filepath.Abs(repositoryPath)
	if err != nil {
		return nil, err
	}
	repository := NameRepositoryName(filepath.Base(absolutePath))
	wanted := map[CXTokenText]bool{}
	for _, referenceName := range names {
		wanted[CXTokenText(referenceName)] = true
	}
	declarations := map[NameReferencePosition]NameRow{}
	for _, row := range rows {
		if row.Repository == repository {
			declarations[NameReferencePosition{row.Repository, row.File, row.Line, row.Column}] = row
		}
	}
	var references []NameReference
	err = RepositorySourceFilesWalk(absolutePath, func(relativePath NameFilePathText, fullPath string) error {
		source, err := os.ReadFile(fullPath)
		if err != nil {
			return err
		}
		language := NameLanguageCX
		tokens := NameReferenceTokensCX(source)
		testFile := CXTestFile(relativePath)
		if path.Ext(string(relativePath)) == ".go" {
			language = NameLanguageGo
			tokens = NameReferenceTokensGo(source)
			testFile = strings.HasSuffix(string(relativePath), "_test.go")
		}
		filePath := NameReferencePathText(path.Join(filepath.ToSlash(repositoryPath), string(relativePath)))
		var enclosing, pending NameParentText
		depth, nesting := 0, 0
		for _, current := range tokens {
			switch current.Text {
			case "(", "[":
				nesting++
				continue
			case ")", "]":
				nesting--
				continue
			case "{":
				if depth == 0 && nesting == 0 && pending != "" {
					enclosing, pending = pending, ""
				}
				depth++
				continue
			case "}":
				depth--
				if depth == 0 {
					enclosing = ""
				}
				continue
			}
			declaration, declared := declarations[NameReferencePosition{repository, relativePath, current.Line, current.Column}]
			if declared && depth == 0 && (declaration.Kind == "function" || declaration.Kind == "method") {
				pending = NameParentText(declaration.DeclaredName)
				if declaration.Kind == "method" {
					pending = declaration.Parent + "." + pending
				}
			}
			if !wanted[current.Text] {
				continue
			}
			reference := NameReference{Repository: repository, Language: language, File: relativePath, FilePath: filePath, Line: current.Line, Column: current.Column, DeclaredName: NameDeclaredIdentifier(current.Text), Role: NameReferenceRoleUse, Enclosing: enclosing, TestFile: testFile}
			if declared && declaration.DeclaredName == reference.DeclaredName {
				reference.Role, reference.Kind, reference.Parent = NameReferenceRoleDefinition, declaration.Kind, declaration.Parent
			}
			references = append(references, reference)
		}
		return nil
	})
	return references, err
}

// NameReferenceTokensGo returns the identifiers and brackets of a Go file,
// skipping comments and literals. A file that does not scan yields what
// scanned before the error.
func NameReferenceTokensGo(source []byte) []NameReferenceToken {
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("", fileSet.Base(), len(source))
	var goScanner scanner.Scanner
	goScanner.Init(file, source, nil, 0)
	var tokens []NameReferenceToken
	for {
		position, kind, literal := goScanner.Scan()
		if kind == token.EOF {
			return tokens
		}
		switch kind {
		case token.IDENT:
		case token.LPAREN, token.RPAREN, token.LBRACK, token.RBRACK, token.LBRACE, token.RBRACE:
			literal = kind.String()
		default:
			continue
		}
		resolved := fileSet.Position(position)
		tokens = append(tokens, NameReferenceToken{Text: CXTokenText(literal), Line: resolved.Line, Column: resolved.Column})
	}
}

// NameReferenceTokensCX returns the identifiers and brackets of a CX file.
func NameReferenceTokensCX(source []byte) []NameReferenceToken {
	var tokens []NameReferenceToken
	for _, current := range CXTokenize(source) {
		switch {
		case current.Kind == CXTokenIdent:
		case current.Kind == CXTokenPunctuation && strings.Contains("()[]{}", string(current.Text)) && len(current.Text) == 1:
		default:
			continue
		}
		tokens = append(tokens, NameReferenceToken{Text: current.Text, Line: current.Line, Column: current.Column})
	}
	return tokens
}

// NameReferencesTextWrite writes, for each name, a count line and then one
// line per reference, path:line:column, the role and where it is.
func NameReferencesTextWrite(output io.Writer, names []NameDeclaredIdentifier, references []NameReference) error {
	for index, referenceName := range names {
		var lines []string
		definitionCount, useCount := 0, 0
		for _, reference := range references {
			if reference.DeclaredName != referenceName {
				continue
			}
			location := fmt.Sprintf("%s:%d:%d", reference.FilePath, reference.Line, reference.Column)
			where := "at package level"
			if reference.Enclosing != "" {
				where = "in " + string(reference.Enclosing)
			}
			if reference.Role == NameReferenceRoleDefinition {
				definitionCount++
				declaration := string(reference.Kind)
				if reference.Parent != "" {
					declaration += " of " + string(reference.Parent)
				}
				lines = append(lines, location+" definition "+declaration)
				continue
			}
			useCount++
			lines = append(lines, location+" use "+where)
		}
		if index > 0 {
			if _, err := fmt.Fprintln(output); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(output, "%s: %d definitions, %d uses\n", referenceName, definitionCount, useCount); err != nil {
			return err
		}
		for _, line := range lines {
			if _, err := fmt.Fprintln(output, line); err != nil {
				return err
			}
		}
	}
	return nil
}

// NameReferencesCSVWrite writes the header and one RFC 4180 row per
// reference.
func NameReferencesCSVWrite(output io.Writer, references []NameReference) error {
	writer := csv.NewWriter(output)
	writer.UseCRLF = true
	if err := writer.Write(NameReferenceHeader); err != nil {
		return err
	}
	for _, reference := range references {
		record := []string{string(reference.Repository), string(reference.Language), string(reference.File), strconv.Itoa(reference.Line), strconv.Itoa(reference.Column), string(reference.DeclaredName), string(reference.Role), string(reference.Kind), string(reference.Parent), string(reference.Enclosing), string(YesNo(reference.TestFile))}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
