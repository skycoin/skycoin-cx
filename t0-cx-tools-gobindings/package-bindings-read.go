package main

import (
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"
)

// packageBindings is what gobindings reads of one Go package.
type packageBindings struct {
	BindingsImportPath string
	// BindingsGoName is the name the Go package declares, such as hex.
	BindingsGoName string
	// BindingsCXName is the CX package, go and then the last element of the
	// import path, such as gohex, so it never takes the name of a package
	// of a program or of sys/time.
	BindingsCXName    string
	BindingsFunctions []functionBinding
	BindingsSkipped   []functionSkip
	// BindingsUntested are the bound functions the test does not call, as
	// Go panics for the sample inputs.
	BindingsUntested []string
}

func packageBindingsRead(entry packageListEntry) (packageBindings, error) {
	goPackage, err := importer.ForCompiler(token.NewFileSet(), "source", nil).Import(entry.EntryImportPath)
	if err != nil {
		return packageBindings{}, fmt.Errorf("%s: %w", entry.EntryImportPath, err)
	}
	bindings := packageBindings{
		BindingsImportPath: entry.EntryImportPath,
		BindingsGoName:     goPackage.Name(),
		BindingsCXName:     "go" + path.Base(entry.EntryImportPath),
	}
	scope := goPackage.Scope()
	names := scope.Names()
	sort.Strings(names)
	taken := map[string]bool{}
	add := func(goName string, function functionBinding, reason string) {
		switch {
		case reason == "" && taken[function.FunctionCXName]:
			reason = "its CX name " + function.FunctionCXName + " is taken"
		case reason == "":
			taken[function.FunctionCXName] = true
			bindings.BindingsFunctions = append(bindings.BindingsFunctions, function)
			return
		}
		bindings.BindingsSkipped = append(bindings.BindingsSkipped, functionSkip{SkipName: goName, SkipReason: reason})
	}
	for _, memberName := range names {
		memberObject := scope.Lookup(memberName)
		if !memberObject.Exported() {
			continue
		}
		if entry.excluded(memberName) {
			bindings.BindingsSkipped = append(bindings.BindingsSkipped, functionSkip{SkipName: memberName, SkipReason: "left out by the package list, it reads the host"})
			continue
		}
		qualifier := types.RelativeTo(goPackage)
		switch memberObject := memberObject.(type) {
		case *types.Func:
			signature := memberObject.Type().(*types.Signature)
			function, reason := functionBindingOf(memberName, bindings.BindingsGoName+"."+memberName, signature, nil, qualifier)
			add(memberName, function, reason)
		case *types.Var:
			methods := types.NewMethodSet(memberObject.Type())
			for index := 0; index < methods.Len(); index++ {
				method := methods.At(index).Obj().(*types.Func)
				if !method.Exported() {
					continue
				}
				goName := memberName + "." + method.Name()
				function, reason := functionBindingOf(memberName+method.Name(), bindings.BindingsGoName+"."+goName, method.Type().(*types.Signature), nil, qualifier)
				add(goName, function, reason)
			}
		case *types.TypeName:
			named, ok := memberObject.Type().(*types.Named)
			if !ok || named.TypeParams().Len() > 0 {
				continue
			}
			if _, basic := named.Underlying().(*types.Basic); !basic {
				continue
			}
			receiver, reason := valueBindingOf(named, false)
			methods := types.NewMethodSet(named)
			for index := 0; index < methods.Len(); index++ {
				method := methods.At(index).Obj().(*types.Func)
				if !method.Exported() {
					continue
				}
				goName := memberName + "." + method.Name()
				function, methodReason := functionBindingOf(memberName+method.Name(), method.Name(), method.Type().(*types.Signature), &receiver, qualifier)
				if reason != "" {
					methodReason = reason
				}
				add(goName, function, methodReason)
			}
		}
	}
	return bindings, nil
}

