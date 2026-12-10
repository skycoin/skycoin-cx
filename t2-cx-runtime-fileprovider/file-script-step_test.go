package fileprovider

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
)

// fileScriptStep is one command of the script. fileScriptStepResource is the
// index of the earlier step whose result resource is the handle, so the
// script does not depend on the handles other tests hold.
type fileScriptStep struct {
	fileScriptStepCommand  hostcommand.Command
	fileScriptStepResource int
}
