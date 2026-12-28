package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const reportHeader = `# Written by t0-cx-tools-gobindings: for each Go package, the CX functions it
# got, the Go functions it did not get and why, and the functions the test
# does not call because Go panics for the sample inputs.
`

func reportPackageWrite(report *strings.Builder, bindings packageBindings) {
	fmt.Fprintf(report, "\n%s as sys/%s: %d bound, %d skipped\n", bindings.BindingsImportPath, bindings.BindingsCXName, len(bindings.BindingsFunctions), len(bindings.BindingsSkipped))
	names := make([]string, len(bindings.BindingsFunctions))
	for index, function := range bindings.BindingsFunctions {
		names[index] = function.FunctionCXName
	}
	fmt.Fprintf(report, "  bound: %s\n", strings.Join(names, " "))
	if len(bindings.BindingsReferenceNames) > 0 {
		fmt.Fprintf(report, "  object references: %s, freed with ReferenceRelease and counted with ReferenceCount\n", strings.Join(bindings.BindingsReferenceNames, " "))
	}
	for _, skip := range bindings.BindingsSkipped {
		fmt.Fprintf(report, "  skipped %s: %s\n", skip.SkipName, skip.SkipReason)
	}
	if len(bindings.BindingsUntested) > 0 {
		fmt.Fprintf(report, "  not in the test, Go panics for the sample inputs: %s\n", strings.Join(bindings.BindingsUntested, " "))
	}
}

// libraryWrite writes Library, which registers the functions of every
// package, and the slice helpers the handlers call.
func libraryWrite(root string, cxNames []string) error {
	sort.Strings(cxNames)
	var text strings.Builder
	text.WriteString(generatedHeader + "package gostd\n\nimport (\n\t\"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes\"\n\t\"github.com/skycoin/skycoin-cx/t3-cx-core-ast\"\n\t\"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension\"\n)\n\n")
	text.WriteString("// Library is the bound Go packages as one library with no --enable name,\n// as each function reads only its inputs. The object references of a run\n// are dropped when it ends.\nfunc Library() extension.Library {\n\tvar functions []extension.Function\n")
	for _, cxName := range cxNames {
		fmt.Fprintf(&text, "\tfunctions = append(functions, %sFunctions()...)\n", cxName)
	}
	text.WriteString("\treturn extension.Library{LibraryProgramsConcurrent: true, LibraryProgramRunEnd: objectReferenceTableDrop, LibraryFunctions: functions}\n}\n")
	accessors := make([]string, 0, len(sliceAccessors))
	for _, accessor := range sliceAccessors {
		accessors = append(accessors, accessor)
	}
	sort.Strings(accessors)
	for _, accessor := range accessors {
		sliceHelpersWrite(&text, accessor)
	}
	source, err := format.Source([]byte(text.String()))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, libraryDirectory, "library-table_gen.go"), source, 0o644)
}

// sliceElements are the Go element type, the valuetypes accessor and the
// CX element size of each slice helper.
var sliceElements = map[string]struct {
	elementGoType       string
	elementAccessor     string
	elementAccessorType string
	elementSizeBytes    int
}{
	"Int": {"int", "I32", "int32", 4}, "I8": {"int8", "I8", "int8", 1}, "I16": {"int16", "I16", "int16", 2},
	"I32": {"int32", "I32", "int32", 4}, "I64": {"int64", "I64", "int64", 8}, "UI8": {"uint8", "UI8", "uint8", 1},
	"UI16": {"uint16", "UI16", "uint16", 2}, "UI32": {"uint32", "UI32", "uint32", 4}, "UI64": {"uint64", "UI64", "uint64", 8},
	"F32": {"float32", "F32", "float32", 4}, "F64": {"float64", "F64", "float64", 8},
}

func sliceHelpersWrite(text *strings.Builder, accessor string) {
	element := sliceElements[accessor]
	read := conversion(element.elementGoType, element.elementAccessorType, fmt.Sprintf("valuetypes.%sRead(elements, valuetypes.IntToPtrCast(index*%d))", element.elementAccessor, element.elementSizeBytes))
	write := conversion(element.elementAccessorType, element.elementGoType, "values[index]")
	fmt.Fprintf(text, `
// slice%[1]sRead returns a copy of the elements of a CX slice input.
func slice%[1]sRead(prgrm *ast.CXProgram, input *ast.CXValue) []%[2]s {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), %[3]d)
	values := make([]%[2]s, len(elements)/%[3]d)
	for index := range values {
		values[index] = %[4]s
	}
	return values
}

// slice%[1]sWriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func slice%[1]sWriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []%[2]s) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), %[3]d)
	for index := 0; index < len(values) && (index+1)*%[3]d <= len(elements); index++ {
		valuetypes.%[5]sWrite(elements, valuetypes.IntToPtrCast(index*%[3]d), %[6]s)
	}
}

// slice%[1]sOutput writes a new CX slice holding values to output.
// GCREACH: allocates the output slice, which adds to the GC pressure, see
// docs/GarbageCollector.md.
func slice%[1]sOutput(prgrm *ast.CXProgram, output *ast.CXValue, values []%[2]s) {
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(len(values)), %[3]d)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	elements := ast.SliceElementsGet(prgrm, slice, %[3]d)
	for index := range values {
		valuetypes.%[5]sWrite(elements, valuetypes.IntToPtrCast(index*%[3]d), %[6]s)
	}
	output.PtrSet(prgrm, slice)
}
`, accessor, element.elementGoType, element.elementSizeBytes, read, element.elementAccessor, write)
}
