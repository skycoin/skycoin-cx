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
	// BindingsReferenceNames are the types of the package bound as object
	// references, such as Builder.
	BindingsReferenceNames []string
	// BindingsGoImports are the other packages the handlers name, such as
	// hash for the hash.Hash32 that fnv.New32 returns.
	BindingsGoImports []string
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
	forms := bindingTypeForms{FormsReferences: map[*types.TypeName]bool{}, FormsAnyHeldI32: entry.EntryAnyHeldI32, FormsImportPath: entry.EntryImportPath}
	var interfaceNames []*types.TypeName
	for _, referenceName := range entry.EntryReferenceNames {
		typeName, found := referenceTypeLookup(goPackage, referenceName[1:])
		if !found {
			return packageBindings{}, fmt.Errorf("%s: %s is not a type", entry.EntryImportPath, referenceName)
		}
		_, interfaceFound := typeName.Type().Underlying().(*types.Interface)
		if typeName.Pkg() != goPackage && (!interfaceFound || referenceName[0] != '*') {
			return packageBindings{}, fmt.Errorf("%s: %s of another package must be an interface marked *", entry.EntryImportPath, referenceName)
		}
		if interfaceFound {
			// An interface, as hash.Hash32 or the io.Reader of package io, is
			// held as it is, and its methods take it first.
			if referenceName[0] != '*' {
				return packageBindings{}, fmt.Errorf("%s: the interface %s must be marked *", entry.EntryImportPath, referenceName)
			}
			interfaceNames = append(interfaceNames, typeName)
		}
		if typeName.Pkg() != goPackage && !stringListed(bindings.BindingsGoImports, typeName.Pkg().Path()) {
			bindings.BindingsGoImports = append(bindings.BindingsGoImports, typeName.Pkg().Path())
		}
		forms.FormsReferences[typeName] = true
		bindings.BindingsReferenceNames = append(bindings.BindingsReferenceNames, referenceName[1:])
	}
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
	// methodsAdd binds each exported method of a type, such as Builder or
	// hash.Hash32, with the receiver as the first input.
	methodsAdd := func(typeName string, methods *types.MethodSet, receiver valueBinding, reason string) {
		cxPrefix := typeName[strings.LastIndex(typeName, ".")+1:]
		for index := 0; index < methods.Len(); index++ {
			method := methods.At(index).Obj().(*types.Func)
			if !method.Exported() {
				continue
			}
			goName := typeName + "." + method.Name()
			if entry.excluded(goName) {
				bindings.BindingsSkipped = append(bindings.BindingsSkipped, functionSkip{SkipName: goName, SkipReason: "left out by the package list, it reads the host"})
				continue
			}
			function, methodReason := functionBindingOf(cxPrefix+method.Name(), method.Name(), method.Type().(*types.Signature), &receiver, types.RelativeTo(goPackage), forms)
			if reason != "" {
				methodReason = reason
			}
			add(goName, function, methodReason)
		}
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
			function, reason := functionBindingOf(memberName, bindings.BindingsGoName+"."+memberName, signature, nil, qualifier, forms)
			add(memberName, function, reason)
		case *types.Var:
			if reference, reason := valueBindingOf(memberObject.Type(), true, forms); reason == "" && reference.ValueForm == valueFormReference {
				add(memberName, functionBinding{FunctionCXName: memberName, FunctionGoCall: bindings.BindingsGoName + "." + memberName, FunctionExpression: true,
					FunctionOutputs: []valueBinding{reference}, FunctionGoComment: "the variable, as a new reference"}, "")
			}
			methods := types.NewMethodSet(memberObject.Type())
			for index := 0; index < methods.Len(); index++ {
				method := methods.At(index).Obj().(*types.Func)
				if !method.Exported() {
					continue
				}
				goName := memberName + "." + method.Name()
				function, reason := functionBindingOf(memberName+method.Name(), bindings.BindingsGoName+"."+goName, method.Type().(*types.Signature), nil, qualifier, forms)
				add(goName, function, reason)
			}
		case *types.TypeName:
			named, ok := memberObject.Type().(*types.Named)
			if !ok {
				continue
			}
			if _, interfaceFound := named.Underlying().(*types.Interface); named.TypeParams().Len() > 0 || interfaceFound {
				continue
			}
			referenced, byPointer := entry.referenceForm(memberName)
			if _, basic := named.Underlying().(*types.Basic); !basic && !referenced {
				continue
			}
			var receiverType types.Type = named
			if byPointer {
				receiverType = types.NewPointer(named)
				if !constructorFound(scope, receiverType) {
					add(memberName+"New", functionBinding{FunctionCXName: memberName + "New", FunctionGoCall: "new(" + bindings.BindingsGoName + "." + memberName + ")", FunctionExpression: true,
						FunctionOutputs: []valueBinding{referenceBindingOf(named, true)}, FunctionGoComment: "a new zero " + memberName + ", as the package has no constructor"}, "")
				}
			}
			receiver, reason := valueBindingOf(receiverType, false, forms)
			methods := types.NewMethodSet(types.NewPointer(named))
			if !referenced {
				methods = types.NewMethodSet(named)
			}
			methodsAdd(memberName, methods, receiver, reason)
			if structType, structFound := named.Underlying().(*types.Struct); structFound && referenced {
				for index := 0; index < structType.NumFields(); index++ {
					field := structType.Field(index)
					if !field.Exported() || field.Embedded() {
						continue
					}
					getter := functionBinding{FunctionCXName: memberName + field.Name(), FunctionGoCall: field.Name(), FunctionReceiver: true, FunctionField: true,
						FunctionInputs: []valueBinding{receiver}, FunctionGoComment: "the field " + field.Name()}
					setter := functionBinding{FunctionCXName: memberName + field.Name() + "Set", FunctionGoCall: field.Name(), FunctionReceiver: true, FunctionField: true, FunctionFieldSet: true,
						FunctionInputs: []valueBinding{receiver}, FunctionGoComment: "set the field " + field.Name()}
					fieldValue, fieldReason := valueBindingOf(field.Type(), true, forms)
					if fieldReason == "" {
						fieldReason = reason
					}
					getter.FunctionOutputs = []valueBinding{fieldValue}
					add(memberName+"."+field.Name(), getter, fieldReason)
					if fieldReason == "" {
						setValue, setReason := valueBindingOf(field.Type(), false, forms)
						setter.FunctionInputs = append(setter.FunctionInputs, setValue)
						add(memberName+"."+field.Name()+" set", setter, setReason)
					}
				}
			}
		}
	}
	for _, typeName := range interfaceNames {
		receiver, reason := valueBindingOf(typeName.Type(), false, forms)
		methodsAdd(typeName.Pkg().Name()+"."+typeName.Name(), types.NewMethodSet(typeName.Type()), receiver, reason)
	}
	return bindings, nil
}

