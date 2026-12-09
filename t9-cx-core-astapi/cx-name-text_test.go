package astapi_test

import (
	"slices"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
	"github.com/skycoin/skycoin-cx/t8-cx-compiler-fullparsing"
	"github.com/skycoin/skycoin-cx/t9-cx-core-astapi"
)

// Each name given to the API is the name of what it adds, and a name that
// was never added finds nothing.
func TestFunctionalASTAPINames(t *testing.T) {
	fullparsing.CXCoreInit()
	cxprogram := libraries.ProgramMake()
	libraries.PackagesRegister(cxprogram)
	if err := astapi.EmptyPackageAdd(cxprogram, "main"); err != nil {
		t.Fatal(err)
	}
	if err := astapi.PackageEmptyFunctionAdd(cxprogram, "main", "TestFunction"); err != nil {
		t.Fatal(err)
	}
	if err := astapi.FunctionNativeInputAdd(cxprogram, "main", "TestFunction", "inputOne", valuetypes.I32); err != nil {
		t.Fatal(err)
	}
	if err := astapi.FunctionNativeOutputAdd(cxprogram, "main", "TestFunction", "outputOne", valuetypes.I16); err != nil {
		t.Fatal(err)
	}

	if packageNames := astapi.PackagesNameListGet(cxprogram); !slices.Contains(packageNames, "main") {
		t.Errorf("package names %q, want main among them", packageNames)
	}
	pkg, err := astapi.PackageFind(cxprogram, "main")
	if err != nil || cxprogram.CXProgramNameText(pkg.NameGid) != "main" {
		t.Fatalf("PackageFind(main) = %v, %v", pkg, err)
	}
	fn, err := astapi.FunctionFind(cxprogram, "TestFunction")
	if err != nil || cxprogram.CXProgramNameText(fn.NameGid) != "TestFunction" {
		t.Fatalf("FunctionFind(TestFunction) = %v, %v", fn, err)
	}
	signatureNames := func(indexes []ast.CXTypeSignatureIndex) []ast.CXNameText {
		var names []ast.CXNameText
		for _, index := range indexes {
			names = append(names, cxprogram.CXProgramNameText(cxprogram.CXTypeSignatureFromArrayGet(index).NameGid))
		}
		return names
	}
	if inputNames := signatureNames(fn.InputsGet(cxprogram)); !slices.Equal(inputNames, []ast.CXNameText{"inputOne"}) {
		t.Errorf("inputs %q, want inputOne", inputNames)
	}
	if outputNames := signatureNames(fn.OutputsGet(cxprogram)); !slices.Equal(outputNames, []ast.CXNameText{"outputOne"}) {
		t.Errorf("outputs %q, want outputOne", outputNames)
	}

	if err := astapi.FunctionNativeExpressionAdd(cxprogram, "TestFunction", opcodetable.OpAdd); err != nil {
		t.Fatal(err)
	}
	if err := astapi.ExpressionNativeInputAdd(cxprogram, "main", "TestFunction", "y", valuetypes.I16, 1); err != nil {
		t.Fatal(err)
	}
	if err := astapi.ExpressionNativeOutputAdd(cxprogram, "main", "TestFunction", "z", valuetypes.I16, 1); err != nil {
		t.Fatal(err)
	}
	expression, err := fn.ExpressionByLineGet(cxprogram, 1)
	if err != nil {
		t.Fatal(err)
	}
	operator, err := cxprogram.CXAtomicOpGet(expression.Index)
	if err != nil {
		t.Fatal(err)
	}
	if inputNames := signatureNames(operator.InputsGet(cxprogram)); !slices.Equal(inputNames, []ast.CXNameText{"y"}) {
		t.Errorf("expression inputs %q, want y", inputNames)
	}
	if outputNames := signatureNames(operator.OutputsGet(cxprogram)); !slices.Equal(outputNames, []ast.CXNameText{"z"}) {
		t.Errorf("expression outputs %q, want z", outputNames)
	}
	if _, err := astapi.FunctionAccessibleArgsByTypeGet(cxprogram, "missingPackage", "TestFunction", valuetypes.I16); err == nil {
		t.Error("FunctionAccessibleArgsByTypeGet(missingPackage) found the package")
	}
	if err := astapi.ExpressionNativeInputAdd(cxprogram, "missingPackage", "TestFunction", "w", valuetypes.I16, 1); err == nil {
		t.Error("ExpressionNativeInputAdd(missingPackage) found the package")
	}
	if err := astapi.ExpressionNativeOutputAdd(cxprogram, "missingPackage", "TestFunction", "w", valuetypes.I16, 1); err == nil {
		t.Error("ExpressionNativeOutputAdd(missingPackage) found the package")
	}
	if err := astapi.ExpressionLiteralInputAdd(cxprogram, "missingPackage", "TestFunction", []byte{1, 0}, valuetypes.I16, 1); err == nil {
		t.Error("ExpressionLiteralInputAdd(missingPackage) found the package")
	}

	if _, err := astapi.PackageFind(cxprogram, "missingPackage"); err == nil {
		t.Error("PackageFind(missingPackage) found a package")
	}
	if _, err := astapi.FunctionFind(cxprogram, "inputOne"); err == nil {
		t.Error("FunctionFind(inputOne) found a function")
	}
	if err := astapi.PackageFunctionRemove(cxprogram, "main", "TestFunction"); err != nil {
		t.Fatal(err)
	}
	if _, err := astapi.FunctionFind(cxprogram, "TestFunction"); err == nil {
		t.Error("FunctionFind(TestFunction) found the function after PackageFunctionRemove")
	}
}
