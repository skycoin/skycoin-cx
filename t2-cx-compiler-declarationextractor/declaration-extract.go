package declarationextractor

import (
	"fmt"
	"path/filepath"

	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader" // thin: only File; no depth gain
)

func ReDeclarationCheck(Import []ImportDeclaration, Glbl []GlobalDeclaration, Enum []EnumDeclaration, TypeDef []TypeDefinitionDeclaration, Strct []StructDeclaration, Func []FuncDeclaration) error {

	// Checks for the first declaration redeclared
	// in the order:
	// Import -> Global -> Enum -> Type Definition -> Struct -> Func

	for i := 0; i < len(Import); i++ {
		for j := i + 1; j < len(Import); j++ {
			if Import[i].ImportName == Import[j].ImportName && Import[i].PackageName == Import[j].PackageName && Import[i].FileName == Import[j].FileName {
				return fmt.Errorf("%v:%v: redeclaration error: import: %v", filepath.Base(string(Import[j].FileName)), Import[j].LineSourceIndex, Import[i].ImportName)
			}
		}
	}

	for i := 0; i < len(Glbl); i++ {
		for j := i + 1; j < len(Glbl); j++ {
			if Glbl[i].GlobalVariableName == Glbl[j].GlobalVariableName && Glbl[i].PackageName == Glbl[j].PackageName {
				return fmt.Errorf("%v:%v: redeclaration error: global: %v", filepath.Base(string(Glbl[j].FileName)), Glbl[j].LineSourceIndex, Glbl[i].GlobalVariableName)
			}
		}
	}

	for i := 0; i < len(Enum); i++ {
		for j := i + 1; j < len(Enum); j++ {
			if Enum[i].EnumName == Enum[j].EnumName && Enum[i].PackageName == Enum[j].PackageName {
				return fmt.Errorf("%v:%v: redeclaration error: enum: %v", filepath.Base(string(Enum[j].FileName)), Enum[j].LineSourceIndex, Enum[i].EnumName)
			}
		}
	}

	for i := 0; i < len(TypeDef); i++ {
		for j := i + 1; j < len(TypeDef); j++ {
			if TypeDef[i].TypeDefinitionName == TypeDef[j].TypeDefinitionName && TypeDef[i].PackageName == TypeDef[j].PackageName {
				return fmt.Errorf("%v:%v: redeclaration error: type definition: %v", filepath.Base(string(TypeDef[j].FileName)), TypeDef[j].LineSourceIndex, TypeDef[i].TypeDefinitionName)
			}
		}
	}

	for i := 0; i < len(Strct); i++ {

		StructFields := Strct[i].StructFields
		for m := 0; m < len(StructFields); m++ {
			for n := m + 1; n < len(StructFields); n++ {
				if StructFields[m].StructFieldName == StructFields[n].StructFieldName {
					return fmt.Errorf("%v:%v: redeclaration error: struct field: %v", filepath.Base(string(Strct[i].FileName)), StructFields[n].LineSourceIndex, StructFields[n].StructFieldName)
				}
			}
		}

		for j := i + 1; j < len(Strct); j++ {
			if Strct[i].StructName == Strct[j].StructName && Strct[i].PackageName == Strct[j].PackageName {
				return fmt.Errorf("%v:%v: redeclaration error: struct: %v", filepath.Base(string(Strct[j].FileName)), Strct[j].LineSourceIndex, Strct[i].StructName)
			}
		}
	}

	for i := 0; i < len(Func); i++ {
		for j := i + 1; j < len(Func); j++ {
			if Func[i].FuncName == Func[j].FuncName && Func[i].PackageName == Func[j].PackageName {
				return fmt.Errorf("%v:%v: redeclaration error: func: %v", filepath.Base(string(Func[j].FileName)), Func[j].LineSourceIndex, Func[i].FuncName)
			}
		}
	}

	return nil
}

// DeclarationsGet returns the source text of each declaration, as slices of
// source, which they share.
func DeclarationsGet(source []byte, Glbls []GlobalDeclaration, Enums []EnumDeclaration, TypeDefs []TypeDefinitionDeclaration, Strcts []StructDeclaration, Funcs []FuncDeclaration) [][]byte {

	var declarations [][]byte

	for _, glbl := range Glbls {
		declarations = append(declarations, source[glbl.StartOffset:glbl.StartOffset+glbl.SizeBytes])
	}

	for _, enum := range Enums {
		declarations = append(declarations, source[enum.StartOffset:enum.StartOffset+enum.SizeBytes])
	}

	for _, typeDef := range TypeDefs {
		declarations = append(declarations, source[typeDef.StartOffset:typeDef.StartOffset+typeDef.SizeBytes])
	}

	for _, strct := range Strcts {
		declarations = append(declarations, source[strct.StartOffset:strct.StartOffset+strct.SizeBytes])
	}

	for _, fun := range Funcs {
		declarations = append(declarations, source[fun.StartOffset:fun.StartOffset+fun.SizeBytes])
	}

	return declarations
}

// AllDeclarationsExtract returns the declarations of every file in the order
// of source, and the first error in that order. A file with an error still
// gives the declarations that could be read.
func AllDeclarationsExtract(source []*packageloader.File) ([]ImportDeclaration, []GlobalDeclaration, []EnumDeclaration, []TypeDefinitionDeclaration, []StructDeclaration, []FuncDeclaration, error) {
	var Imports []ImportDeclaration
	var Globals []GlobalDeclaration
	var Enums []EnumDeclaration
	var TypeDefinitions []TypeDefinitionDeclaration
	var Structs []StructDeclaration
	var Funcs []FuncDeclaration
	var firstError error

	for _, currentFile := range source {
		sourceFileName := currentFile.FileName
		replaceComments := ReplaceCommentsWithWhitespaces(currentFile.Content)
		replaceStringContents, err := ReplaceStringContentsWithWhitespaces(replaceComments)
		if err != nil {
			if firstError == nil {
				firstError = fmt.Errorf("%v:%v", filepath.Base(string(sourceFileName)), err)
			}
			continue
		}

		imports, importError := ImportsExtract(replaceComments, sourceFileName)
		if importError == nil {
			Imports = append(Imports, imports...)
		}
		globals, globalError := GlobalsExtract(replaceStringContents, sourceFileName)
		if globalError == nil {
			Globals = append(Globals, globals...)
		}
		enums, enumError := EnumsExtract(replaceStringContents, sourceFileName)
		if enumError == nil {
			Enums = append(Enums, enums...)
		}
		typeDefinitions, typeDefinitionError := TypeDefinitionsExtract(replaceStringContents, sourceFileName)
		if typeDefinitionError == nil {
			TypeDefinitions = append(TypeDefinitions, typeDefinitions...)
		}
		structs, structError := StructsExtract(replaceStringContents, sourceFileName)
		if structError == nil {
			Structs = append(Structs, structs...)
		}
		funcs, funcError := FuncsExtract(replaceStringContents, sourceFileName)
		if funcError == nil {
			Funcs = append(Funcs, funcs...)
		}

		for _, extractError := range []error{importError, globalError, enumError, typeDefinitionError, structError, funcError} {
			if firstError == nil {
				firstError = extractError
			}
		}
	}

	if firstError == nil {
		firstError = ReDeclarationCheck(Imports, Globals, Enums, TypeDefinitions, Structs, Funcs)
	}
	return Imports, Globals, Enums, TypeDefinitions, Structs, Funcs, firstError
}
