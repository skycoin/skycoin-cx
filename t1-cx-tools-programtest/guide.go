package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
)

// guideFenceText is the line that opens a CX block of LanguageGuide.md.
type guideFenceText string

// The fences of the CX blocks the snippet tests compile.
const (
	guideFenceCompile      guideFenceText = "```cx"
	guideFenceCompileError guideFenceText = "```cx compile-error"
)

// runGuideSnippetTests compiles each ```cx block of LanguageGuide.md that has a func main with cx -ast.
// A block fenced ```cx compile-error must fail to compile instead.
func runGuideSnippetTests(t *testrunner.TestRunner, workingDir testrunner.DirectoryPathText) {
	guide, err := os.ReadFile(filepath.Join(string(workingDir), "..", "LanguageGuide.md"))
	if err != nil {
		fmt.Printf("guide snippets: %v\n", err)
		t.TestCount++
		return
	}

	snippetDir, err := os.MkdirTemp(string(workingDir), "guide-snippets-")
	if err != nil {
		fmt.Printf("guide snippets: %v\n", err)
		t.TestCount++
		return
	}
	defer os.RemoveAll(snippetDir)

	var block []string
	var fence guideFenceText
	var startLine int
	for index, line := range strings.Split(string(guide), "\n") {
		line = strings.TrimRight(line, "\r")
		if fence == "" {
			if fenceLine := guideFenceText(line); fenceLine == guideFenceCompile || fenceLine == guideFenceCompileError {
				fence = fenceLine
				startLine = index + 2
				block = block[:0]
			}
			continue
		}
		if line != "```" {
			block = append(block, line)
			continue
		}

		source := strings.Join(block, "\n") + "\n"
		expectedCode := valuetypes.CXSuccess
		if fence == guideFenceCompileError {
			expectedCode = valuetypes.CXCompilationError
		}
		fence = ""
		if !strings.Contains(source, "func main") {
			continue
		}

		snippetFileName := fmt.Sprintf("guide-L%04d.cx", startLine)
		if err := os.WriteFile(filepath.Join(snippetDir, snippetFileName), []byte(source), 0o644); err != nil {
			fmt.Printf("guide snippets: %v\n", err)
			t.TestCount++
			continue
		}
		path := filepath.Base(snippetDir) + "/" + snippetFileName
		t.Run(testrunner.CommandLineText("-ast "+path), expectedCode, testrunner.TestDescriptionText(fmt.Sprintf("LanguageGuide.md line %d", startLine)))
	}
}
