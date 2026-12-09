// Command opcodegen writes the opcode signature tables of t1-cx-core-opcodetable from
// constants.OpcodeDefinitionTable, decision D21, and the library signature
// tables and library switches from constants.LibraryFunctionDefinitionTable,
// decision D96. With -check it fails when a
// written file differs from what it would write. Run it with go generate
// ./t1-cx-core-opcodetable or make generate-opcodes.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// generatedFilePathText is the path of a generated file from the repository
// root.
type generatedFilePathText string

// goPackageName is the name a generated file gives a Go package, its own
// or one it imports.
type goPackageName string

// goImportPathText is the import path of a Go package.
type goImportPathText string

// goFunctionName is the name of a dispatch function opcodegen writes.
type goFunctionName string

// goFunctionText is the function part of a GoFunction, an exported
// function or an inline Go call.
type goFunctionText string

// goBuildTagText is the expression of a //go:build line.
type goBuildTagText string

// goSourceText is Go source opcodegen writes into a generated file.
type goSourceText string

// goConstantName is the Go name of a constant that a generated table
// spells.
type goConstantName string

// goNamePartText is a word of a Go name opcodegen builds, as I32 and Add
// are in valuetypes.I32Read and ir.OpcodeI32Add.
type goNamePartText string

// goFunctionPackages maps the package of a GoFunction to its group.
var goFunctionPackages = map[goPackageName]opcodetable.OpcodeGroup{
	"opcodes":          opcodetable.OpcodeGroupCore,
	"printer":          opcodetable.OpcodeGroupCore,
	"osopcodes":        opcodetable.OpcodeGroupOsCore,
	"regexp":           opcodetable.OpcodeGroupRegexp,
	"graphics":         opcodetable.OpcodeGroupCxfx,
	"cipher":           opcodetable.OpcodeGroupCipher,
	"netopcodes":       opcodetable.OpcodeGroupNet,
	"fileopcodes":      opcodetable.OpcodeGroupFile,
	"terminalopcodes":  opcodetable.OpcodeGroupTerminal,
	"reflectopcodes":   opcodetable.OpcodeGroupReflect,
	"serializeopcodes": opcodetable.OpcodeGroupSerialize,
	"metaopcodes":      opcodetable.OpcodeGroupMeta,
	"cxiropcodes":      opcodetable.OpcodeGroupCxir,
	"compileropcodes":  opcodetable.OpcodeGroupCompiler,
}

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

func main() {
	rootText := flag.String("root", "..", "the repository root")
	check := flag.Bool("check", false, "fail when a generated file is out of date")
	flag.Parse()
	root, err := hostpath.PathNew(*rootText)
	if err != nil {
		fmt.Fprintln(os.Stderr, "opcodegen: -root:", err)
		os.Exit(1)
	}
	gen, err := generate()
	if err != nil {
		fmt.Fprintln(os.Stderr, "opcodegen:", err)
		os.Exit(1)
	}
	libraries, err := librariesGenerate()
	if err != nil {
		fmt.Fprintln(os.Stderr, "opcodegen:", err)
		os.Exit(1)
	}
	files := map[generatedFilePathText][]byte{
		"t1-cx-core-opcodetable/opcode-signatures_gen.go":           gen.signaturesFile(),
		"t1-cx-core-opcodetable/library-function-signatures_gen.go": libraries.signaturesFile(),
	}
	llvmRowList, err := llvmRows()
	if err != nil {
		fmt.Fprintln(os.Stderr, "opcodegen:", err)
		os.Exit(1)
	}
	files[llvmFile] = llvmFileSource(llvmRowList)
	for path, source := range gen.dispatchFiles() {
		files[path] = source
	}
	for path, source := range libraries.dispatchFiles() {
		files[path] = source
	}
	failed := false
	paths := make([]generatedFilePathText, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		source, err := format.Source(files[path])
		if err != nil {
			fmt.Fprintln(os.Stderr, "opcodegen:", path, err)
			os.Exit(1)
		}
		full, err := hostpath.PathNew(filepath.Join(root.Text(), string(path)))
		if err != nil {
			fmt.Fprintln(os.Stderr, "opcodegen:", err)
			os.Exit(1)
		}
		if *check {
			old, _ := os.ReadFile(full.Text())
			if !bytes.Equal(old, source) {
				fmt.Fprintf(os.Stderr, "opcodegen: %s is out of date, run make generate-opcodes\n", path)
				failed = true
			}
			continue
		}
		if err := os.WriteFile(full.Text(), source, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "opcodegen:", err)
			os.Exit(1)
		}
	}
	if failed {
		os.Exit(1)
	}
}

