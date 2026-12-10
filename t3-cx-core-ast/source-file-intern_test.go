package ast

import (
	"testing"

	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

func TestUnreachableAssertSourceFileMngAssertChild(t *testing.T) {
	if objmodelTestCaseName() != "path of an unknown file" {
		t.Skip("subprocess only")
	}
	var state CxIrState
	state.CxIrStateInit()
	state.SourceFileMng.SourceFilePath(SourceFileGid(objmodel.GidCompose(SourceFileGidTypeTag, objmodel.GidGenerationFirst, 3)))
	t.Fatal("returned after a failed assert")
}

func TestUnreachableAssertSourceFileMngAssert(t *testing.T) {
	objmodelTestAssertSubprocess(t, "TestUnreachableAssertSourceFileMngAssertChild", "path of an unknown file", "SourceFile Gid")
}
