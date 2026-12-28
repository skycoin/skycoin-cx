// VIOLATION HOST-062: F, a program for developers sits in the core and writes files. It moves to the tools.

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

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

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
	"hostabiopcodes":   opcodetable.OpcodeGroupHostAbi,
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
		if !defined[row.Code] && row.Code != opcodetable.OpLibraryCall && row.Code != opcodetable.OpFunctionValueCall {
			return nil, fmt.Errorf("live opcode %d %q has no definition row", row.Code, row.BuiltinName)
		}
		gen.nameRows[row.Code] = index + 1
		if row.Code >= gen.codeCount {
			gen.codeCount = row.Code + 1
		}
		if defined[row.Code] {
			gen.names = append(gen.names, opcodetable.NativeName{NativeNameText: nativeNameOf(row.BuiltinName), NativeNameCode: row.Code})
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
	opcodetable.OpcodeGroupHostAbi:   "OpcodeGroupHostAbi",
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

// nativeNameOf returns the name a program calls the opcode by. A CX name has
// no hyphen, so cx-host-abi.test_sum-product is cx_host_abi.test_sum_product.
func nativeNameOf(opcodeName opcodetable.CXBuiltinName) opcodetable.CXBuiltinName {
	return opcodetable.CXBuiltinName(strings.ReplaceAll(string(opcodeName), "-", "_"))
}
