package hostcommand

import (
	"bytes"
	"testing"
)

// FuzzCommandDecode checks that the decoder never panics and that a command
// it accepts encodes back to the bytes it read, so every command has one
// encoding.
func FuzzCommandDecode(f *testing.F) {
	for index := range CommandKindTable {
		command, result := commandFixture(index)
		f.Add(CommandAppend(nil, &command))
		f.Add(CommandResultAppend(nil, &result))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		var command Command
		if used, code := CommandDecode(input, &command); code == RecordErrorCodeNone {
			if again := CommandAppend(nil, &command); !bytes.Equal(again, input[:used]) {
				t.Errorf("command %x encodes back as %x", input[:used], again)
			}
		}
		var result CommandResult
		if used, code := CommandResultDecode(input, &result); code == RecordErrorCodeNone {
			if again := CommandResultAppend(nil, &result); !bytes.Equal(again, input[:used]) {
				t.Errorf("result %x encodes back as %x", input[:used], again)
			}
		}
	})
}
