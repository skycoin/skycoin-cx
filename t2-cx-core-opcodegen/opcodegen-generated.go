package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// generated is everything opcodegen derives from the definition table.
type generated struct {
	parameters []opcodetable.OpcodeParameter
	structs    []opcodetable.OpcodeParameterStruct
	signatures map[int]opcodetable.OpcodeSignature
	operators  map[valuetypes.Code]map[int]int
	nameRows   map[int]int
	names      []opcodetable.NativeName
	codeCount  int
}

// parametersParse appends the parameters spelled in text and returns their
// count. A struct parameter is spelled name:pkg.Struct.
func (gen *generated) parametersParse(codes map[valuetypes.CXTypeName]valuetypes.Code, text opcodetable.DefinitionParameterTypesText) (int, error) {
	typeNames := parameterTypeNames(text)
	for _, typeName := range typeNames {
		parameter := opcodetable.OpcodeParameter{OpcodeParameterForm: opcodetable.OpcodeParameterFormAtomic}
		if parameterName, structName, ok := strings.Cut(string(typeName), ":"); ok {
			pkg, structTypeName, ok := strings.Cut(structName, ".")
			if !ok || parameterName == "" {
				return 0, fmt.Errorf("struct parameter %q is not name:pkg.Struct", typeName)
			}
			parameter = opcodetable.OpcodeParameter{OpcodeParameterForm: opcodetable.OpcodeParameterFormStruct, OpcodeParameterType: valuetypes.STRUCT,
				OpcodeParameterStruct: gen.structIndex(syspackages.PackageName(pkg), opcodetable.CXStructName(structTypeName), opcodetable.CXParameterName(parameterName))}
			gen.parameters = append(gen.parameters, parameter)
			continue
		}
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

// structIndex returns the row of the struct parameter, adding it when new.
func (gen *generated) structIndex(pkg syspackages.PackageName, structName opcodetable.CXStructName, parameterName opcodetable.CXParameterName) uint8 {
	parameter := opcodetable.OpcodeParameterStruct{OpcodeParameterStructPackage: pkg, OpcodeParameterStructType: structName, OpcodeParameterStructName: parameterName}
	for index, known := range gen.structs {
		if known == parameter {
			return uint8(index)
		}
	}
	gen.structs = append(gen.structs, parameter)
	return uint8(len(gen.structs) - 1)
}

// operatorAdd records row as the typed form of its untyped operator.
func (gen *generated) operatorAdd(codes map[valuetypes.CXTypeName]valuetypes.Code, row opcodetable.OpcodeDefinition) error {
	typeName, operatorName, ok := strings.Cut(string(row.Operator), " ")
	code, known := codes[valuetypes.CXTypeName(typeName)]
	operator, found := opcodetable.OpcodeLifecycleLiveByName(opcodetable.CXBuiltinName(operatorName))
	if !ok || !known || !found || operator.Code <= opcodetable.StartOfOperators || operator.Code >= opcodetable.EndOfOperators {
		return fmt.Errorf("definition %q: operator %q is not a type and an untyped operator", row.BuiltinName, row.Operator)
	}
	if gen.operators[code] == nil {
		gen.operators[code] = map[int]int{}
	}
	if other, taken := gen.operators[code][operator.Code]; taken {
		return fmt.Errorf("definition %q: operator %q is also opcode %d", row.BuiltinName, row.Operator, other)
	}
	gen.operators[code][operator.Code] = row.Code
	return nil
}

func (gen *generated) signaturesFile() []byte {
	var b bytes.Buffer
	b.WriteString(string(header))
	b.WriteString("package opcodetable\n\nimport (\n\t\"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes\" // thin: only Code constants; core types, keep\n)\n\n")
	fmt.Fprintf(&b, "// OpcodeSignatureTableSize is one past the highest live opcode number.\nconst OpcodeSignatureTableSize = %d\n\n", gen.codeCount)
	b.WriteString("// OpcodeParameterTable holds the parameters of every opcode signature. Read only.\nvar OpcodeParameterTable = [...]OpcodeParameter{\n")
	for _, parameter := range gen.parameters {
		fmt.Fprintf(&b, "\t{%s, %s, %d},\n", parameterForms[parameter.OpcodeParameterForm], typeConstant(parameter.OpcodeParameterType), parameter.OpcodeParameterStruct)
	}
	b.WriteString("}\n\n// OpcodeParameterStructTable holds the struct types of struct parameters. Read only.\nvar OpcodeParameterStructTable = [...]OpcodeParameterStruct{\n")
	for _, parameter := range gen.structs {
		fmt.Fprintf(&b, "\t{%q, %q, %q},\n", parameter.OpcodeParameterStructPackage, parameter.OpcodeParameterStructType, parameter.OpcodeParameterStructName)
	}
	b.WriteString("}\n\n// OpcodeSignatureTable is the signature of each opcode by number. Read only.\nvar OpcodeSignatureTable = [OpcodeSignatureTableSize]OpcodeSignature{\n")
	for code := 0; code < gen.codeCount; code++ {
		signature, found := gen.signatures[code]
		if !found {
			continue
		}
		fmt.Fprintf(&b, "\t%d: {%s, %t, %d, %d, %d},\n", code, groupNames[signature.OpcodeSignatureGroup], signature.OpcodeSignatureHandled, signature.OpcodeSignatureParameterFirst, signature.OpcodeSignatureInputCount, signature.OpcodeSignatureOutputCount)
	}
	b.WriteString("}\n\n// OpcodeOperatorTable is the typed form of each untyped operator by operand\n// type, indexed by the operator number less StartOfOperators plus one. Read only.\n")
	b.WriteString("var OpcodeOperatorTable = [valuetypes.COUNT][EndOfOperators - StartOfOperators]uint16{\n")
	for code := valuetypes.BOOL; code < valuetypes.COUNT; code++ {
		operators := gen.operators[code]
		if len(operators) == 0 {
			continue
		}
		numbers := make([]int, 0, len(operators))
		for operator := range operators {
			numbers = append(numbers, operator)
		}
		sort.Ints(numbers)
		fmt.Fprintf(&b, "\t%s: {\n", typeConstant(code))
		for _, operator := range numbers {
			fmt.Fprintf(&b, "\t\t%d - StartOfOperators - 1: %d,\n", operator, operators[operator])
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n// OpcodeNameRowTable is one plus the row of OpcodeLifecycleTable that names\n// each live opcode number, 0 for none. Read only.\n")
	b.WriteString("var OpcodeNameRowTable = [OpcodeSignatureTableSize]uint16{\n")
	for code := 0; code < gen.codeCount; code++ {
		if row, found := gen.nameRows[code]; found {
			fmt.Fprintf(&b, "\t%d: %d,\n", code, row)
		}
	}
	b.WriteString("}\n\n// NativeNameTable is every name a program calls a built-in by, the opcodes of\n// OpcodeDefinitionTable and the live library functions, sorted by name. Read only.\n")
	b.WriteString("var NativeNameTable = [...]NativeName{\n")
	for _, nativeName := range gen.names {
		fmt.Fprintf(&b, "\t{%q, %d},\n", nativeName.NativeNameText, nativeName.NativeNameCode)
	}
	b.WriteString("}\n")
	return b.Bytes()
}
