package hostrecord

import (
	"bytes"
	"encoding/hex"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"

	digest "github.com/skycoin/skycoin-cx/t0-cx-core-digest"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
)

var recordGoldenWrite = flag.Bool("golden-write", false, "write the golden record files of testdata instead of comparing")

// recordGoldenHead is the head of the golden record. It is checked on every
// GOARCH the tests run on, amd64, 386 and js/wasm in make check.
const recordGoldenHead = "91b77c5441d5a6e3e97c34c410300f078fd333bb995308df175b667bc1267d4b"

// recordFixtureHeader returns the header of the golden record.
func recordFixtureHeader() RecordHeader {
	return RecordHeader{
		RecordHeaderProgramHash:   digest.CxHashOfBytes([]byte("program")),
		RecordHeaderPolicyHash:    digest.CxHashOfBytes([]byte("policy")),
		RecordHeaderProfile:       "test",
		RecordHeaderProviderNames: []string{"memory", "host"},
		RecordHeaderRandomSeed:    digest.CxHashOfBytes([]byte("seed")),
	}
}

// recordFixtureClass returns the class of the entry at index, the class of
// its kind except that every third entry is pure, so all four classes
// appear.
func recordFixtureClass(index int) hostcommand.CommandClass {
	if index%3 == 2 {
		return hostcommand.CommandClassPure
	}
	return hostcommand.CommandKindTable[index].CommandKindRowClass
}

// recordFixtureWrite writes the golden record, one entry per kind, and
// signs it with secretKey unless it is zero.
func recordFixtureWrite(t testing.TB, secretKey cipher.SecKey) ([]byte, RecordHash) {
	var output bytes.Buffer
	writer, problem := RecordWriterNew(&output, recordFixtureHeader())
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	for index := range hostcommand.CommandKindTable {
		command, result := commandFixture(index)
		if _, problem := writer.EntryWrite(uint64(index*index*17), recordFixtureClass(index), &command, &result); problem != nil {
			t.Fatal(problem.RecordErrorMessage)
		}
	}
	var head RecordHash
	if secretKey == (cipher.SecKey{}) {
		head, problem = writer.End()
	} else {
		head, problem = writer.EndSigned(secretKey)
	}
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	return output.Bytes(), head
}

// recordFixtureKeys returns a fixed key pair.
func recordFixtureKeys() (cipher.PubKey, cipher.SecKey) {
	publicKey, secretKey, err := cipher.GenerateDeterministicKeyPair([]byte("cx host command record test"))
	if err != nil {
		panic(err)
	}
	return publicKey, secretKey
}

