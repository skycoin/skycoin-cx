package ir

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestFunctionalOpcodeNameTable fails when OpcodeNameTable is not the Opcode constants
// of image-layout.go in order.
func TestFunctionalOpcodeNameTable(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "image-layout.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.CONST {
			continue
		}
		for _, spec := range general.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				if name.Name == "OpcodeInvalid" {
					names = names[:0]
				}
				names = append(names, name.Name)
			}
		}
		if len(names) > 0 && names[0] == "OpcodeInvalid" {
			break
		}
	}
	if len(names) != int(OpcodeCount)+1 {
		t.Fatalf("image-layout.go has %d opcode constants, OpcodeCount is %d", len(names)-1, OpcodeCount)
	}
	for op, name := range OpcodeNameTable {
		if want := OpcodeName(strings.TrimPrefix(names[op], "Opcode")); name != want {
			t.Errorf("OpcodeNameTable[%d] is %q, image-layout.go names it %q", op, name, want)
		}
	}
}

// TestFunctionalImageFileMagicBytes keeps the magic of the image file format, see
// docs/Microcontrollers.md.
func TestFunctionalImageFileMagicBytes(t *testing.T) {
	if string(imageFileMagicBytes[:]) != "CXIMAGE\x00" {
		t.Errorf("imageFileMagicBytes is %q, want CXIMAGE and a zero byte", imageFileMagicBytes[:])
	}
}
