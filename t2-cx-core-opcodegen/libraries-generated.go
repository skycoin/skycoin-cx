package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// librariesGenerated is everything opcodegen derives from
// constants.LibraryFunctionDefinitionTable.
type librariesGenerated struct {
	parameters        []opcodetable.OpcodeParameter
	signatures        [opcodetable.LibraryCount]map[int]opcodetable.LibraryFunctionSignature
	functionCodeCount int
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