func TestRecordGolden(t *testing.T) {
	content, head := recordFixtureWrite(t, cipher.SecKey{})
	if got := hex.EncodeToString(head[:]); got != recordGoldenHead {
		t.Errorf("head %s, want %s", got, recordGoldenHead)
	}
	record, problem := RecordRead(content)
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	text := RecordText(record)
	binaryPath := filepath.Join("testdata", "record-v1.cxrecord")
	textPath := filepath.Join("testdata", "record-v1.txt")
	if *recordGoldenWrite {
		for path, content := range map[string][]byte{binaryPath: content, textPath: text} {
			if err := os.WriteFile(path, content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	for path, content := range map[string][]byte{binaryPath: content, textPath: text} {
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(content, want) {
			t.Errorf("%s differs from what the writer gives, run go test -args -golden-write only for a new RecordFormatVersion", path)
		}
	}
}

func TestRecordReadRoundTrip(t *testing.T) {
	publicKey, secretKey := recordFixtureKeys()
	for _, signing := range []cipher.SecKey{{}, secretKey} {
		content, head := recordFixtureWrite(t, signing)
		record, problem := RecordRead(content)
		if problem != nil {
			t.Fatal(problem.RecordErrorMessage)
		}
		if len(record.RecordEntries) != len(hostcommand.CommandKindTable) || RecordHead(record) != head {
			t.Fatalf("read %d entries with head %x, want %d and %x", len(record.RecordEntries), RecordHead(record), len(hostcommand.CommandKindTable), head)
		}
		for index := range record.RecordEntries {
			entry := &record.RecordEntries[index]
			command, result := commandFixture(index)
			if !commandEqual(&command, &entry.RecordEntryCommand) {
				t.Errorf("entry %d: command %+v, want %+v", index, entry.RecordEntryCommand, command)
			}
			if hostcommand.CommandClassRecorded(entry.RecordEntryClass) && !commandResultEqual(&result, &entry.RecordEntryResult) {
				t.Errorf("entry %d: result %+v, want %+v", index, entry.RecordEntryResult, result)
			}
			if entry.RecordEntryResultHash != digest.CxHashOfBytes(hostcommand.CommandResultAppend(nil, &result)) {
				t.Errorf("entry %d: the result hash is not the hash of the result", index)
			}
		}
		if again, _ := RecordBytes(record); !bytes.Equal(again, content) {
			t.Error("RecordBytes of the read record differs from the written one")
		}
		signed := signing != (cipher.SecKey{})
		if problem := RecordVerify(record, cipher.PubKey{}); problem != nil {
			t.Errorf("signed %v: RecordVerify with any signer: %s", signed, problem.RecordErrorMessage)
		}
		problem = RecordVerify(record, publicKey)
		if signed != (problem == nil) {
			t.Errorf("signed %v: RecordVerify with the key gives %v", signed, problem)
		}
		if signed {
			signer, problem := RecordSigner(record)
			if problem != nil || signer != publicKey {
				t.Errorf("RecordSigner = %s, %v, want %s", signer.Hex(), problem, publicKey.Hex())
			}
			otherKey, _, err := cipher.GenerateDeterministicKeyPair([]byte("another signer"))
			if err != nil {
				t.Fatal(err)
			}
			if RecordVerify(record, otherKey) == nil {
				t.Error("RecordVerify accepts the key of another signer")
			}
		}
	}
}

// TestRecordEveryChangedByteRefused flips every byte of an unsigned and a
// signed record. Each one must fail RecordRead or RecordVerify.
func TestRecordEveryChangedByteRefused(t *testing.T) {
	publicKey, secretKey := recordFixtureKeys()
	for _, signing := range []cipher.SecKey{{}, secretKey} {
		content, _ := recordFixtureWrite(t, signing)
		key := cipher.PubKey{}
		if signing != (cipher.SecKey{}) {
			key = publicKey
		}
		changed := make([]byte, len(content))
		for position := range content {
			for _, flip := range []byte{0x01, 0x80} {
				copy(changed, content)
				changed[position] ^= flip
				record, problem := RecordRead(changed)
				if problem == nil {
					problem = RecordVerify(record, key)
				}
				if problem == nil {
					t.Fatalf("signed %v: byte %d xor %#x is not refused", key != cipher.PubKey{}, position, flip)
				}
			}
		}
		for cut := 0; cut < len(content); cut++ {
			if _, problem := RecordRead(content[:cut]); problem == nil {
				t.Fatalf("the record cut to %d bytes reads", cut)
			}
		}
		if _, problem := RecordRead(append(content[:len(content):len(content)], 0)); problem == nil || problem.RecordErrorCode != hostcommand.RecordErrorCodeTrailingBytes {
			t.Errorf("a byte after the end gives %v", problem)
		}
	}
}

// TestRecordChangedEntryRefused changes whole entries of a read record.
func TestRecordChangedEntryRefused(t *testing.T) {
	publicKey, secretKey := recordFixtureKeys()
	content, _ := recordFixtureWrite(t, secretKey)
	changes := map[string]func(record *Record){
		"command bytes":  func(record *Record) { record.RecordEntries[4].RecordEntryCommand.CommandBytes = []byte("other") },
		"step count":     func(record *Record) { record.RecordEntries[9].RecordEntryStepCount++ },
		"class":          func(record *Record) { record.RecordEntries[0].RecordEntryClass = hostcommand.CommandClassExternal },
		"recorded value": func(record *Record) { record.RecordEntries[0].RecordEntryResult.CommandResultIntegers[3]++ },
		"header":         func(record *Record) { record.RecordHeader.RecordHeaderProfile = "desktop" },
		"swap": func(record *Record) {
			record.RecordEntries[1], record.RecordEntries[2] = record.RecordEntries[2], record.RecordEntries[1]
		},
		"drop the last": func(record *Record) { record.RecordEntries = record.RecordEntries[:len(record.RecordEntries)-1] },
		"drop the first": func(record *Record) {
			record.RecordEntries = record.RecordEntries[1:]
		},
		"duplicate": func(record *Record) {
			record.RecordEntries = append(record.RecordEntries, record.RecordEntries[len(record.RecordEntries)-1])
		},
	}
	for name, change := range changes {
		record, problem := RecordRead(content)
		if problem != nil {
			t.Fatal(problem.RecordErrorMessage)
		}
		change(record)
		if RecordVerify(record, publicKey) == nil {
			t.Errorf("%s: RecordVerify accepts the changed record", name)
		}
		// A record rewritten from the changed entries has a new chain, so
		// only the head signature can refuse it.
		rewritten, _ := RecordBytes(record)
		if reread, problem := RecordRead(rewritten); problem == nil && RecordVerify(reread, publicKey) == nil {
			t.Errorf("%s: the rewritten record verifies", name)
		}
	}
}

func TestRecordWriterRefuses(t *testing.T) {
	writer, _ := RecordWriterNew(&bytes.Buffer{}, RecordHeader{})
	command, result := commandFixture(3)
	if _, problem := writer.EntryWrite(0, 0, &command, &result); problem == nil || problem.RecordErrorCode != hostcommand.RecordErrorCodeClass {
		t.Errorf("class 0 gives %v", problem)
	}
	unknown := hostcommand.Command{CommandKind: 99}
	if _, problem := writer.EntryWrite(0, hostcommand.CommandClassPure, &unknown, &result); problem == nil || problem.RecordErrorCode != hostcommand.RecordErrorCodeKindUnknown {
		t.Errorf("kind 99 gives %v", problem)
	}
	if _, problem := writer.End(); problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	if _, problem := writer.EntryWrite(0, hostcommand.CommandClassPure, &command, &result); problem == nil || problem.RecordErrorCode != hostcommand.RecordErrorCodeWriterEnded {
		t.Errorf("an entry after the end gives %v", problem)
	}
}

func TestRecordEmpty(t *testing.T) {
	var output bytes.Buffer
	writer, _ := RecordWriterNew(&output, RecordHeader{})
	head, problem := writer.End()
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	record, problem := RecordRead(output.Bytes())
	if problem != nil {
		t.Fatal(problem.RecordErrorMessage)
	}
	if RecordHead(record) != head || head != record.RecordHeaderHash || RecordVerify(record, cipher.PubKey{}) != nil {
		t.Errorf("an empty record has head %x, header hash %x", head, record.RecordHeaderHash)
	}
}
