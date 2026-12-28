package typechecker

import (
	"bytes"
	"regexp"

	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-compiler-declarationextractor"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// Parse Function Headers
// - takes in funcs from cx/cmd/declaration_extractor
// - adds func headers to AST
func FuncHeadersParse(files []*packageloader.File, funcs []declarationextractor.FuncDeclaration) error {
	prgrm := astbuild.AST

	for _, fun := range funcs {

		// Get Package
		pkgNameGid := astbuild.AST.CXProgramNameIntern(ast.CXNameText(fun.PackageName))
		pkg, err := astbuild.AST.PackageGet(pkgNameGid)

		// If package not in AST
		if err != nil || pkg == nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAlloc(), phase 4 #361.
			// Now a constructor call, site S1505.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAlloc(), phase 4 #361.
			// Now an arena insert, site S1506.
			pkgIdx := astbuild.AST.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageGet(gid), phase 5 #362.
			// Now an arena getter, site S1507.
			newPkg, err := astbuild.AST.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg
		}

		astbuild.AST.SelectPackage(pkgNameGid)

		source, err := SourceBytesGet(files, fun.FileName)
		if err != nil {
			return err
		}

		funcDeclarationLine := source[fun.StartOffset : fun.StartOffset+fun.SizeBytes]

		reFuncMethod := regexp.MustCompile(`func\s*\(\s*(.+)\s*\)\s*\S+\s*\(([\s\w,]*)\)(?:\s*\(([\s\w,]*)\))*`)
		funcMethod := reFuncMethod.FindSubmatch(funcDeclarationLine)

		if funcMethod != nil {
			receiverArg, err := ParameterDeclarationParse(prgrm, funcMethod[1], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
			if err != nil {
				return err
			}

			// OBJMODEL: state.CXArgumentMng (manager storage) or []CXArgumentGid, phase 4 #326.
			// Now a slice of objects, site S1508.
			fnIdx := astbuild.FunctionHeader(astbuild.AST, ast.CXNameText(fun.FuncName), []*ast.CXArgument{receiverArg}, true, 0, 0)

			var inputs []*ast.CXArgument
			var outputs []*ast.CXArgument

			if funcMethod[2] != nil && len(funcMethod[2]) != 0 {
				inputs, err = FuncParametersParse(prgrm, funcMethod[2], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			if funcMethod[3] != nil && len(funcMethod[3]) != 0 {
				outputs, err = FuncParametersParse(prgrm, funcMethod[3], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			PreFunctionDeclaration(fnIdx, inputs, outputs)

		} else {

			reFuncRegular := regexp.MustCompile(`func\s*\S+\s*\(([\s\w,]*)\)(?:\s*\(([\s\w,]*)\))*`)
			funcRegular := reFuncRegular.FindSubmatch(funcDeclarationLine)

			fnIdx := astbuild.FunctionHeader(astbuild.AST, ast.CXNameText(fun.FuncName), nil, false, 0, 0)

			var inputs []*ast.CXArgument
			var outputs []*ast.CXArgument

			if funcRegular[1] != nil && len(funcRegular[1]) != 0 {
				inputs, err = FuncParametersParse(prgrm, funcRegular[1], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			if funcRegular[2] != nil && len(funcRegular[2]) != 0 {
				outputs, err = FuncParametersParse(prgrm, funcRegular[2], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			PreFunctionDeclaration(fnIdx, inputs, outputs)
		}

	}
	return nil
}

func FuncParametersParse(prgrm *ast.CXProgram, paramBytes []byte, pkg *ast.CXPackage, fileName ast.SourceFileGid, lineno int) ([]*ast.CXArgument, error) {
	var parameterList []*ast.CXArgument

	tokens := bytes.Split(paramBytes, []byte(","))
	for _, token := range tokens {
		parameter, err := ParameterDeclarationParse(prgrm, token, pkg, fileName, lineno)
		if err != nil {
			return nil, err
		}
		parameterList = append(parameterList, parameter)
	}

	return parameterList, nil
}

func PreFunctionDeclaration(fnIdx ast.CXFunctionGid, inputs []*ast.CXArgument, outputs []*ast.CXArgument) {
	fn := astbuild.AST.CxIrState.CXFunctionMng.CXFunctionGet(fnIdx)
	// adding inputs, outputs
	for _, inp := range inputs {
		fn.InputAdd(astbuild.AST, inp)
	}
	for _, out := range outputs {
		fn.OutputAdd(astbuild.AST, out)
	}
}