// referenceTypeLookup finds the type a package line names, Builder in the
// package itself or hash.Hash32 in a package it imports.
func referenceTypeLookup(goPackage *types.Package, typeName string) (*types.TypeName, bool) {
	packageName, memberName, qualified := strings.Cut(typeName, ".")
	if !qualified {
		found, ok := goPackage.Scope().Lookup(typeName).(*types.TypeName)
		return found, ok
	}
	for _, imported := range goPackage.Imports() {
		if imported.Name() == packageName {
			found, ok := imported.Scope().Lookup(memberName).(*types.TypeName)
			return found, ok
		}
	}
	return nil, false
}

// constructorFound reports whether a function of scope returns pointerType,
// such as strings.NewReader for *strings.Reader.
func constructorFound(scope *types.Scope, pointerType types.Type) bool {
	for _, memberName := range scope.Names() {
		function, found := scope.Lookup(memberName).(*types.Func)
		if !found || !function.Exported() {
			continue
		}
		results := function.Type().(*types.Signature).Results()
		for index := 0; index < results.Len(); index++ {
			if types.Identical(results.At(index).Type(), pointerType) {
				return true
			}
		}
	}
	return false
}

// referenceBindingOf binds named, or a pointer to it when byPointer, as an
// object reference: an i32 in CX, and a pointer to named in the table.
func referenceBindingOf(named *types.Named, byPointer bool) valueBinding {
	qualifier := func(other *types.Package) string { return other.Name() }
	tableType := "*" + types.TypeString(named, qualifier)
	goType := strings.TrimPrefix(tableType, "*")
	if byPointer {
		goType = tableType
	}
	return valueBinding{ValueForm: valueFormReference, ValueCXType: "i32", ValueGoType: goType, ValueAccessorGoType: tableType, ValueReferencePointer: byPointer, ValueSampleKind: goType}
}

