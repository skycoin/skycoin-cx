package objmodel

import (
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
)

// gidTestCases are the calls that must end the run, by a part of the failure.
var gidTestCases = map[string]func(run *assert.RunInvariantState){
	"Gid type tag 0x0":                      func(run *assert.RunInvariantState) { GidCompose(run, 0, 1, 0) },
	"Gid type tag 0x80":                     func(run *assert.RunInvariantState) { GidCompose(run, 0x80, 1, 0) },
	"Gid generation 0x0":                    func(run *assert.RunInvariantState) { GidCompose(run, 1, 0, 0) },
	"Gid generation 0xffffff":               func(run *assert.RunInvariantState) { GidCompose(run, 1, GidGenerationLast, 0) },
	"CXProgram Gid 0x0 is nil or negative":  func(run *assert.RunInvariantState) { GidAssertFailure(run, GidNil, 1, 4) },
	"CXProgram Gid -0x5 is nil or negative": func(run *assert.RunInvariantState) { GidAssertFailure(run, -5, 1, 4) },
	"has type tag 0x2, want 0x1":            func(run *assert.RunInvariantState) { GidAssertFailure(run, GidCompose(run, 2, 1, 0), 1, 4) },
	"has index 4, Cap is 4":                 func(run *assert.RunInvariantState) { GidAssertFailure(run, GidCompose(run, 1, 1, 4), 1, 4) },
}

func TestUnreachableAssertGid(t *testing.T) {
	for want, gidCall := range gidTestCases {
		t.Run(want, func(t *testing.T) {
			run := &assert.RunInvariantState{}
			func() {
				defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {})
				gidCall(run)
			}()
			if run.RunInvariantStateFailure == nil || !strings.Contains(run.RunInvariantStateFailure.Error(), want) {
				t.Errorf("the failure is %v, want %q", run.RunInvariantStateFailure, want)
			}
		})
	}
}
