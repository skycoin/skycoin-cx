package ast

import (
	"testing"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

func TestUnreachableAssertSourceFileMng(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	objmodelTestRunInvariant(t, &state.CxIrStateRunInvariant, "SourceFile Gid", func() {
		state.SourceFileMng.SourceFilePath(SourceFileGid(gidtag.GidOfSlot(uint8(SourceFileGidTypeTag), objmodel.GidGenerationFirst, 3)))
	})
}
