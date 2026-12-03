package libraries

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// Every opcode name sits on its live row of OpcodeLifecycleTable, and no
// deprecated number has a handler or a name.
func TestOpcodeNamesMatchLifecycleTable(t *testing.T) {
	// OBJMODEL: state.CXProgramMng.CXProgramAlloc(), phase 4 #371.
	// Now a constructor call, site S1465.
	prgrm := ProgramMake()
	PackagesRegister(prgrm)

	for _, entry := range ast.NativeNames.NativeNameIndexAll() {
		code, name := entry.NativeNameEntryCode, entry.NativeNameEntryText
		if code < 0 || !ast.NativeLinked(code) {
			continue
		}
		row, found := opcodetable.OpcodeLifecycleLiveByNumber(code)
		if !found || string(row.BuiltinName) != name || nativeCode(name) != code {
			t.Errorf("opcode %d %q is not its live table row", code, name)
		}
	}
	for _, row := range opcodetable.OpcodeLifecycleTable {
		if row.VersionDeprecated == 0 {
			continue
		}
		if opcodetable.OpcodeNameOf(row.Number) != "" || opcodetable.OpcodeHandled(row.Number) {
			t.Errorf("deprecated opcode %d %q has a name or a handler", row.Number, row.BuiltinName)
		}
		// A name may come back only on a live opcode added after the
		// deprecation, as os.Open did when the file library became opcodes
		// (D119).
		if live, found := opcodetable.OpcodeLifecycleLiveByName(row.BuiltinName); found && live.VersionAdded > row.VersionDeprecated {
			continue
		}
		if entry, found := ast.NativeNames.NativeNameIndexText(string(row.BuiltinName)); found && entry.NativeNameEntryCode >= 0 {
			t.Errorf("deprecated opcode name %q is opcode %d", row.BuiltinName, entry.NativeNameEntryCode)
		}
	}
	if got := nativeCode("string.EqualityByByteValue"); got != 586 {
		t.Errorf("string.EqualityByByteValue is %d, want 586", got)
	}
	if got := nativeCode("ptr.uneq"); got != 590 {
		t.Errorf("ptr.uneq is %d, want 590", got)
	}
	if got := nativeCode("LibraryCall"); got != 0 {
		t.Errorf("LibraryCall has the name code %d, want none", got)
	}
}

// Every live function of a linked library is named under its key and has a
// native made from its signature, and every linked library key is a live
// library function. The library switches report false for a number without
// a definition row.
func TestLibraryFunctionsMatchLifecycleTable(t *testing.T) {
	// OBJMODEL: state.CXProgramMng.CXProgramAlloc(), phase 4 #371.
	// Now a constructor call, as in TestOpcodeNamesMatchLifecycleTable.
	prgrm := ProgramMake()
	PackagesRegister(prgrm)

	for _, row := range opcodetable.LibraryFunctionLifecycleTable {
		key := ast.LibraryFunctionKey(row.LibraryNumber, row.Number)
		live := row.VersionDeprecated == 0 && ast.LibraryLinked(row.LibraryNumber)
		named := nativeCode(string(row.BuiltinName)) == key && ast.NativeNames.NativeNameIndexCodeText(key) == string(row.BuiltinName) && ast.LibraryFunctionLinked(row.LibraryNumber, row.Number)
		if live != named {
			t.Errorf("library %d function %d %q: live and linked %v, named %v", row.LibraryNumber, row.Number, row.BuiltinName, live, named)
		}
		native := ast.NativeFunctionOf(prgrm, key)
		signature := opcodetable.LibraryFunctionSignatureOf(row.LibraryNumber, row.Number)
		if live && (native == nil || native.Opcode != opcodetable.OpLibraryCall || native.LibraryNumber != row.LibraryNumber || native.LibraryFunctionNumber != row.Number || len(native.Inputs) != len(signature.LibraryFunctionSignatureInputs()) || len(native.Outputs) != len(signature.LibraryFunctionSignatureOutputs())) {
			t.Errorf("library %d function %d %q: native %+v", row.LibraryNumber, row.Number, row.BuiltinName, native)
		}
		if !live && native != nil {
			t.Errorf("library %d function %d %q: native %+v without a live linked row", row.LibraryNumber, row.Number, row.BuiltinName, native)
		}
		if row.VersionDeprecated != 0 && ast.LibraryLinked(row.LibraryNumber) && ast.LibraryDispatches[row.LibraryNumber](prgrm, row.Number, nil, nil) {
			t.Errorf("library %d function %d %q: deprecated, ran in the switch", row.LibraryNumber, row.Number, row.BuiltinName)
		}
	}
	for library := 1; library < opcodetable.LibraryCount; library++ {
		if !ast.LibraryLinked(library) {
			continue
		}
		for _, function := range []int{0, opcodetable.LibraryFunctionTableSize} {
			if ast.LibraryDispatches[library](prgrm, function, nil, nil) {
				t.Errorf("library %d function %d ran in the switch", library, function)
			}
		}
	}
	for _, entry := range ast.NativeNames.NativeNameIndexAll() {
		code, name := entry.NativeNameEntryCode, entry.NativeNameEntryText
		if code >= 0 || !ast.NativeLinked(code) {
			continue
		}
		library, function := opcodetable.LibraryFunctionKeyParts(code)
		if row, found := opcodetable.LibraryFunctionLiveByNumber(library, function); !found || string(row.BuiltinName) != name {
			t.Errorf("key %d %q is not a live library function", code, name)
		}
	}
}

// NativeFunctionOf makes the natives of OpcodeDefinitionTable from their
// signatures, and the switch reports false for an opcode without a handler.
func TestOpcodeNativesAndDispatch(t *testing.T) {
	// OBJMODEL: state.CXProgramMng.CXProgramAlloc(), phase 4 #371.
	// Now a constructor call, as in TestOpcodeNamesMatchLifecycleTable.
	prgrm := ProgramMake()
	PackagesRegister(prgrm)

	for _, row := range opcodetable.OpcodeDefinitionTable {
		if !opcodetable.OpcodeLinked(row.Number) {
			continue
		}
		native := ast.NativeFunctionOf(prgrm, row.Number)
		signature := opcodetable.OpcodeSignatureOf(row.Number)
		if native == nil || native.Opcode != row.Number || len(native.Inputs) != len(signature.OpcodeSignatureInputs()) || len(native.Outputs) != len(signature.OpcodeSignatureOutputs()) {
			t.Errorf("opcode %d %q: native %+v", row.Number, row.BuiltinName, native)
		}
	}
	compile := ast.NativeFunctionOf(prgrm, nativeCode("regexp.Compile"))
	if opcodetable.OpcodeLinked(nativeCode("regexp.Compile")) && (compile.Outputs[0].Type != valuetypes.STRUCT || prgrm.CXProgramNameText(compile.Outputs[0].Name) != "r") {
		t.Errorf("regexp.Compile returns %+v", compile.Outputs[0])
	}
	for _, code := range []int{0, opcodetable.OpJmpEq, opcodetable.OpAdd, opcodetable.OpLibraryCall, 4096} {
		if ast.OpcodeDispatch(prgrm, code, nil, nil) {
			t.Errorf("opcode %d ran in the switch", code)
		}
	}
	if opcodetable.OpcodeOperatorOf(valuetypes.I32, opcodetable.OpAdd) != nativeCode("i32.add") {
		t.Errorf("i32 add is not i32.add")
	}
}

// nativeCode returns the code of the linked built-in name, or 0.
func nativeCode(name string) int {
	entry, _ := ast.NativeNames.NativeNameIndexText(name)
	return entry.NativeNameEntryCode
}
