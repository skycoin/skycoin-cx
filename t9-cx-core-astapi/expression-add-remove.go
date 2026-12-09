package astapi

import (
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// FunctionNativeExpressionAdd adds a native
// expression to a function in cx program.
//
// The inputs are
// cxprogram - in the form of cxast.CXProgram.
// functionName - the name of the function where the expression is located.
// expressionType - the type of the expression to add.
//
// Example:
// We have this CX Program:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//
// We use FunctionNativeExpressionAdd(cxprogram, "TestFunction", cxconstants.OpAdd).
// The Result will be:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//	        0.- Expression: add()
//
// Note the new expression add() added in TestFunction.
func FunctionNativeExpressionAdd(cxprogram *ast.CXProgram, functionName ast.CXNameText, expressionType int) error {
	// OBJMODEL: state.CXExpressionMng.CXExpressionAlloc(), phase 4 #346.
	// Now a constructor call, site S1591.
	expCXLine := ast.CXLineExpressionMake(cxprogram, ast.SourceFileGidNil, -1, stringpool.StringGidNil)
	// OBJMODEL: state.CXExpressionMng.CXExpressionAlloc(), phase 4 #346.
	// Now a constructor call, site S1592.
	exp := ast.AtomicOperatorExpressionMake(cxprogram, ast.NativeFunctionOf(cxprogram, expressionType))

	cxAtomicOp, _, err := cxprogram.OperationGet(exp)
	if err != nil {
		return err
	}

	callee := cxprogram.CxIrState.CxIrStateFunctionGetOrNil(cxAtomicOp.Callee)
	callee.NameGid = cxprogram.CXProgramNameIntern(ast.CXNameText(ast.NativeNames.NativeNameIndexCodeText(expressionType)))

	fn, err := FunctionFind(cxprogram, functionName)
	if err != nil {
		return err
	}

	fn.ExpressionAdd(cxprogram, expCXLine)
	fn.ExpressionAdd(cxprogram, exp)
	return nil
}

// FunctionExpressionRemove removes an expression from function in cx program.
//
// The inputs are
// cxprogram - in the form of cxast.CXProgram.
// functionName - the name of the function where the expression is located.
// expressionIndex - the index of the expression to be removed
//
// Example:
// We have this CX Program:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//	        0.- Expression: add()
//
// We use FunctionExpressionRemove(cxprogram, "TestFunction", 0).
// The Result will be:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//
// Note the add() expression was removed.
func FunctionExpressionRemove(cxprogram *ast.CXProgram, functionName ast.CXNameText, expressionIndex int) error {
	fn, err := FunctionFind(cxprogram, functionName)
	if err != nil {
		return err
	}

	// OBJMODEL: state.CXExpressionMng.CXExpressionRelease(gid), phase 4 #346.
	// Now a release, site S1594.
	fn.ExpressionRemove(expressionIndex)
	return nil
}

// FunctionNativeExpressionAddAtLine adds a native expression
// at expression index N of a function in cx program.
//
// The inputs are
// cxprogram - in the form of cxast.CXProgram.
// functionName - the name of the function where the expression is located.
// expressionType - the type of the expression to add.
// expressionIndex - the index where the expression is to be added.
//
// Example:
// We have this CX Program:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//	        0.- Expression: add()
//	        1.- Expression: div()
//
// We use FunctionNativeExpressionAddAtLine(cxprogram, "TestFunction", cxconstants.OpSub, 1).
// The Result will be:
// 0.- Package: main
//
//	Functions
//	    0.- Function: TestFunction (inputOne i32) (outputOne i16)
//	        0.- Expression: add()
//	        1.- Expression: sub()
//	        2.- Expression: div()
//
// Note the new expression sub() is added at index 1.
func FunctionNativeExpressionAddAtLine(cxprogram *ast.CXProgram, functionName ast.CXNameText, expressionType, expressionIndex int) error {
	// OBJMODEL: state.CXExpressionMng.CXExpressionAlloc(), phase 4 #346.
	// Now a constructor call, site S1595.
	expCXLine := ast.CXLineExpressionMake(cxprogram, ast.SourceFileGidNil, -1, stringpool.StringGidNil)
	// OBJMODEL: state.CXExpressionMng.CXExpressionAlloc(), phase 4 #346.
	// Now a constructor call, site S1596.
	exp := ast.AtomicOperatorExpressionMake(cxprogram, ast.NativeFunctionOf(cxprogram, expressionType))

	cxAtomicOp, _, err := cxprogram.OperationGet(exp)
	if err != nil {
		return err
	}

	callee := cxprogram.CxIrState.CxIrStateFunctionGetOrNil(cxAtomicOp.Callee)
	callee.NameGid = cxprogram.CXProgramNameIntern(ast.CXNameText(ast.NativeNames.NativeNameIndexCodeText(expressionType)))
	fn, err := FunctionFind(cxprogram, functionName)
	if err != nil {
		return err
	}

	fn.ExpressionByLineNumberAdd(cxprogram, expCXLine, expressionIndex)
	fn.ExpressionByLineNumberAdd(cxprogram, exp, expressionIndex+1)
	return nil
}
