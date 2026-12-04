package printer

import (
	"fmt"
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// TestPrinterCompileErrorAppend checks each code against the text the
// compiler printed before compile errors were records.
func TestPrinterCompileErrorAppend(t *testing.T) {
	state := &ast.CxIrState{}
	state.CxIrStateInit()
	prgrm := &ast.CXProgram{CxIrState: state}
	file := prgrm.CXProgramSourceFileIntern("a.cx")
	text := func(operand string) int64 { return ast.CompileErrorOperandIntern(prgrm, operand) }
	header := "error: a.cx:7"

	cases := []struct {
		code     ast.CompileErrorCode
		operands ast.CompileErrorOperands
		want     string
	}{
		{ast.CompileErrorCodeText, ast.CompileErrorOperands{text("m n")}, header + " m n\n"},
		{ast.CompileErrorCodeAssignOutputlessOperator, ast.CompileErrorOperands{}, header + " trying to use an outputless operator in an assignment\n"},
		{ast.CompileErrorCodeAssignSymbolType, ast.CompileErrorOperands{text("i32"), text("x"), text("str")}, header + " " + fmt.Sprintf("trying to assign argument of type '%s' to symbol '%s' of type '%s'", "i32", "x", "str") + "\n"},
		{ast.CompileErrorCodeAssignValueType, ast.CompileErrorOperands{text("i32"), text("x"), text("str")}, header + " " + fmt.Sprintf("cannot assign value of type '%s' to identifier '%s' of type '%s'", "i32", "x", "str") + "\n"},
		{ast.CompileErrorCodeBuiltinPackageNotImported, ast.CompileErrorOperands{text("os"), text("os")}, header + " " + fmt.Sprintf("built-in package %s is used without importing it, add import \"%s%s\"", "os", "sys/", "os") + "\n"},
		{ast.CompileErrorCodeFunctionInputType, ast.CompileErrorOperands{text("f"), text("i32"), text("str")}, header + " " + fmt.Sprintf("function '%s' expected input argument of type '%s'; '%s' was provided", "f", "i32", "str") + "\n"},
		{ast.CompileErrorCodeFunctionMissing, ast.CompileErrorOperands{text("i32.foo")}, header + " function '" + "i32.foo" + "' does not exist\n"},
		{ast.CompileErrorCodeFunctionReceiverType, ast.CompileErrorOperands{text("f"), text("i32"), text("str")}, header + " " + fmt.Sprintf("function '%s' expected receiving variable of type '%s'; '%s' was provided", "f", "i32", "str") + "\n"},
		{ast.CompileErrorCodeRedeclaredBlock, ast.CompileErrorOperands{text("T"), int64(file), 3, 6}, header + " 'T' redeclared in this block, other declaration at a.cx:3:6\n"},
		{ast.CompileErrorCodeRedeclaredBlock, ast.CompileErrorOperands{text("g"), int64(file), 3, 0}, header + " 'g' redeclared in this block, other declaration at a.cx:3\n"},
		{ast.CompileErrorCodeFunctionReturnCount, ast.CompileErrorOperands{text("f"), 0, 1}, header + " " + fmt.Sprintf("function '%s' expects to return %d argument%s, but %d output argument%s %s provided", "f", 0, "", 1, "", "was") + "\n"},
		{ast.CompileErrorCodeFunctionReturnCount, ast.CompileErrorOperands{text("f"), 1, 2}, header + " " + fmt.Sprintf("function '%s' expects to return %d argument%s, but %d output argument%s %s provided", "f", 1, "", 2, "s", "were") + "\n"},
		{ast.CompileErrorCodeFunctionReturnCount, ast.CompileErrorOperands{text("f"), 2, 0}, header + " " + fmt.Sprintf("function '%s' expects to return %d argument%s, but %d output argument%s %s provided", "f", 2, "s", 0, "s", "were") + "\n"},
		{ast.CompileErrorCodeIdentifierMissing, ast.CompileErrorOperands{text("x")}, header + " " + fmt.Sprintf("identifier '%s' does not exist", "x") + "\n"},
		{ast.CompileErrorCodeIndexType, ast.CompileErrorOperands{text("str")}, header + " " + fmt.Sprintf("wrong index type; expected either 'i32' or 'i64', got '%s'", "str") + "\n"},
		{ast.CompileErrorCodeInputTypesNotEqual, ast.CompileErrorOperands{text("i32.add"), text("i32"), text("f32")}, header + " " + fmt.Sprintf("first and second input arguments' types are not equal in '%s' call ('%s' != '%s')", "i32.add", "i32", "f32") + "\n"},
		{ast.CompileErrorCodeInvalidExpression, ast.CompileErrorOperands{}, header + " invalid expression\n"},
		{ast.CompileErrorCodeInvalidIndexing, ast.CompileErrorOperands{}, header + " invalid indexing\n"},
		{ast.CompileErrorCodeInvalidIndirection, ast.CompileErrorOperands{}, header + " invalid indirection\n"},
		{ast.CompileErrorCodeLoopConditionNoValue, ast.CompileErrorOperands{}, header + " loop condition has no value\n"},
		{ast.CompileErrorCodeNoFields, ast.CompileErrorOperands{text("x")}, header + " " + fmt.Sprintf("'%s' has no fields", "x") + "\n"},
		{ast.CompileErrorCodeNoPackageDefined, ast.CompileErrorOperands{}, header + " no package clause\n"},
		{ast.CompileErrorCodeOpcodeRenamed, ast.CompileErrorOperands{text("str.concat"), text("string.Concatenation"), 2611200002}, header + " " + fmt.Sprintf("%s was renamed to %s in language version %d", "str.concat", "string.Concatenation", int64(2611200002)) + "\n"},
		{ast.CompileErrorCodeOpcodeRenamedImport, ast.CompileErrorOperands{text("str.concat"), text("string.Concatenation"), 2611200002, text("string")}, header + " " + fmt.Sprintf("%s was renamed to %s in language version %d", "str.concat", "string.Concatenation", int64(2611200002)) + fmt.Sprintf(", import \"%s%s\"", "sys/", "string") + "\n"},
		{ast.CompileErrorCodeOperatorArgumentTypes, ast.CompileErrorOperands{text("i32.add")}, header + " " + fmt.Sprintf("invalid argument types for '%s' operator", "i32.add") + "\n"},
		{ast.CompileErrorCodeOperatorInputCount, ast.CompileErrorOperands{text("op"), 2, 1}, header + " " + fmt.Sprintf("operator '%s' expects %d input/s, but %d input argument was provided", "op", 2, 1) + "\n"},
		{ast.CompileErrorCodeOperatorOutputCount, ast.CompileErrorOperands{text("op"), 1, 2}, header + " " + fmt.Sprintf("operator '%s' expects to return %d output/s, but %d receiving argument/s were provided", "op", 1, 2) + "\n"},
		{ast.CompileErrorCodePackageIdentifierMissing, ast.CompileErrorOperands{text("os"), text("Foo")}, header + " " + fmt.Sprintf("identifier '%s.%s' does not exist", "os", "Foo") + "\n"},
		{ast.CompileErrorCodePointerOrderingOperator, ast.CompileErrorOperands{text("<")}, header + " " + fmt.Sprintf("pointer %s pointer is not allowed, pointers support only == and !=", "<") + "\n"},
		{ast.CompileErrorCodePrimitiveFieldAccess, ast.CompileErrorOperands{text("x"), text("i32")}, header + " " + fmt.Sprintf("illegal method call or field access on identifier '%s' of primitive type '%s'", "x", "i32") + "\n"},
		{ast.CompileErrorCodeRedeclared, ast.CompileErrorOperands{text("x")}, header + " " + fmt.Sprintf("'%s' redeclared", "x") + "\n"},
		{ast.CompileErrorCodeStrArithmeticOperator, ast.CompileErrorOperands{text("%")}, header + " " + fmt.Sprintf("operator %s is not allowed on str, strings have no arithmetic operators", "%") + "\n"},
		{ast.CompileErrorCodeStrConcatenation, ast.CompileErrorOperands{text("+")}, header + " str + str is not allowed, use string.Concatenation\n"},
		{ast.CompileErrorCodeStrEqualityOperator, ast.CompileErrorOperands{text("==")}, header + " " + fmt.Sprintf("str %s str is not allowed, use string.EqualityByByteValue or string.EqualityByHeapPointer", "==") + "\n"},
		{ast.CompileErrorCodeStrOrderingOperator, ast.CompileErrorOperands{text("<")}, header + " " + fmt.Sprintf("str %s str is not allowed, use string.OrderingByByteValue", "<") + "\n"},
		{ast.CompileErrorCodeStructFieldDuplicate, ast.CompileErrorOperands{text("x")}, header + " duplicate field x\n"},
		{ast.CompileErrorCodeStructFieldMultiplyDefined, ast.CompileErrorOperands{text("x")}, header + " Multiply defined struct field: x\n"},
		{ast.CompileErrorCodeStructLiteralFieldType, ast.CompileErrorOperands{text("x"), text("S"), text("i32"), text("str")}, header + " " + fmt.Sprintf("field '%s' in struct literal of type '%s' expected argument of type '%s'; '%s' was provided", "x", "S", "i32", "str") + "\n"},
		{ast.CompileErrorCodeMethodMissing, ast.CompileErrorOperands{text("T"), text("Nope")}, header + " type 'T' has no method 'Nope'\n"},
		{ast.CompileErrorCodeDeclarationTooLarge, ast.CompileErrorOperands{text("a")}, header + " 'a' is too large\n"},
		{ast.CompileErrorCodeStructRecursive, ast.CompileErrorOperands{text("T")}, header + " invalid recursive type 'T'\n"},
		{ast.CompileErrorCodeLoopJumpOutsideLoop, ast.CompileErrorOperands{text("break")}, header + " break is not in a loop\n"},
		{ast.CompileErrorCodeSliceArgumentType, ast.CompileErrorOperands{text("append"), text("*[]i32")}, header + " function 'append' expected a slice as input argument; '*[]i32' was provided\n"},
		{ast.CompileErrorCodeGotoLabelMissing, ast.CompileErrorOperands{text("nowhere")}, header + " label 'nowhere' is not defined\n"},
		{ast.CompileErrorCodeSliceElementType, ast.CompileErrorOperands{text("append"), text("fooA"), text("fooB")}, header + " function 'append' expected argument of type 'fooA'; 'fooB' was provided\n"},
		{ast.CompileErrorCodeCallResultCall, ast.CompileErrorOperands{}, header + " the result of a call is not a function\n"},
		{ast.CompileErrorCodeMethodResultMissing, ast.CompileErrorOperands{text("P"), text("show")}, header + " method 'P.show' returns no value\n"},
		{ast.CompileErrorCodeAssignmentCount, ast.CompileErrorOperands{2, 3}, header + " assignment mismatch: 2 variables but 3 values\n"},
		{ast.CompileErrorCodeAssignmentCount, ast.CompileErrorOperands{2, 1}, header + " assignment mismatch: 2 variables but 1 value\n"},
		{ast.CompileErrorCodeArrayLiteralLength, ast.CompileErrorOperands{2, 3}, header + " array literal of length 2 has 3 elements\n"},
		{ast.CompileErrorCodeArrayLiteralLength, ast.CompileErrorOperands{0, 1}, header + " array literal of length 0 has 1 element\n"},
		{ast.CompileErrorCodeStructLiteralFieldRepeated, ast.CompileErrorOperands{text("x")}, header + " duplicate field name 'x' in struct literal\n"},
		{ast.CompileErrorCodeImportGuiBuildMissing, ast.CompileErrorOperands{text("sys/gl")}, header + " package \"sys/gl\" needs a GUI build of cx, build it with make build-gui\n"},
		{ast.CompileErrorCodeLiteralElementType, ast.CompileErrorOperands{text("i32")}, header + " invalid composite literal type 'i32'\n"},
		{ast.CompileErrorCodeStructLiteralFieldNames, ast.CompileErrorOperands{text("Point")}, header + " struct literal of type 'Point' must name its fields\n"},
		{ast.CompileErrorCodeSliceLiteralElementType, ast.CompileErrorOperands{text("U"), text("T")}, header + " cannot use value of type 'U' as type 'T' in slice literal\n"},
		{ast.CompileErrorCodeSyntax, ast.CompileErrorOperands{text("unexpected comma, expected ]")}, header + " syntax error: unexpected comma, expected ]\n"},
		{ast.CompileErrorCodeDereferenceNonPointer, ast.CompileErrorOperands{text("x"), text("i32")}, header + " cannot dereference non-pointer 'x' of type 'i32'\n"},
		{ast.CompileErrorCodeMethodRedeclared, ast.CompileErrorOperands{text("T.m"), int64(file), 20, 13}, header + " method T.m already declared at a.cx:20:13\n"},
		{ast.CompileErrorCodeImportFailed, ast.CompileErrorOperands{text("nope"), text("not found")}, header + " could not import nope (not found)\n"},
		{ast.CompileErrorCodeMethodReceiversMultiple, ast.CompileErrorOperands{}, header + " method has multiple receivers\n"},
		{ast.CompileErrorCodeMethodPointerValue, ast.CompileErrorOperands{text("p"), text("T")}, header + " cannot call pointer method p on T\n"},
		{ast.CompileErrorCodeArrayLiteralElementType, ast.CompileErrorOperands{text("U"), text("T")}, header + " cannot use value of type 'U' as type 'T' in array literal\n"},
		{ast.CompileErrorCodeReturnValueType, ast.CompileErrorOperands{text("bool"), text("i32")}, header + " cannot use value of type 'bool' as type 'i32' in return statement\n"},
		{ast.CompileErrorCodeGlobalTypeUnknown, ast.CompileErrorOperands{text("g")}, header + " cannot infer the type of global 'g' from its value, declare it with a type\n"},
		{ast.CompileErrorCodeInitializationCycle, ast.CompileErrorOperands{text("a"), text("a refers to b, b refers to a")}, header + " initialization cycle for 'a': a refers to b, b refers to a\n"},
		{ast.CompileErrorCodeFunctionResultMissing, ast.CompileErrorOperands{text("none")}, header + " function 'none' returns no value\n"},
		{ast.CompileErrorCodeMultipleValueSingle, ast.CompileErrorOperands{text("two"), text("a i32, b i32")}, header + " multiple-value two() (value of type (a i32, b i32)) in single-value context\n"},
		{ast.CompileErrorCodeShortDeclarationNoNew, ast.CompileErrorOperands{}, header + " no new variables on left side of :=\n"},
		{ast.CompileErrorCodeGlobalUndeclared, ast.CompileErrorOperands{text("f"), text("cfg.Limit"), text("cfg.Limit")}, header + " function 'f' uses global 'cfg.Limit' without declaring it, add global cfg.Limit at the top of its body\n"},
		{ast.CompileErrorCodeGlobalDeclaredUnused, ast.CompileErrorOperands{text("counter"), text("f")}, header + " global 'counter' declared and not used in function 'f'\n"},
		{ast.CompileErrorCodeGlobalDeclarationPlacement, ast.CompileErrorOperands{}, header + " global declarations must be the first statements of a function body\n"},
		{ast.CompileErrorCodeGlobalDeclarationMissing, ast.CompileErrorOperands{text("missing"), text("main")}, header + " 'missing' is not a global of package 'main'\n"},
		{ast.CompileErrorCodeGlobalDeclarationPackageMissing, ast.CompileErrorOperands{text("other"), text("other.Limit")}, header + " package 'other' of global 'other.Limit' is not imported\n"},
		{ast.CompileErrorCodeGlobalDeclarationRepeated, ast.CompileErrorOperands{text("counter")}, header + " global 'counter' declared twice\n"},
		{ast.CompileErrorCodeShadowGlobal, ast.CompileErrorOperands{text("x"), int64(file), 3, 5}, header + " 'x' shadows global declared at a.cx:3:5\n"},
		{ast.CompileErrorCodeShadowImport, ast.CompileErrorOperands{text("os"), int64(file), 3, 8}, header + " 'os' shadows package imported at a.cx:3:8\n"},
		{ast.CompileErrorCodeShadowFunction, ast.CompileErrorOperands{text("f"), int64(file), 9, 6}, header + " 'f' shadows function declared at a.cx:9:6\n"},
		{ast.CompileErrorCodeShadowType, ast.CompileErrorOperands{text("T"), int64(file), 5, 6}, header + " 'T' shadows type declared at a.cx:5:6\n"},
		{ast.CompileErrorCodeShadowVariable, ast.CompileErrorOperands{text("x"), int64(file), 4, 2}, header + " 'x' shadows variable declared at a.cx:4:2\n"},
		{ast.CompileErrorCodeImportMasking, ast.CompileErrorOperands{text("Point"), int64(file), 3, 10}, header + " 'Point' masks the name imported at a.cx:3:10\n"},
		{ast.CompileErrorCodeImportMaskingWarning, ast.CompileErrorOperands{text("Point"), int64(file), 3, 10}, "warning: a.cx:7 'Point' masks the name imported at a.cx:3:10\n"},
		{ast.CompileErrorCodeImportFormInvalid, ast.CompileErrorOperands{text("'a' is listed twice")}, header + " invalid import: 'a' is listed twice\n"},
		{ast.CompileErrorCodeImportNameUnknown, ast.CompileErrorOperands{text("Missing"), text("geometry")}, header + " 'Missing' is not a global, function or type of package 'geometry'\n"},
		{ast.CompileErrorCodeFunctionReferenceInput, ast.CompileErrorOperands{text("glfw.SetKeyboardCallback"), 2, text("str")}, header + " function 'glfw.SetKeyboardCallback' expected a function name as input argument 2; 'str' was provided\n"},
		{ast.CompileErrorCodeMethodReceiverType, ast.CompileErrorOperands{text("i32")}, header + " method receiver must be a struct or a pointer to one; 'i32' was provided\n"},
		{ast.CompileErrorCodeAffordanceInvalid, ast.CompileErrorOperands{text("unknown clause 'expr', expected mem, pkg, fn, var or strct")}, header + " invalid aff literal: unknown clause 'expr', expected mem, pkg, fn, var or strct\n"},
	}

	covered := map[ast.CompileErrorCode]bool{}
	for _, tc := range cases {
		covered[tc.code] = true
		record := ast.CompileErrorRecord{CompileErrorRecordCode: tc.code, CompileErrorRecordFile: file, CompileErrorRecordLine: 7, CompileErrorRecordOperands: tc.operands}
		if got := string(CompileErrorAppend(nil, prgrm, &record)); got != tc.want {
			t.Errorf("code %d: got %q, want %q", tc.code, got, tc.want)
		}
	}
	for code := ast.CompileErrorCodeNil + 1; code < ast.CompileErrorCodeEnd; code++ {
		if !covered[code] {
			t.Errorf("code %d has no case", code)
		}
	}
}

// TestPrinterCompileErrorColumn checks the file:line:column header, which
// leaves out an unknown column.
func TestPrinterCompileErrorColumn(t *testing.T) {
	state := &ast.CxIrState{}
	state.CxIrStateInit()
	prgrm := &ast.CXProgram{CxIrState: state}
	file := prgrm.CXProgramSourceFileIntern("a.cx")
	record := ast.CompileErrorRecord{CompileErrorRecordCode: ast.CompileErrorCodeInvalidExpression, CompileErrorRecordFile: file, CompileErrorRecordLine: 7, CompileErrorRecordColumn: 12}
	if got, want := string(CompileErrorAppend(nil, prgrm, &record)), "error: a.cx:7:12 invalid expression\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	record.CompileErrorRecordColumn = 0
	if got, want := string(CompileErrorAppend(nil, prgrm, &record)), "error: a.cx:7 invalid expression\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestPrinterCompileErrorsOrder checks that the records sort by file, line
// and column, and that the body pass does not record an error of the
// preliminary stage again.
func TestPrinterCompileErrorsOrder(t *testing.T) {
	state := &ast.CxIrState{}
	state.CxIrStateInit()
	prgrm := &ast.CXProgram{CxIrState: state}
	file := prgrm.CXProgramSourceFileIntern("a.cx")
	prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeInvalidExpression, file, 3, 9, ast.CompileErrorOperands{})
	prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeInvalidIndexing, file, 3, 2, ast.CompileErrorOperands{})
	state.CompileErrorList.CompileErrorListPreliminary = len(state.CompileErrorList.CompileErrorListRecords)
	prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeInvalidExpression, file, 3, 5, ast.CompileErrorOperands{})
	prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodeInvalidIndirection, file, 1, 4, ast.CompileErrorOperands{})
	records := state.CompileErrorList.CompileErrorListRecords
	if len(records) != 3 {
		t.Fatalf("got %d records, want 3, the repeated one dropped", len(records))
	}
	pending := append([]ast.CompileErrorRecord(nil), records...)
	printerCompileErrorsSort(pending)
	var got string
	for i := range pending {
		got += string(CompileErrorAppend(nil, prgrm, &pending[i]))
	}
	want := "error: a.cx:1:4 invalid indirection\nerror: a.cx:3:2 invalid indexing\nerror: a.cx:3:9 invalid expression\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
