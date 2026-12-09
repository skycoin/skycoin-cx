package main

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// The opcode table is compiled into the generator and no row of it breaks
// these rules, so -check never reaches the refusals.
func TestUnreachableAssertInlineCaseRefusals(t *testing.T) {
	for _, test := range []struct {
		row  opcodetable.OpcodeDefinition
		call goFunctionText
	}{
		{opcodetable.OpcodeDefinition{BuiltinName: "past the inputs", Inputs: "i32"}, "f(%1)"},
		{opcodetable.OpcodeDefinition{BuiltinName: "a str input", Inputs: "str"}, "f(%0)"},
		{opcodetable.OpcodeDefinition{BuiltinName: "two outputs", Outputs: "i32 i32"}, "f()"},
		{opcodetable.OpcodeDefinition{BuiltinName: "a slice output", Outputs: "[]i32"}, "f()"},
	} {
		if _, err := inlineCase(test.row, test.call); err == nil {
			t.Errorf("%s: no error", test.row.BuiltinName)
		}
	}
}
