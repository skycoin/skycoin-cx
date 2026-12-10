package main

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// llvmRow is one scalar image opcode and the definition row it lowers from.
type llvmRow struct {
	ident     irOpcodeName
	row       opcodetable.OpcodeDefinition
	operation cxOperationName
	operand   valuetypes.Code
	// output is the type of the one output, UNDEFINED for none.
	output valuetypes.Code
	// conversion is a row named from.to.
	conversion bool
}