// functionBindingOf maps a signature to CX types, or returns why it cannot.
// A method of a named type takes its receiver as the first input.
func functionBindingOf(cxName string, goCall string, signature *types.Signature, receiver *valueBinding, qualifier types.Qualifier) (functionBinding, string) {
	function := functionBinding{FunctionCXName: cxName, FunctionGoCall: goCall, FunctionVariadic: signature.Variadic(), FunctionGoComment: types.TypeString(signature, qualifier)}
	if signature.TypeParams().Len() > 0 {
		return function, "it is generic"
	}
	if receiver != nil {
		function.FunctionReceiver = true
		function.FunctionInputs = append(function.FunctionInputs, *receiver)
	}
	for index := 0; index < signature.Params().Len(); index++ {
		boundValue, reason := valueBindingOf(signature.Params().At(index).Type(), false)
		if reason != "" {
			return function, "input " + types.TypeString(signature.Params().At(index).Type(), qualifier) + ": " + reason
		}
		function.FunctionInputs = append(function.FunctionInputs, boundValue)
	}
	for index := 0; index < signature.Results().Len(); index++ {
		boundValue, reason := valueBindingOf(signature.Results().At(index).Type(), true)
		if reason != "" {
			return function, "output " + types.TypeString(signature.Results().At(index).Type(), qualifier) + ": " + reason
		}
		function.FunctionOutputs = append(function.FunctionOutputs, boundValue)
	}
	return function, ""
}

// scalarBindings are the CX type, accessor, Go type of the accessor and
// size of each basic kind. int is an i32, as CX counts with i32.
var scalarBindings = map[types.BasicKind]valueBinding{
	types.Bool:    {ValueCXType: "bool", ValueAccessor: "Bool", ValueAccessorGoType: "bool", ValueSizeBytes: 1},
	types.Int:     {ValueCXType: "i32", ValueAccessor: "I32", ValueAccessorGoType: "int32", ValueSizeBytes: 4},
	types.Int8:    {ValueCXType: "i8", ValueAccessor: "I8", ValueAccessorGoType: "int8", ValueSizeBytes: 1},
	types.Int16:   {ValueCXType: "i16", ValueAccessor: "I16", ValueAccessorGoType: "int16", ValueSizeBytes: 2},
	types.Int32:   {ValueCXType: "i32", ValueAccessor: "I32", ValueAccessorGoType: "int32", ValueSizeBytes: 4},
	types.Int64:   {ValueCXType: "i64", ValueAccessor: "I64", ValueAccessorGoType: "int64", ValueSizeBytes: 8},
	types.Uint:    {ValueCXType: "ui64", ValueAccessor: "UI64", ValueAccessorGoType: "uint64", ValueSizeBytes: 8},
	types.Uint8:   {ValueCXType: "ui8", ValueAccessor: "UI8", ValueAccessorGoType: "uint8", ValueSizeBytes: 1},
	types.Uint16:  {ValueCXType: "ui16", ValueAccessor: "UI16", ValueAccessorGoType: "uint16", ValueSizeBytes: 2},
	types.Uint32:  {ValueCXType: "ui32", ValueAccessor: "UI32", ValueAccessorGoType: "uint32", ValueSizeBytes: 4},
	types.Uint64:  {ValueCXType: "ui64", ValueAccessor: "UI64", ValueAccessorGoType: "uint64", ValueSizeBytes: 8},
	types.Float32: {ValueCXType: "f32", ValueAccessor: "F32", ValueAccessorGoType: "float32", ValueSizeBytes: 4},
	types.Float64: {ValueCXType: "f64", ValueAccessor: "F64", ValueAccessorGoType: "float64", ValueSizeBytes: 8},
}

// sliceAccessors name the slice helpers of each element kind. A []int is a
// CX []i32.
var sliceAccessors = map[types.BasicKind]string{
	types.Int: "Int", types.Int8: "I8", types.Int16: "I16", types.Int32: "I32", types.Int64: "I64",
	types.Uint8: "UI8", types.Uint16: "UI16", types.Uint32: "UI32", types.Uint64: "UI64",
	types.Float32: "F32", types.Float64: "F64",
}

