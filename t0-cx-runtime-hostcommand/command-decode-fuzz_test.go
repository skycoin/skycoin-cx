package hostcommand

import (
	"bytes"
	"encoding/hex"
	"math"
	"testing"
)

// commandFixture returns a command and a result for the kind at index of
// CommandKindTable. The values cover negative, extreme and zero integers,
// trailing zero slots, empty bytes, and bytes with NUL, CR and LF, so a
// line ending conversion of a fixture file shows.
func commandFixture(index int) (Command, CommandResult) {
	row := CommandKindTable[index]
	command := Command{CommandKind: row.CommandKindRowKind, CommandResource: int64(index) - 3}
	result := CommandResult{CommandResultCode: -int32(index % 3), CommandResultResource: int64(index * 7)}
	for slot := 0; slot < index%(CommandIntegerCount+1); slot++ {
		command.CommandIntegers[slot] = int64(index)*1000003 - int64(slot)*65536
		result.CommandResultIntegers[slot] = -(int64(index) << uint(slot*9))
	}
	switch index {
	case 0:
		command.CommandIntegers = [CommandIntegerCount]int64{math.MaxInt64, math.MinInt64, -1, 1}
		result.CommandResultCode = math.MinInt32
	case 1:
		command.CommandResource = math.MinInt64
		result.CommandResultCode = math.MaxInt32
		result.CommandResultResource = math.MaxInt64
	}
	if index%7 != 0 {
		command.CommandBytes = []byte(row.CommandKindRowName + "/path\r\n")
		result.CommandResultBytes = append([]byte{0, 0xff, '\r', '\n', byte(index)}, row.CommandKindRowGroup...)
	}
	return command, result
}

// commandDecodeRefusedSeeds are encodings the decoder refuses: an unknown
// kind, more integers than a command has, and integers, varints and
// lengths that are not the one encoding CommandAppend writes.
var commandDecodeRefusedSeeds = []string{
	"0000" + "0000000000000000" + "00" + "00",
	"7000" + "0000000000000000" + "00" + "00",
	"6500" + "0000000000000000" + "05" + "0202020202" + "00",
	"6500" + "0000000000000000" + "02" + "0200" + "00",
	"6500" + "0000000000000000" + "01" + "8200" + "00",
	"6500" + "0000000000000000" + "00" + "8000",
	"6500" + "0000000000000000" + "00" + "0561",
	"80808080100000000000000000" + "00" + "00",
}

// FuzzCommandDecode checks that the decoder never panics, that a command
// it accepts has a kind of CommandKindTable and encodes back to the bytes it
// read, so every command has one encoding, and that no shorter prefix of
// those bytes decodes. The seeds hold a command and a result of every kind
// and encodings the decoder refuses.
func FuzzCommandDecode(f *testing.F) {
	for index := range CommandKindTable {
		command, result := commandFixture(index)
		f.Add(CommandAppend(nil, &command))
		f.Add(CommandResultAppend(nil, &result))
	}
	for _, seed := range commandDecodeRefusedSeeds {
		input, err := hex.DecodeString(seed)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		var command Command
		if used, code := CommandDecode(input, &command); code == RecordErrorCodeNone {
			if _, found := CommandKindRowOf(command.CommandKind); !found {
				t.Errorf("command %x has the unknown kind %d", input[:used], command.CommandKind)
			}
			if again := CommandAppend(nil, &command); !bytes.Equal(again, input[:used]) {
				t.Errorf("command %x encodes back as %x", input[:used], again)
			}
			for cut := 0; cut < used; cut++ {
				if _, code := CommandDecode(input[:cut], &command); code == RecordErrorCodeNone {
					t.Errorf("command %x decodes from its first %d bytes", input[:used], cut)
				}
			}
		}
		var result CommandResult
		if used, code := CommandResultDecode(input, &result); code == RecordErrorCodeNone {
			if again := CommandResultAppend(nil, &result); !bytes.Equal(again, input[:used]) {
				t.Errorf("result %x encodes back as %x", input[:used], again)
			}
			for cut := 0; cut < used; cut++ {
				if _, code := CommandResultDecode(input[:cut], &result); code == RecordErrorCodeNone {
					t.Errorf("result %x decodes from its first %d bytes", input[:used], cut)
				}
			}
		}
	})
}