// typeCodes maps a type name, as types.Code.Name spells it, to its code.
func typeCodes() map[valuetypes.CXTypeName]valuetypes.Code {
	codes := map[valuetypes.CXTypeName]valuetypes.Code{}
	for code := valuetypes.BOOL; code < valuetypes.COUNT; code++ {
		codes[code.TypeName()] = code
	}
	return codes
}

// goFunctionSplit returns the package and the function part of goFunction,
// false when it has no dot.
func goFunctionSplit(goFunction opcodetable.DefinitionGoFunctionText) (goPackageName, goFunctionText, bool) {
	pkg, function, found := strings.Cut(string(goFunction), ".")
	return goPackageName(pkg), goFunctionText(function), found
}

// parameterTypeNames returns the type names of a definition's inputs or
// outputs, in order.
func parameterTypeNames(text opcodetable.DefinitionParameterTypesText) []valuetypes.CXTypeName {
	fields := strings.Fields(string(text))
	typeNames := make([]valuetypes.CXTypeName, len(fields))
	for i, field := range fields {
		typeNames[i] = valuetypes.CXTypeName(field)
	}
	return typeNames
}

// generate checks the definition table against the lifecycle table and
// derives the tables.
func generate() (*generated, error) {
	gen := &generated{
		signatures: map[int]opcodetable.OpcodeSignature{},
		operators:  map[valuetypes.Code]map[int]int{},
		nameRows:   map[int]int{},
	}
	codes := typeCodes()
	defined := map[int]bool{}
	previous := 0
	for _, row := range opcodetable.OpcodeDefinitionTable {
		live, found := opcodetable.OpcodeLifecycleLiveByCode(row.Code)
		if !found || live.BuiltinName != row.BuiltinName {
			return nil, fmt.Errorf("definition %d %q is not a live row of OpcodeLifecycleTable", row.Code, row.BuiltinName)
		}
		if row.Code <= previous {
			return nil, fmt.Errorf("definition %d %q is out of number order", row.Code, row.BuiltinName)
		}
		previous = row.Code
		defined[row.Code] = true
		signature := opcodetable.OpcodeSignature{OpcodeSignatureGroup: opcodetable.OpcodeGroupCore}
		if row.GoFunction != "" {
			_, function, ok := goFunctionSplit(row.GoFunction)
			group, known := definitionGroup(row)
			if ok && known && group != opcodetable.OpcodeGroupCore && goFunctionInline(function) {
				if _, err := inlineCase(row, function); err != nil {
					return nil, err
				}
			} else if !ok || !known || function == "" || function[0] < 'A' || function[0] > 'Z' {
				return nil, fmt.Errorf("definition %q: handler %q is not an exported function of a known package or an inline call", row.BuiltinName, row.GoFunction)
			}
			signature.OpcodeSignatureGroup = group
			signature.OpcodeSignatureHandled = true
		}
		signature.OpcodeSignatureParameterFirst = uint16(len(gen.parameters))
		inputs, err := gen.parametersParse(codes, row.Inputs)
		if err != nil {
			return nil, fmt.Errorf("definition %q inputs: %w", row.BuiltinName, err)
		}
		outputs, err := gen.parametersParse(codes, row.Outputs)
		if err != nil {
			return nil, fmt.Errorf("definition %q outputs: %w", row.BuiltinName, err)
		}
		signature.OpcodeSignatureInputCount = uint8(inputs)
		signature.OpcodeSignatureOutputCount = uint8(outputs)
		gen.signatures[row.Code] = signature
		if row.Operator != "" {
			if err := gen.operatorAdd(codes, row); err != nil {
				return nil, err
			}
		}
		gen.codeCount = row.Code + 1
	}
	for index, row := range opcodetable.OpcodeLifecycleTable {
		if row.VersionDeprecated != 0 {
			continue
		}
		if !defined[row.Code] && row.Code != opcodetable.OpLibraryCall {
			return nil, fmt.Errorf("live opcode %d %q has no definition row", row.Code, row.BuiltinName)
		}
		gen.nameRows[row.Code] = index + 1
		if row.Code >= gen.codeCount {
			gen.codeCount = row.Code + 1
		}
		if defined[row.Code] {
			gen.names = append(gen.names, opcodetable.NativeName{NativeNameText: row.BuiltinName, NativeNameCode: row.Code})
		}
	}
	for _, row := range opcodetable.LibraryFunctionLifecycleTable {
		if row.VersionDeprecated == 0 {
			gen.names = append(gen.names, opcodetable.NativeName{NativeNameText: row.BuiltinName, NativeNameCode: opcodetable.LibraryFunctionKey(row.LibraryCode, row.FunctionCode)})
		}
	}
	sort.Slice(gen.names, func(left int, right int) bool {
		return gen.names[left].NativeNameText < gen.names[right].NativeNameText
	})
	for i := 1; i < len(gen.names); i++ {
		if gen.names[i].NativeNameText == gen.names[i-1].NativeNameText {
			return nil, fmt.Errorf("built-in name %q is used twice", gen.names[i].NativeNameText)
		}
	}
	return gen, nil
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

// typeConstant returns the name of the types constant for code.
func typeConstant(code valuetypes.Code) goConstantName {
	switch code {
	case valuetypes.POINTER:
		return "valuetypes.POINTER"
	case valuetypes.UNDEFINED:
		return "valuetypes.UNDEFINED"
	}
	return goConstantName("valuetypes." + strings.ToUpper(string(code.TypeName())))
}

var parameterForms = map[opcodetable.OpcodeParameterForm]goConstantName{
	opcodetable.OpcodeParameterFormAtomic: "OpcodeParameterFormAtomic",
	opcodetable.OpcodeParameterFormSlice:  "OpcodeParameterFormSlice",
	opcodetable.OpcodeParameterFormStruct: "OpcodeParameterFormStruct",
}

var groupNames = map[opcodetable.OpcodeGroup]goConstantName{
	opcodetable.OpcodeGroupCore:      "OpcodeGroupCore",
	opcodetable.OpcodeGroupOsCore:    "OpcodeGroupOsCore",
	opcodetable.OpcodeGroupRegexp:    "OpcodeGroupRegexp",
	opcodetable.OpcodeGroupCxfx:      "OpcodeGroupCxfx",
	opcodetable.OpcodeGroupCipher:    "OpcodeGroupCipher",
	opcodetable.OpcodeGroupNet:       "OpcodeGroupNet",
	opcodetable.OpcodeGroupFile:      "OpcodeGroupFile",
	opcodetable.OpcodeGroupTerminal:  "OpcodeGroupTerminal",
	opcodetable.OpcodeGroupReflect:   "OpcodeGroupReflect",
	opcodetable.OpcodeGroupSerialize: "OpcodeGroupSerialize",
	opcodetable.OpcodeGroupMeta:      "OpcodeGroupMeta",
	opcodetable.OpcodeGroupCxir:      "OpcodeGroupCxir",
	opcodetable.OpcodeGroupCompiler:  "OpcodeGroupCompiler",
	opcodetable.OpcodeGroupOsproc:    "OpcodeGroupOsproc",
}

const header goSourceText = "// Code generated by t2-cx-core-opcodegen from OpcodeDefinitionTable. DO NOT EDIT.\n\n"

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

// definitionGroup returns the group of the handler of row, by the package of
// its GoFunction. The osproc opcodes share the package of the file library
// and are their own group, so a run enables them apart (decision D170).
func definitionGroup(row opcodetable.OpcodeDefinition) (opcodetable.OpcodeGroup, bool) {
	pkg, _, _ := goFunctionSplit(row.GoFunction)
	group, known := goFunctionPackages[pkg]
	if group == opcodetable.OpcodeGroupFile && opcodetable.OpcodeOsprocOf(row.Code) {
		group = opcodetable.OpcodeGroupOsproc
	}
	return group, known
}
