package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// libraryDispatch is the switch file of one system library, in the package
// of its handlers and under that package's build tag.
type libraryDispatch struct {
	library  int
	path     generatedFilePathText
	pkg      goPackageName
	function goFunctionName
	tag      goBuildTagText
}

var libraryDispatches = []libraryDispatch{
	{opcodetable.LibraryCodeOsproc, "t5-cx-library-fileopcodes/library-osproc-dispatch_gen.go", "fileopcodes", "LibraryOsprocDispatch", "!nocxos"},
	{opcodetable.LibraryCodeCxshell, "t5-cx-library-cxshellopcodes/library-cxshell-dispatch_gen.go", "cxshellopcodes", "LibraryCxshellDispatch", ""},
}

// librariesGenerated is everything opcodegen derives from
// constants.LibraryFunctionDefinitionTable.
type librariesGenerated struct {
	parameters        []opcodetable.OpcodeParameter
	signatures        [opcodetable.LibraryCount]map[int]opcodetable.LibraryFunctionSignature
	functionCodeCount int
}

// librariesGenerate checks the library definition table against the
// lifecycle table and derives the signature tables.
func librariesGenerate() (*librariesGenerated, error) {
	gen := &librariesGenerated{}
	codes := typeCodes()
	packages := map[int]goPackageName{}
	for _, dispatch := range libraryDispatches {
		packages[dispatch.library] = dispatch.pkg
	}
	previous := [2]int{}
	for _, row := range opcodetable.LibraryFunctionDefinitionTable {
		live, found := opcodetable.LibraryFunctionLiveByCode(row.LibraryCode, row.FunctionCode)
		if !found || live.BuiltinName != row.BuiltinName {
			return nil, fmt.Errorf("library definition %d %d %q is not a live row of LibraryFunctionLifecycleTable", row.LibraryCode, row.FunctionCode, row.BuiltinName)
		}
		if order := [2]int{row.LibraryCode, row.FunctionCode}; order[0] < previous[0] || (order[0] == previous[0] && order[1] <= previous[1]) {
			return nil, fmt.Errorf("library definition %q is out of library and number order", row.BuiltinName)
		} else {
			previous = order
		}
		pkg, function, ok := goFunctionSplit(row.GoFunction)
		if !ok || pkg != packages[row.LibraryCode] || function == "" || function[0] < 'A' || function[0] > 'Z' {
			return nil, fmt.Errorf("library definition %q: handler %q is not an exported function of package %s", row.BuiltinName, row.GoFunction, packages[row.LibraryCode])
		}
		signature := opcodetable.LibraryFunctionSignature{
			LibraryFunctionSignatureDefined:        true,
			LibraryFunctionSignatureParameterFirst: uint16(len(gen.parameters)),
		}
		inputs, err := gen.parametersParse(codes, row.Inputs)
		if err != nil {
			return nil, fmt.Errorf("library definition %q inputs: %w", row.BuiltinName, err)
		}
		outputs, err := gen.parametersParse(codes, row.Outputs)
		if err != nil {
			return nil, fmt.Errorf("library definition %q outputs: %w", row.BuiltinName, err)
		}
		signature.LibraryFunctionSignatureInputCount = uint8(inputs)
		signature.LibraryFunctionSignatureOutputCount = uint8(outputs)
		if gen.signatures[row.LibraryCode] == nil {
			gen.signatures[row.LibraryCode] = map[int]opcodetable.LibraryFunctionSignature{}
		}
		gen.signatures[row.LibraryCode][row.FunctionCode] = signature
		gen.functionCodeCount = max(gen.functionCodeCount, row.FunctionCode+1)
	}
	for _, row := range opcodetable.LibraryFunctionLifecycleTable {
		if row.VersionDeprecated != 0 {
			continue
		}
		if _, defined := gen.signatures[row.LibraryCode][row.FunctionCode]; !defined {
			return nil, fmt.Errorf("live library function %d %d %q has no definition row", row.LibraryCode, row.FunctionCode, row.BuiltinName)
		}
	}
	return gen, nil
}

// parametersParse appends the atomic and slice parameters spelled in text
// and returns their count. A library function takes no struct.
func (gen *librariesGenerated) parametersParse(codes map[valuetypes.CXTypeName]valuetypes.Code, text opcodetable.DefinitionParameterTypesText) (int, error) {
	typeNames := parameterTypeNames(text)
	for _, typeName := range typeNames {
		parameter := opcodetable.OpcodeParameter{OpcodeParameterForm: opcodetable.OpcodeParameterFormAtomic}
		if element, ok := strings.CutPrefix(string(typeName), "[]"); ok {
			parameter.OpcodeParameterForm = opcodetable.OpcodeParameterFormSlice
			typeName = valuetypes.CXTypeName(element)
		}
		code, known := codes[typeName]
		if !known {
			return 0, fmt.Errorf("unknown type %q", typeName)
		}
		parameter.OpcodeParameterType = code
		gen.parameters = append(gen.parameters, parameter)
	}
	return len(typeNames), nil
}

