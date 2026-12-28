// VIOLATION HOST-061: C, the order of the result and the first error depend on which goroutine ends first, needs
// one pass in source order.

package declarationextractor

import (
	"fmt"
	"path/filepath"
	"sync"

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

func AllDeclarationsExtract(source []*packageloader.File) ([]ImportDeclaration, []GlobalDeclaration, []EnumDeclaration, []TypeDefinitionDeclaration, []StructDeclaration, []FuncDeclaration, error) {

	//Variable declarations
	var Imports []ImportDeclaration
	var Globals []GlobalDeclaration
	var Enums []EnumDeclaration
	var TypeDefinitions []TypeDefinitionDeclaration
	var Structs []StructDeclaration
	var Funcs []FuncDeclaration

	//Channel declarations
	importChannel := make(chan []ImportDeclaration, len(source))
	globalChannel := make(chan []GlobalDeclaration, len(source))
	enumChannel := make(chan []EnumDeclaration, len(source))
	typeDefinitionChannel := make(chan []TypeDefinitionDeclaration, len(source))
	structChannel := make(chan []StructDeclaration, len(source))
	funcChannel := make(chan []FuncDeclaration, len(source))
	// Each file sends at most one error from each of its six extractors.
	errorChannel := make(chan error, 6*len(source))

	var wg sync.WaitGroup

	// concurrent extractions start
	for _, currentFile := range source {

		wg.Add(1)

		go func(currentFile *packageloader.File, globalChannel chan<- []GlobalDeclaration, enumChannel chan<- []EnumDeclaration, typeDefinition chan<- []TypeDefinitionDeclaration, structChannel chan<- []StructDeclaration, funcChannel chan<- []FuncDeclaration, errorChannel chan<- error, wg *sync.WaitGroup) {

			defer wg.Done()

			srcBytes := currentFile.Content

			sourceFileName := currentFile.FileName
			replaceComments := ReplaceCommentsWithWhitespaces(srcBytes)
			replaceStringContents, err := ReplaceStringContentsWithWhitespaces(replaceComments)
			if err != nil {
				errorChannel <- fmt.Errorf("%v:%v", filepath.Base(string(sourceFileName)), err)
				return
			}

			wg.Add(6)

			go func(importChannel chan<- []ImportDeclaration, replaceComments []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				imports, err := ImportsExtract(replaceComments, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				importChannel <- imports

			}(importChannel, replaceComments, sourceFileName, wg)

			go func(globalChannel chan<- []GlobalDeclaration, replaceStringContents []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				globals, err := GlobalsExtract(replaceStringContents, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				globalChannel <- globals

			}(globalChannel, replaceStringContents, sourceFileName, wg)

			go func(enumChannel chan<- []EnumDeclaration, replaceStringContents []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				enums, err := EnumsExtract(replaceStringContents, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				enumChannel <- enums

			}(enumChannel, replaceStringContents, sourceFileName, wg)

			go func(typeDefinitionChannel chan<- []TypeDefinitionDeclaration, replaceStringContents []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				typeDefinitions, err := TypeDefinitionsExtract(replaceStringContents, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				typeDefinitionChannel <- typeDefinitions

			}(typeDefinitionChannel, replaceStringContents, sourceFileName, wg)

			go func(structChannel chan<- []StructDeclaration, replaceStringContents []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				structs, err := StructsExtract(replaceStringContents, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				structChannel <- structs

			}(structChannel, replaceStringContents, sourceFileName, wg)

			go func(funcChannel chan<- []FuncDeclaration, replaceStringContents []byte, sourceFileName packageloader.SourceFileName, wg *sync.WaitGroup) {

				defer wg.Done()

				funcs, err := FuncsExtract(replaceStringContents, sourceFileName)

				if err != nil {
					errorChannel <- err
					return
				}

				funcChannel <- funcs

			}(funcChannel, replaceStringContents, sourceFileName, wg)

		}(currentFile, globalChannel, enumChannel, typeDefinitionChannel, structChannel, funcChannel, errorChannel, &wg)
	}

	wg.Wait()

	// Close all channels for reading
	close(importChannel)
	close(globalChannel)
	close(enumChannel)
	close(typeDefinitionChannel)
	close(structChannel)
	close(funcChannel)
	close(errorChannel)

	//Read from channels concurrently
	wg.Add(6)

	go func() {

		for imprt := range importChannel {
			Imports = append(Imports, imprt...)
		}

		wg.Done()

	}()

	go func() {

		for global := range globalChannel {
			Globals = append(Globals, global...)
		}

		wg.Done()

	}()

	go func() {

		for enum := range enumChannel {
			Enums = append(Enums, enum...)
		}

		wg.Done()
	}()

	go func() {

		for typeDef := range typeDefinitionChannel {
			TypeDefinitions = append(TypeDefinitions, typeDef...)
		}

		wg.Done()

	}()

	go func() {

		for strct := range structChannel {
			Structs = append(Structs, strct...)
		}

		wg.Done()

	}()

	go func() {

		for fun := range funcChannel {
			Funcs = append(Funcs, fun...)
		}

		wg.Done()

	}()

	wg.Wait()

	// there's an error, return values with first error
	if err := <-errorChannel; err != nil {
		return Imports, Globals, Enums, TypeDefinitions, Structs, Funcs, err
	}

	reDeclarationCheck := ReDeclarationCheck(Imports, Globals, Enums, TypeDefinitions, Structs, Funcs)

	// there's declaration redeclared return values with error
	if reDeclarationCheck != nil {
		return Imports, Globals, Enums, TypeDefinitions, Structs, Funcs, reDeclarationCheck
	}

	return Imports, Globals, Enums, TypeDefinitions, Structs, Funcs, nil
}
