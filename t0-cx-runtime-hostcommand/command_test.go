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

func TestCommandKindTable(t *testing.T) {
	names := map[CommandKindRecordName]bool{}
	for index, row := range CommandKindTable {
		if index > 0 && row.CommandKindRowKind <= CommandKindTable[index-1].CommandKindRowKind {
			t.Errorf("%s (%d) is not in number order", row.CommandKindRowName, row.CommandKindRowKind)
		}
		if names[row.CommandKindRowName] {
			t.Errorf("name %s is listed twice", row.CommandKindRowName)
		}
		names[row.CommandKindRowName] = true
		if !CommandClassValid(row.CommandKindRowClass) {
			t.Errorf("%s has class %d", row.CommandKindRowName, row.CommandKindRowClass)
		}
		if found, ok := CommandKindRowOf(row.CommandKindRowKind); !ok || found != row {
			t.Errorf("CommandKindRowOf(%d) = %v, %v", row.CommandKindRowKind, found, ok)
		}
	}
	for _, kind := range []CommandKind{0, 100, 112, 1002, math.MaxUint16} {
		if _, ok := CommandKindRowOf(kind); ok {
			t.Errorf("CommandKindRowOf(%d) finds a row", kind)
		}
	}
}

func TestCommandRoundTripEveryKind(t *testing.T) {
	for index, row := range CommandKindTable {
		command, result := commandFixture(index)
		encoded := CommandAppend(nil, &command)
		var decoded Command
		used, code := CommandDecode(append(encoded, 0xee), &decoded)
		if code != RecordErrorCodeNone || used != len(encoded) {
			t.Fatalf("%s: CommandDecode = %d, %d, want %d, 0", row.CommandKindRowName, used, code, len(encoded))
		}
		if !commandEqual(&command, &decoded) {
			t.Errorf("%s: decoded %+v, want %+v", row.CommandKindRowName, decoded, command)
		}
		encodedResult := CommandResultAppend(nil, &result)
		var decodedResult CommandResult
		used, code = CommandResultDecode(append(encodedResult, 0xee), &decodedResult)
		if code != RecordErrorCodeNone || used != len(encodedResult) {
			t.Fatalf("%s: CommandResultDecode = %d, %d, want %d, 0", row.CommandKindRowName, used, code, len(encodedResult))
		}
		if !commandResultEqual(&result, &decodedResult) {
			t.Errorf("%s: decoded %+v, want %+v", row.CommandKindRowName, decodedResult, result)
		}
		for cut := 0; cut < len(encoded); cut++ {
			if _, code := CommandDecode(encoded[:cut], &decoded); code == RecordErrorCodeNone {
				t.Errorf("%s: a command cut to %d bytes decodes", row.CommandKindRowName, cut)
			}
		}
		for cut := 0; cut < len(encodedResult); cut++ {
			if _, code := CommandResultDecode(encodedResult[:cut], &decodedResult); code == RecordErrorCodeNone {
				t.Errorf("%s: a result cut to %d bytes decodes", row.CommandKindRowName, cut)
			}
		}
	}
}

// TestCommandEncodingLayout pins the layout of docs/Sandbox.md section 2.
func TestCommandEncodingLayout(t *testing.T) {
	command := Command{CommandKind: CommandKindFileOpen, CommandResource: -2, CommandIntegers: [CommandIntegerCount]int64{1, -65}, CommandBytes: []byte("a\r\n")}
	want := "6500" + "feffffffffffffff" + "02" + "02" + "8101" + "03" + "610d0a"
	if got := hex.EncodeToString(CommandAppend(nil, &command)); got != want {
		t.Errorf("command encodes as %s, want %s", got, want)
	}
	result := CommandResult{CommandResultCode: -1, CommandResultResource: 3}
	want = "01" + "0300000000000000" + "00" + "00"
	if got := hex.EncodeToString(CommandResultAppend(nil, &result)); got != want {
		t.Errorf("result encodes as %s, want %s", got, want)
	}
}

func TestCommandDecodeRefusesOtherEncodings(t *testing.T) {
	for name, input := range map[string]string{
		"kind 0":                  "0000" + "0000000000000000" + "00" + "00",
		"kind 112":                "7000" + "0000000000000000" + "00" + "00",
		"five integers":           "6500" + "0000000000000000" + "05" + "0202020202" + "00",
		"a trailing zero integer": "6500" + "0000000000000000" + "02" + "0200" + "00",
		"a long integer varint":   "6500" + "0000000000000000" + "01" + "8200" + "00",
		"a long length varint":    "6500" + "0000000000000000" + "00" + "8000",
		"a length past the end":   "6500" + "0000000000000000" + "00" + "0561",
	} {
		input, err := hex.DecodeString(input)
		if err != nil {
			t.Fatal(err)
		}
		var command Command
		if _, code := CommandDecode(input, &command); code == RecordErrorCodeNone {
			t.Errorf("%s: decodes", name)
		}
	}
	var result CommandResult
	outside, err := hex.DecodeString("80808080100000000000000000" + "00" + "00")
	if err != nil {
		t.Fatal(err)
	}
	if _, code := CommandResultDecode(outside, &result); code != RecordErrorCodeResultCode {
		t.Errorf("a result code outside int32 gives %d", code)
	}
}

func TestCommandEncodingAllocatesNothing(t *testing.T) {
	command, result := commandFixture(5)
	buffer := make([]byte, 0, 256)
	encoded := CommandAppend(nil, &command)
	encodedResult := CommandResultAppend(nil, &result)
	var decoded Command
	var decodedResult CommandResult
	allocations := testing.AllocsPerRun(100, func() {
		buffer = CommandAppend(buffer[:0], &command)
		buffer = CommandResultAppend(buffer, &result)
		CommandDecode(encoded, &decoded)
		CommandResultDecode(encodedResult, &decodedResult)
	})
	if allocations != 0 {
		t.Errorf("encode and decode allocate %v times", allocations)
	}
}

func commandEqual(want, got *Command) bool {
	return want.CommandKind == got.CommandKind && want.CommandResource == got.CommandResource && want.CommandIntegers == got.CommandIntegers && bytes.Equal(want.CommandBytes, got.CommandBytes)
}

func commandResultEqual(want, got *CommandResult) bool {
	return want.CommandResultCode == got.CommandResultCode && want.CommandResultResource == got.CommandResultResource && want.CommandResultIntegers == got.CommandResultIntegers && bytes.Equal(want.CommandResultBytes, got.CommandResultBytes)
}