// referenceInterfaceBindingOf binds an interface, such as hash.Hash32, as an
// object reference the table holds as it is. Its test samples are those of
// the package importPath, as each package makes its own hash.Hash32.
func referenceInterfaceBindingOf(named *types.Named, importPath string) valueBinding {
	goType := types.TypeString(named, func(other *types.Package) string { return other.Name() })
	return valueBinding{ValueForm: valueFormReference, ValueCXType: "i32", ValueGoType: goType, ValueAccessorGoType: goType, ValueReferencePointer: true,
		ValueReferenceInterface: true, ValueSampleKind: importPath + " " + goType}
}

// functionBindingOf maps a signature to CX types, or returns why it cannot.
// A method of a named type takes its receiver as the first input.
func functionBindingOf(cxName string, goCall string, signature *types.Signature, receiver *valueBinding, qualifier types.Qualifier, forms bindingTypeForms) (functionBinding, string) {
	function := functionBinding{FunctionCXName: cxName, FunctionGoCall: goCall, FunctionVariadic: signature.Variadic(), FunctionGoComment: types.TypeString(signature, qualifier)}
	if signature.TypeParams().Len() > 0 {
		return function, "it is generic"
	}
	if receiver != nil {
		function.FunctionReceiver = true
		function.FunctionInputs = append(function.FunctionInputs, *receiver)
	}
	for index := 0; index < signature.Params().Len(); index++ {
		boundValue, reason := valueBindingOf(signature.Params().At(index).Type(), false, forms)
		if reason != "" {
			return function, "input " + types.TypeString(signature.Params().At(index).Type(), qualifier) + ": " + reason
		}
		function.FunctionInputs = append(function.FunctionInputs, boundValue)
	}
	for index := 0; index < signature.Results().Len(); index++ {
		boundValue, reason := valueBindingOf(signature.Results().At(index).Type(), true, forms)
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
func valueBindingOf(goType types.Type, output bool, forms bindingTypeForms) (valueBinding, string) {
	if reference, found := referenceBindingFind(goType, forms); found {
		return reference, ""
	}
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
		if forms.FormsAnyHeldI32 && underlying.Empty() {
			return valueBinding{ValueForm: valueFormAnyHeldI32, ValueCXType: "i32", ValueGoType: "any", ValueSampleKind: "any i32"}, ""
		}
		return valueBinding{}, "an interface has no CX type"
	case *types.Signature:
		return functionValueBindingOf(underlying, output, forms)
	case *types.Chan:
		return valueBinding{}, "a channel has no CX type"
	case *types.Map:
		return valueBinding{}, "a map has no CX type"
	case *types.Array:
		element, basic := underlying.Elem().(*types.Basic)
		accessor, found := "", false
		if basic {
			accessor, found = sliceAccessors[element.Kind()]
		}
		if !output || !found {
			return valueBinding{}, "an array has no CX type, only an array output of numbers is taken as a slice"
		}
		elementCXType := scalarBindings[element.Kind()].ValueCXType
		return valueBinding{ValueForm: valueFormSlice, ValueCXType: "[]" + elementCXType, ValueGoType: goTypeText, ValueAccessor: accessor, ValueArray: true}, ""
	}
	return valueBinding{}, strings.TrimSpace("a " + goTypeText + " has no CX type")
}

// referenceBindingFind binds goType as an object reference when it is a
// type of references or a pointer to one.
func referenceBindingFind(goType types.Type, forms bindingTypeForms) (valueBinding, bool) {
	byPointer := false
	if pointer, found := goType.(*types.Pointer); found {
		goType, byPointer = pointer.Elem(), true
	}
	named, found := goType.(*types.Named)
	if !found || !forms.FormsReferences[named.Obj()] {
		return valueBinding{}, false
	}
	if _, interfaceFound := named.Underlying().(*types.Interface); interfaceFound {
		if byPointer {
			return valueBinding{}, false
		}
		return referenceInterfaceBindingOf(named, forms.FormsImportPath), true
	}
	return referenceBindingOf(named, byPointer), true
}