// sliceOfPointersBindingOf binds a []string as a CX []str and a [][]byte as
// a CX [][]ui8, slices whose elements are pointers to str or slice objects.
// Their helpers are written by hand in binding-slice-convert.go.
func sliceOfPointersBindingOf(slice *types.Slice, goTypeText string) (valueBinding, bool) {
	switch element := slice.Elem().Underlying().(type) {
	case *types.Basic:
		if element.Kind() == types.String {
			return valueBinding{ValueForm: valueFormSlice, ValueCXType: "[]str", ValueGoType: goTypeText, ValueAccessor: "Str", ValueSampleKind: "[]str"}, true
		}
	case *types.Slice:
		if inner, basic := element.Elem().(*types.Basic); basic && inner.Kind() == types.Uint8 {
			return valueBinding{ValueForm: valueFormSlice, ValueCXType: "[][]ui8", ValueGoType: goTypeText, ValueAccessor: "UI8Slice", ValueSampleKind: "[][]ui8"}, true
		}
	}
	return valueBinding{}, false
}

// valueBindingOf maps a Go type to its CX type, or returns why it cannot.
func valueBindingOf(goType types.Type, output bool) (valueBinding, string) {
	qualifier := func(other *types.Package) string { return other.Name() }
	goTypeText := types.TypeString(goType, qualifier)
	if types.Identical(goType, types.Universe.Lookup("error").Type()) {
		if !output {
			return valueBinding{}, "an error input has no CX type"
		}
		return valueBinding{ValueForm: valueFormError, ValueCXType: "str", ValueGoType: "error"}, ""
	}
	switch underlying := goType.Underlying().(type) {
	case *types.Basic:
		if underlying.Kind() == types.String {
			return valueBinding{ValueForm: valueFormString, ValueCXType: "str", ValueGoType: goTypeText, ValueAccessorGoType: "string", ValueSampleKind: "str"}, ""
		}
		scalar, found := scalarBindings[underlying.Kind()]
		if !found {
			return valueBinding{}, "a " + underlying.Name() + " has no CX type"
		}
		scalar.ValueForm = valueFormScalar
		scalar.ValueGoType = goTypeText
		scalar.ValueSampleKind = scalar.ValueCXType
		if basic, ok := goType.(*types.Basic); ok && basic.Name() == "rune" {
			scalar.ValueSampleKind = "rune"
		}
		return scalar, ""
	case *types.Slice:
		if textSlice, found := sliceOfPointersBindingOf(underlying, goTypeText); found {
			return textSlice, ""
		}
		element, basic := underlying.Elem().(*types.Basic)
		if !basic {
			return valueBinding{}, "a slice of " + types.TypeString(underlying.Elem(), qualifier) + " has no CX type"
		}
		accessor, found := sliceAccessors[element.Kind()]
		if !found {
			return valueBinding{}, "a slice of " + element.Name() + " has no CX type"
		}
		elementCXType := scalarBindings[element.Kind()].ValueCXType
		return valueBinding{ValueForm: valueFormSlice, ValueCXType: "[]" + elementCXType, ValueGoType: goTypeText, ValueAccessor: accessor, ValueSampleKind: "[]" + elementCXType}, ""
	case *types.Struct:
		return valueBinding{}, "a struct is not bound yet"
	case *types.Pointer:
		return valueBinding{}, "a pointer has no CX type"
	case *types.Interface:
		return valueBinding{}, "an interface has no CX type"
	case *types.Signature:
		return valueBinding{}, "a function has no CX type"
	case *types.Chan:
		return valueBinding{}, "a channel has no CX type"
	case *types.Map:
		return valueBinding{}, "a map has no CX type"
	case *types.Array:
		return valueBinding{}, "an array has no CX type"
	}
	return valueBinding{}, strings.TrimSpace("a " + goTypeText + " has no CX type")
}
