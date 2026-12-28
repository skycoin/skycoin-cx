//go:build cxfx

package graphics

import (
	"image/gif"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	"github.com/skycoin/skycoin-cx/t0-cx-library-glfw"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// The events, pictures and callbacks of one run are not in another run.
func TestFunctionalGraphicsStatePerRun(t *testing.T) {
	first, second := &ast.CXProgram{CxIrState: &ast.CxIrState{}}, &ast.CXProgram{CxIrState: &ast.CxIrState{}}
	EventPush(first, Event{eventType: AppStart})
	KeyboardEventPush(first, ActionPress, 65, 30, 0)
	if events := runStateOf(second).eventsTake(); len(events) != 0 {
		t.Errorf("the second run polls %d events of the first", len(events))
	}
	if events := runStateOf(first).eventsTake(); len(events) != 2 || events[1].key != 65 || events[1].time == 0 {
		t.Errorf("the first run polls %v", events)
	}
	if events := runStateOf(first).eventsTake(); len(events) != 0 {
		t.Errorf("%d events are polled twice", len(events))
	}
	if cxfxGifAdd(first, &gif.GIF{}) != 0 || cxfxGifAdd(second, &gif.GIF{}) != 0 || cxfxCallbackI32I32Add(first, 1) != 0 || cxfxCallbackI32I32Add(second, 1) != 0 {
		t.Error("the first handle of a run is not 0")
	}
	var failure *assert.RunInvariantFailure
	func() {
		defer assert.RunInvariantCatch(func(failed *assert.RunInvariantFailure) { failure = failed })
		cxfxGifGet(second, 1)
	}()
	if failure == nil || second.CxIrState.CxIrStateRunInvariant.RunInvariantStateFailure != failure || first.CxIrState.CxIrStateRunInvariant.RunInvariantStateFailure != nil {
		t.Error("a bad handle does not end its own run only")
	}
}

// Each run counts its windows from 0 and cannot use a window of another run.
func TestFunctionalGraphicsWindowsPerRun(t *testing.T) {
	first, second := &ast.CXProgram{CxIrState: &ast.CxIrState{}}, &ast.CXProgram{CxIrState: &ast.CxIrState{}}
	window := &glfw.Window{}
	if handle := cxfxWindowAdd(first, window); handle != 0 || cxfxWindowGet(first, handle) != window {
		t.Errorf("the first window of a run is %d", handle)
	}
	var failure *assert.RunInvariantFailure
	func() {
		defer assert.RunInvariantCatch(func(failed *assert.RunInvariantFailure) { failure = failed })
		cxfxWindowGet(second, 0)
	}()
	if failure == nil || second.CxIrState.CxIrStateRunInvariant.RunInvariantStateFailure != failure {
		t.Error("the second run gets the window of the first")
	}
}
