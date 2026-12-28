package embedding

import (
	"errors"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t6-cx-compiler-parsing"
)

// The caller gives the compiler the files of an imported package, the names
// their errors print, the target and the timers, so none come from the disk.
func TestFunctionalCompileHostPackages(t *testing.T) {
	LibrariesPrepare()
	packageText := "package shape\n\nfunc Side() (side i32) {\n\tside = 4\n}\n"
	stages := 0
	compile := func() (*ast.CXProgram, []string, error) {
		prgrm := ProgramNew()
		prgrm.ProgramLibrariesEnabled = LibrariesDefault()
		prgrm.CxIrState.CxIrStateCompileTarget.CompileTargetOS = "plan9"
		prgrm.CxIrState.CxIrStateCompileHost = ast.CompileHost{
			CompileHostPackageRead: func(_ *ast.CXProgram, importPath syspackages.PackageImportPathText) ([]ast.CompileSource, error) {
				if importPath != "memory/shape" {
					return nil, errors.New("no such package in memory")
				}
				return []ast.CompileSource{{CompileSourcePath: "memory/shape.cx", CompileSourceText: packageText}}, nil
			},
			CompileHostStageBegin: func(ast.CompileStageText) { stages++ },
			CompileHostStageEnd:   func(ast.CompileStageText) { stages-- },
		}
		source := "package main\n\nimport \"memory/shape\"\n\nfunc main() {\n\t#if cx.OS == \"plan9\" {\n\t\ti32.print(shape.Side())\n\t}\n}\n"
		lines, err := ProgramCompile(prgrm, []ast.CXSourceFilePathText{"main.cx"}, []string{source})
		return prgrm, lines, err
	}
	prgrm, lines, err := compile()
	if err != nil {
		t.Fatalf("%v, %q", err, lines)
	}
	if code, printed := embeddingOldLoopRun(t, prgrm); code != 0 || printed != "4\n" {
		t.Errorf("exit %d, printed %q", code, printed)
	}
	if stages != 0 {
		t.Errorf("%d more stages began than ended", stages)
	}
	packageText = "package shape\n\nfunc Side() (side i32) {\n\tside = missing\n}\n"
	if _, lines, err := compile(); err == nil || !strings.HasPrefix(lines[0], "error: memory/shape.cx:4") {
		t.Errorf("%v, %q", err, lines)
	}
}

// The compiler of a caller that gives it nothing reads no file and refuses
// to guess the system of the program.
func TestFunctionalCompileHostMissing(t *testing.T) {
	LibrariesPrepare()
	for source, want := range map[string]string{
		"package main\n\nimport \"shape\"\n\nfunc main() {\n}\n":              "the caller of the compiler reads no packages",
		"package main\n\nfunc main() {\n\t#if cx.OS == \"linux\" {\n\t}\n}\n": "the caller of the compiler gives no cx.OS",
	} {
		prgrm := ProgramNew()
		CompilerStateReset(prgrm)
		prgrm.CxIrState.CxIrStateCompileHost, prgrm.CxIrState.CxIrStateCompileTarget = ast.CompileHost{}, ast.CompileTarget{}
		err := parsing.SourceStringsParseQuiet([]string{source}, []ast.CXSourceFilePathText{"main.cx"})
		if err == nil || !strings.Contains(strings.Join(compileErrorTexts(astbuild.AST), "\n"), want) {
			t.Errorf("%v, %q, want %q", err, compileErrorTexts(astbuild.AST), want)
		}
	}
}
