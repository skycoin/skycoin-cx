//go:build !cxcore || cxcorelibrarynet

package vm

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
)

// MachineNetState is the net runtime of one program run.
type MachineNetState = networkbatch.NetState
