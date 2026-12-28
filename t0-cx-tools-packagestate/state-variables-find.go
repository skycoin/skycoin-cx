package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// StateVariablesFind returns path|name of every package variable below root
// that holds state, in the packages of the core, the runtime and the
// libraries. A variable
// holds state when it has no initial value, when its initial value is made to
// be changed, or when any package assigns it, a part of it or its address.
func StateVariablesFind(root string) ([]string, error) {
	declared := map[string]string{} // directory|name to the file
	written := map[string]bool{}    // directory|name
	files := token.NewFileSet()
	err := filepath.WalkDir(root, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if directoryName := entry.Name(); directoryName == "vendor" || directoryName == "testdata" || len(directoryName) > 1 && directoryName[0] == '.' {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(files, filePath, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		fileWritesFind(file, path.Dir(relative), written)
		if directory := path.Dir(relative); directoryCheckNeeded(directory) {
			fileVariablesFind(file, relative, declared, written)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var variables []string
	for key, filePath := range declared {
		if written[key] {
			variables = append(variables, filePath+key[strings.LastIndex(key, "|"):])
		}
	}
	slices.Sort(variables)
	return variables, nil
}

// fileVariablesFind adds the package variables of file to declared, and to
// written those that have no value or one that is made to be changed.
func fileVariablesFind(file *ast.File, filePath string, declared map[string]string, written map[string]bool) {
	for _, declaration := range file.Decls {
		general, found := declaration.(*ast.GenDecl)
		if !found || general.Tok != token.VAR {
			continue
		}
		for _, spec := range general.Specs {
			values := spec.(*ast.ValueSpec)
			for index, identifierNode := range values.Names {
				if identifierNode.Name == "_" {
					continue
				}
				key := path.Dir(filePath) + "|" + identifierNode.Name
				declared[key] = filePath
				if len(values.Values) == 0 || index < len(values.Values) && valueChangeable(values.Values[index]) {
					written[key] = true
				}
			}
		}
	}
}

// valueChangeable reports whether an initial value is a pointer, an empty map,
// a channel or a lock.
func valueChangeable(initialValue ast.Expr) bool {
	switch expression := initialValue.(type) {
	case *ast.UnaryExpr:
		return expression.Op == token.AND
	case *ast.CallExpr:
		identifierNode, found := expression.Fun.(*ast.Ident)
		return found && (identifierNode.Name == "make" || identifierNode.Name == "new")
	case *ast.CompositeLit:
		if selector, found := expression.Type.(*ast.SelectorExpr); found {
			packageName, _ := selector.X.(*ast.Ident)
			return packageName != nil && (packageName.Name == "sync" || packageName.Name == "atomic")
		}
		_, mapFound := expression.Type.(*ast.MapType)
		return mapFound && len(expression.Elts) == 0
	}
	return false
}

// fileWritesFind adds to written every package variable that file assigns,
// counts up or takes the address of. directory is the package of file.
func fileWritesFind(file *ast.File, directory string, written map[string]bool) {
	imports := map[string]string{}
	for _, spec := range file.Imports {
		importPath := strings.Trim(spec.Path.Value, `"`)
		target, found := strings.CutPrefix(importPath, "github.com/skycoin/skycoin-cx/")
		if !found {
			continue
		}
		importName := target[strings.LastIndexAny(target, "-/")+1:]
		if spec.Name != nil {
			importName = spec.Name.Name
		}
		imports[importName] = target
	}
	for _, declaration := range file.Decls {
		function, found := declaration.(*ast.FuncDecl)
		if !found || function.Body == nil {
			continue
		}
		locals := functionLocalsFind(function)
		writeAdd := func(target ast.Expr) {
			key, found := variableOf(target, imports, directory)
			if found && !locals[key[strings.LastIndex(key, "|")+1:]] || found && !strings.HasPrefix(key, directory+"|") {
				written[key] = true
			}
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				if node.Tok != token.DEFINE {
					for _, target := range node.Lhs {
						writeAdd(target)
					}
				}
			case *ast.IncDecStmt:
				writeAdd(node.X)
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					writeAdd(node.X)
				}
			}
			return true
		})
	}
}

// functionLocalsFind returns every name function declares, so that a local
// with the name of a package variable is not taken for it.
func functionLocalsFind(function *ast.FuncDecl) map[string]bool {
	locals := map[string]bool{}
	fieldsAdd := func(fields *ast.FieldList) {
		if fields != nil {
			for _, field := range fields.List {
				for _, identifierNode := range field.Names {
					locals[identifierNode.Name] = true
				}
			}
		}
	}
	fieldsAdd(function.Recv)
	ast.Inspect(function, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncType:
			fieldsAdd(node.Params)
			fieldsAdd(node.Results)
		case *ast.AssignStmt:
			if node.Tok == token.DEFINE {
				for _, target := range node.Lhs {
					if identifierNode, found := target.(*ast.Ident); found {
						locals[identifierNode.Name] = true
					}
				}
			}
		case *ast.RangeStmt:
			for _, target := range []ast.Expr{node.Key, node.Value} {
				if identifierNode, found := target.(*ast.Ident); found && node.Tok == token.DEFINE {
					locals[identifierNode.Name] = true
				}
			}
		case *ast.ValueSpec:
			for _, identifierNode := range node.Names {
				locals[identifierNode.Name] = true
			}
		}
		return true
	})
	return locals
}

// variableOf returns directory|name of the variable at the root of target,
// such as table in table[1].field.
func variableOf(target ast.Expr, imports map[string]string, directory string) (string, bool) {
	for {
		switch expression := target.(type) {
		case *ast.Ident:
			return directory + "|" + expression.Name, true
		case *ast.SelectorExpr:
			if packageName, found := expression.X.(*ast.Ident); found && imports[packageName.Name] != "" {
				return imports[packageName.Name] + "|" + expression.Sel.Name, true
			}
			target = expression.X
		case *ast.IndexExpr:
			target = expression.X
		case *ast.StarExpr:
			target = expression.X
		case *ast.ParenExpr:
			target = expression.X
		default:
			return "", false
		}
	}
}

// directoryCheckNeeded reports whether directory is a package of the core, the
// runtime, the host or a library, whose code runs as part of a run.
func directoryCheckNeeded(directory string) bool {
	return strings.Contains(directory, "-cx-core-") || strings.Contains(directory, "-cx-runtime-") || strings.Contains(directory, "-cx-library-") || strings.Contains(directory, "-cx-host-")
}
