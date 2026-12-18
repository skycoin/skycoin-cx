package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	libraryDirectory    = "t5-cx-library-gostd"
	packageListFileName = "package-list.txt"
	reportFileName      = "binding-report.txt"
	packageListHeader   = `# The Go packages t0-cx-tools-gobindings binds for CX, one per line: the
# import path, then -Name for each function, variable, type or Type.Method it
# must leave out because it reads the host, such as the clock, *Name for each
# type whose pointers cross into CX as object references, such as *Builder,
# and +Name for each type whose values do, such as +Time. Regenerate with
# make generate-gobindings, or add a package with
# go run ./t0-cx-tools-gobindings -root . -add <import path>.
`
)

// packageListEntry is one line of the package list.
type packageListEntry struct {
	EntryImportPath string
	// EntryExcludedNames are the Go names left out, functions, variables,
	// types or Type.Method, without their dash.
	EntryExcludedNames []string
	// EntryReferenceNames are the types bound as object references, with
	// their mark, *Builder for a type used by pointer and +Time for one used
	// by value.
	EntryReferenceNames []string
}

func packageListRead(path string) ([]packageListEntry, error) {
	listText, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []packageListEntry
	for _, listLine := range strings.Split(string(listText), "\n") {
		line, _, _ := strings.Cut(listLine, "#")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		entry := packageListEntry{EntryImportPath: fields[0]}
		for _, field := range fields[1:] {
			if len(field) < 2 {
				return nil, fmt.Errorf("%s: %q is not -Name, *Name or +Name", path, field)
			}
			switch field[0] {
			case '-':
				entry.EntryExcludedNames = append(entry.EntryExcludedNames, field[1:])
			case '*', '+':
				entry.EntryReferenceNames = append(entry.EntryReferenceNames, field)
			default:
				return nil, fmt.Errorf("%s: %q is not -Name, *Name or +Name", path, field)
			}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func packageListWrite(path string, entries []packageListEntry) error {
	var text strings.Builder
	text.WriteString(packageListHeader)
	for _, entry := range entries {
		text.WriteString(entry.EntryImportPath)
		for _, referenceName := range entry.EntryReferenceNames {
			text.WriteString(" " + referenceName)
		}
		for _, functionName := range entry.EntryExcludedNames {
			text.WriteString(" -" + functionName)
		}
		text.WriteString("\n")
	}
	return os.WriteFile(path, []byte(text.String()), 0o644)
}

func packageListed(entries []packageListEntry, importPath string) bool {
	for _, entry := range entries {
		if entry.EntryImportPath == importPath {
			return true
		}
	}
	return false
}

func (entry packageListEntry) excluded(functionName string) bool {
	for _, excludedName := range entry.EntryExcludedNames {
		if excludedName == functionName {
			return true
		}
	}
	return false
}

// referenceForm reports whether typeName is bound as an object reference,
// and whether by pointer.
func (entry packageListEntry) referenceForm(typeName string) (bool, bool) {
	for _, referenceName := range entry.EntryReferenceNames {
		if referenceName[1:] == typeName {
			return true, referenceName[0] == '*'
		}
	}
	return false, false
}
