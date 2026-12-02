package hostrecord

import (
	"bytes"
	"io"
	"math"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
)

// commandFixture returns a command and a result for the kind at index of
// CommandKindTable, the fixture of the hostcommand tests. The golden record
// is built from it, so it must give the same values.
func commandFixture(index int) (hostcommand.Command, hostcommand.CommandResult) {
	row := hostcommand.CommandKindTable[index]
	command := hostcommand.Command{CommandKind: row.CommandKindRowKind, CommandResource: int64(index) - 3}
	result := hostcommand.CommandResult{CommandResultCode: -int32(index % 3), CommandResultResource: int64(index * 7)}
	for slot := 0; slot < index%(hostcommand.CommandIntegerCount+1); slot++ {
		command.CommandIntegers[slot] = int64(index)*1000003 - int64(slot)*65536
		result.CommandResultIntegers[slot] = -(int64(index) << uint(slot*9))
	}
	switch index {
	case 0:
		command.CommandIntegers = [hostcommand.CommandIntegerCount]int64{math.MaxInt64, math.MinInt64, -1, 1}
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

func commandEqual(want, got *hostcommand.Command) bool {
	return want.CommandKind == got.CommandKind && want.CommandResource == got.CommandResource && want.CommandIntegers == got.CommandIntegers && bytes.Equal(want.CommandBytes, got.CommandBytes)
}

func commandResultEqual(want, got *hostcommand.CommandResult) bool {
	return want.CommandResultCode == got.CommandResultCode && want.CommandResultResource == got.CommandResultResource && want.CommandResultIntegers == got.CommandResultIntegers && bytes.Equal(want.CommandResultBytes, got.CommandResultBytes)
}

func TestRecordWriterEntryAllocatesNothing(t *testing.T) {
	command, result := commandFixture(5)
	writer, problem := RecordWriterNew(io.Discard, RecordHeader{})
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	for class := hostcommand.CommandClassPure; class <= hostcommand.CommandClassOutput; class++ {
		writer.EntryWrite(1, class, &command, &result)
	}
	allocations := testing.AllocsPerRun(100, func() {
		writer.EntryWrite(7, hostcommand.CommandClassHostState, &command, &result)
		writer.EntryWrite(8, hostcommand.CommandClassPure, &command, &result)
	})
	if allocations != 0 {
		t.Errorf("RecordWriter.EntryWrite allocates %v times", allocations)
	}
}

// FuzzRecordRead checks that RecordRead never panics, and that a record it
// accepts encodes back to its bytes and passes RecordVerify when unsigned.
func FuzzRecordRead(f *testing.F) {
	content, _ := recordFixtureWrite(f, cipher.SecKey{})
	f.Add(content)
	_, secretKey := recordFixtureKeys()
	signed, _ := recordFixtureWrite(f, secretKey)
	f.Add(signed)
	f.Fuzz(func(t *testing.T, input []byte) {
		record, problem := RecordRead(input)
		if problem != nil {
			return
		}
		if again, _ := RecordBytes(record); !bytes.Equal(again, input) {
			t.Errorf("a record of %d bytes encodes back as %d bytes", len(input), len(again))
		}
		if !record.RecordSigned {
			if problem := RecordVerify(record, cipher.PubKey{}); problem != nil {
				t.Errorf("a record that reads does not verify: %s", problem.RecordErrorMessage)
			}
		}
	})
}