var libraryConstants = map[int]goConstantName{
	opcodetable.LibraryCodeFile:      "LibraryCodeFile",
	opcodetable.LibraryCodeNet:       "LibraryCodeNet",
	opcodetable.LibraryCodeOsproc:    "LibraryCodeOsproc",
	opcodetable.LibraryCodeCipher:    "LibraryCodeCipher",
	opcodetable.LibraryCodeTerminal:  "LibraryCodeTerminal",
	opcodetable.LibraryCodeReflect:   "LibraryCodeReflect",
	opcodetable.LibraryCodeSerialize: "LibraryCodeSerialize",
	opcodetable.LibraryCodeMeta:      "LibraryCodeMeta",
	opcodetable.LibraryCodeCxir:      "LibraryCodeCxir",
	opcodetable.LibraryCodeCompiler:  "LibraryCodeCompiler",
	opcodetable.LibraryCodeCxshell:   "LibraryCodeCxshell",
}

const librariesHeader goSourceText = "// Code generated by t2-cx-core-opcodegen from LibraryFunctionDefinitionTable. DO NOT EDIT.\n\n"

func (gen *librariesGenerated) signaturesFile() []byte {
	var b bytes.Buffer
	b.WriteString(string(librariesHeader))
	b.WriteString("package opcodetable\n\nimport (\n\t\"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes\" // thin: only Code constants; core types, keep\n)\n\n")
	fmt.Fprintf(&b, "// LibraryFunctionTableSize is one past the highest live function number of any library.\nconst LibraryFunctionTableSize = %d\n\n", gen.functionCodeCount)
	b.WriteString("// LibraryParameterTable holds the parameters of every library function signature. Read only.\nvar LibraryParameterTable = [...]OpcodeParameter{\n")
	for _, parameter := range gen.parameters {
		fmt.Fprintf(&b, "\t{%s, %s, 0},\n", parameterForms[parameter.OpcodeParameterForm], typeConstant(parameter.OpcodeParameterType))
	}
	b.WriteString("}\n\n// LibraryFunctionSignatureTable is the signature of each library function by\n// library and then number. Read only.\n")
	b.WriteString("var LibraryFunctionSignatureTable = [LibraryCount][LibraryFunctionTableSize]LibraryFunctionSignature{\n")
	for library := 1; library < opcodetable.LibraryCount; library++ {
		signatures := gen.signatures[library]
		if len(signatures) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t%s: {\n", libraryConstants[library])
		for functionCode := 1; functionCode < gen.functionCodeCount; functionCode++ {
			signature, found := signatures[functionCode]
			if !found {
				continue
			}
			fmt.Fprintf(&b, "\t\t%d: {true, %d, %d, %d},\n", functionCode, signature.LibraryFunctionSignatureParameterFirst, signature.LibraryFunctionSignatureInputCount, signature.LibraryFunctionSignatureOutputCount)
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")
	return b.Bytes()
}

const libraryDispatchParameters goSourceText = "(prgrm *ast.CXProgram, function int, inputs []ast.CXValue, outputs []ast.CXValue) bool"

// dispatchFiles returns the switch file of each library, the switch of the
// old loop.
func (gen *librariesGenerated) dispatchFiles() map[generatedFilePathText][]byte {
	files := map[generatedFilePathText][]byte{}
	for _, dispatch := range libraryDispatches {
		var b bytes.Buffer
		if dispatch.tag != "" {
			fmt.Fprintf(&b, "//go:build %s\n\n", dispatch.tag)
		}
		fmt.Fprintf(&b, "%spackage %s\n\nimport (\n%s)\n\n", librariesHeader, dispatch.pkg, astImport)
		libraryName := opcodetable.LibraryNameOf(dispatch.library)
		fmt.Fprintf(&b, "// %s runs function of the %s library on its\n// operands, the handler of its row of\n// opcodetable.LibraryFunctionDefinitionTable, and reports false for a number\n// without one (decision D96).\n", dispatch.function, libraryName)
		fmt.Fprintf(&b, "func %s%s {\n\tswitch function {\n", dispatch.function, libraryDispatchParameters)
		for _, row := range opcodetable.LibraryFunctionDefinitionTable {
			if row.LibraryCode == dispatch.library {
				_, goFunction, _ := goFunctionSplit(row.GoFunction)
				fmt.Fprintf(&b, "\tcase %d:\n\t\t%s(prgrm, inputs, outputs)\n", row.FunctionCode, goFunction)
			}
		}
		b.WriteString("\tdefault:\n\t\treturn false\n\t}\n\treturn true\n}\n")
		files[dispatch.path] = b.Bytes()
	}
	return files
}
