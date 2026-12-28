package fileprovider

import (
	"testing"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// A read with a target of its count puts the bytes there and nowhere else. A
// target of another length is not used.
func TestFunctionalFileReadTarget(t *testing.T) {
	provider := fileProviderOsMake(t)
	var commandResult hostcommand.CommandResult
	run := func(command hostcommand.Command) {
		provider.ProviderCommandRun(&command, &commandResult)
	}
	run(hostcommand.CommandFileOpenMake([]byte("a"), hostcommand.CommandFileOpenModeReadWrite))
	resource := commandResult.CommandResultResource
	run(hostcommand.CommandFileWriteMake(resource, []byte("hello")))
	run(hostcommand.CommandFileSeekMake(resource, 0, 0))
	target := []byte("........")
	read := hostcommand.CommandFileReadMake(resource, 3)
	read.CommandTarget = target[1:4]
	run(read)
	if string(target) != ".hel...." || &commandResult.CommandResultBytes[0] != &target[1] {
		t.Errorf("target is %q", target)
	}
	read = hostcommand.CommandFileReadMake(resource, 1)
	read.CommandTarget = target
	run(read)
	if string(target) != ".hel...." || string(commandResult.CommandResultBytes) != "l" {
		t.Errorf("a target of another length is %q, result %q", target, commandResult.CommandResultBytes)
	}
	read = hostcommand.CommandFileReadMake(resource, 4)
	read.CommandTarget = target[4:]
	run(read)
	if string(target) != ".helo..." || commandResult.CommandResultCode != int32(sandbox.FileErrorCodeEndOfFile) || commandResult.CommandResultIntegers[0] != 1 {
		t.Errorf("a read over the end gives %q, code %d, count %d", target, commandResult.CommandResultCode, commandResult.CommandResultIntegers[0])
	}
}
