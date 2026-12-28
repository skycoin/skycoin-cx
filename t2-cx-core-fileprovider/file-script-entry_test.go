package fileprovider

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
)

// fileScriptEntry is one step as it ran, with the handles numbered by the
// step that opened them.
type fileScriptEntry struct {
	fileScriptEntryCommand hostcommand.Command
	fileScriptEntryResult  hostcommand.CommandResult
}
