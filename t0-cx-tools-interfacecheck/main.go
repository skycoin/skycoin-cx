// Command ifacecheck prints one line per interface that embeds another
// interface, as "<file> <interface> <embedded>". check-ifaces.sh compares the
// output with iface-allowlist.txt.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// EmbeddingLineText is one output line, "<file> <interface> <embedded>".
type EmbeddingLineText string

// EmbeddingOwnerName is the name of the interface type that embeds, or
// anonymous for an interface literal.
type EmbeddingOwnerName string

// SourceFilePathText is the slash separated path of a Go file from the
// repository root.
type SourceFilePathText string

// PredeclaredTypeName is the name of a predeclared Go type, such as int.
type PredeclaredTypeName string

const embeddingOwnerAnonymous EmbeddingOwnerName = "anonymous"

func main() {
	var out []EmbeddingLineText
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (p == "vendor" || p == ".git" || p == ".claude") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		lines, err := embeds(SourceFilePathText(filepath.ToSlash(p)), src)
		out = append(out, lines...)
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	slices.Sort(out)
	for _, l := range out {
		fmt.Println(l)
	}
}

// embeds lists the embedded interfaces of every interface type in src. Type
// set terms such as ~int or int | string are not interfaces and are skipped.
func embeds(fileName SourceFilePathText, src []byte) ([]EmbeddingLineText, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, string(fileName), src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []EmbeddingLineText
	owner := embeddingOwnerAnonymous
	ast.Inspect(f, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.TypeSpec:
			owner = EmbeddingOwnerName(t.Name.Name)
		case *ast.FuncDecl:
			owner = embeddingOwnerAnonymous
		case *ast.InterfaceType:
			for _, m := range t.Methods.List {
				if len(m.Names) > 0 || !named(m.Type) {
					continue
				}
				var b strings.Builder
				printer.Fprint(&b, fset, m.Type)
				out = append(out, EmbeddingLineText(string(fileName)+" "+string(owner)+" "+b.String()))
			}
		}
		return true
	})
	return out, nil
}

func named(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.Ident:
		return !basic[PredeclaredTypeName(t.Name)]
	case *ast.SelectorExpr, *ast.InterfaceType:
		return true
	case *ast.IndexExpr:
		return named(t.X)
	case *ast.IndexListExpr:
		return named(t.X)
	}
	return false
}

var basic = map[PredeclaredTypeName]bool{
	"bool": true, "byte": true, "rune": true, "string": true, "uintptr": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true, "complex64": true, "complex128": true,
}
