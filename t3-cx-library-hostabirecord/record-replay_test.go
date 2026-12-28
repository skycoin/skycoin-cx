package hostabirecord

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	hostabilive "github.com/skycoin/skycoin-cx/t2-cx-library-hostabilive"
)

// recordTestRun runs count commands test_sum-product and buffer_create on host.
func recordTestRun(host hostabi.CommandHost, count int) bool {
	state := hostabi.ProgramStateMake(host, 8)
	memory := make([]byte, 8+hostabi.BufferMemorySizeBytes)
	for index := range count {
		commandType, offset := hostabi.CommandTypeTestSumProduct, hostabi.TestSumProductFirstNumberOffset
		if index%2 == 1 {
			commandType, offset = hostabi.CommandTypeBufferCreate, hostabi.BufferCreateByteCountOffset
		}
		command, _ := state.ProgramStateCommandTake(commandType, 0)
		command.CommandFieldSet(offset, int64(index))
		if commandType == hostabi.CommandTypeTestSumProduct {
			command.CommandFieldSet(hostabi.TestSumProductSecondNumberOffset, 3)
		}
		if !state.ProgramStateCommandRun(command, memory) {
			return false
		}
		state.ProgramStateCommandsReclaim()
	}
	return true
}

func recordTestMake(t *testing.T, count int) []byte {
	t.Helper()
	var record bytes.Buffer
	host := RecordHostMake(hostabilive.LiveHostMake(nil, nil), &record)
	if !recordTestRun(host, count) {
		t.Fatal("the recorded run ended")
	}
	if err := host.RecordHostEnd(); err != nil {
		t.Fatal(err)
	}
	return record.Bytes()
}

func TestFunctionalReplayCommandCount(t *testing.T) {
	// 10000 commands are more than one write of the recorder.
	for _, count := range []int{0, 1, 10000} {
		record := recordTestMake(t, count)
		for _, replay := range []struct {
			count int
			want  string
		}{{count, ""}, {count + 1, "the record has its end"}, {count - 1, "before the record"}} {
			if replay.count < 0 {
				continue
			}
			host, err := ReplayHostMake(hostabilive.LiveHostMake(nil, nil), record)
			if err != nil {
				t.Fatal(err)
			}
			completed := recordTestRun(host, replay.count)
			err = host.ReplayHostEnd()
			if completed != (replay.count <= count) || (err == nil) != (replay.want == "") || err != nil && !strings.Contains(err.Error(), replay.want) {
				t.Errorf("a replay of %d commands on a record of %d: completed %v, %v", replay.count, count, completed, err)
			}
		}
	}
}

// Every shorter record is refused, and a changed one is refused or stops the
// replay without a panic.
func TestFunctionalReplayRecordDamaged(t *testing.T) {
	record := recordTestMake(t, 3)
	for size := range record {
		if _, err := ReplayHostMake(nil, record[:size]); err == nil {
			t.Errorf("%d of %d bytes are accepted", size, len(record))
		}
	}
	for index := range record {
		damaged := bytes.Clone(record)
		damaged[index] ^= 0x81
		host, err := ReplayHostMake(hostabilive.LiveHostMake(nil, nil), damaged)
		if err != nil {
			continue
		}
		recordTestRun(host, 3)
		if host.ReplayHostEnd() == nil {
			t.Errorf("a change of byte %d goes unnoticed", index)
		}
	}
	read := binary.LittleEndian.AppendUint16([]byte(recordHeader), uint16(hostabi.CommandTypeFileBytesRead))
	read = binary.LittleEndian.AppendUint64(append(read, make([]byte, recordEntryHeaderSizeBytes-recordEntryTypeSizeBytes)...), 1<<62)
	if _, err := ReplayHostMake(nil, read); err == nil {
		t.Error("a read of more bytes than the record has is accepted")
	}
}

type recordTestWriterFull struct{}

func (recordTestWriterFull) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestFunctionalRecordWriteError(t *testing.T) {
	host := RecordHostMake(hostabilive.LiveHostMake(nil, nil), recordTestWriterFull{})
	recordTestRun(host, 1)
	if err := host.RecordHostEnd(); err == nil || err.Error() != "disk full" {
		t.Errorf("a failed write gives %v", err)
	}
}
