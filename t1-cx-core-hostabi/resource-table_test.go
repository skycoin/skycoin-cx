package hostabi

import (
	"strconv"
	"testing"
)

func TestFunctionalStringTableFull(t *testing.T) {
	table := &StringTable{}
	ids := make([]int64, StringTableCountMaximum)
	for index := range ids {
		gid, commandError := table.StringTableCreate([]byte(strconv.Itoa(index)))
		if commandError != CommandErrorNone {
			t.Fatalf("string %d: error %d", index, commandError)
		}
		ids[index] = gid
	}
	if _, commandError := table.StringTableCreate([]byte("more")); commandError != CommandErrorStringTableFull {
		t.Errorf("a full table gives error %d", commandError)
	}
	for index, gid := range ids {
		if text, stored := table.StringTableText(gid); !stored || string(text) != strconv.Itoa(index) {
			t.Fatalf("string %d is %q, %v", index, text, stored)
		}
	}
	if commandError := table.StringTableReferenceRemove(ids[7]); commandError != CommandErrorNone {
		t.Fatal(commandError)
	}
	gid, commandError := table.StringTableCreate([]byte("more"))
	if commandError != CommandErrorNone || gid == ids[7] {
		t.Errorf("after a release: gid %#x, old gid %#x, error %d", gid, ids[7], commandError)
	}
}

func TestFunctionalBufferTableFull(t *testing.T) {
	table, memory := &BufferTable{}, make([]byte, BufferMemorySizeBytes)
	ids := make([]int64, BufferTableCountMaximum)
	for index := range ids {
		gid, address, commandError := table.BufferTableCreate(1, memory)
		if commandError != CommandErrorNone || address != int64(index*BufferPageSizeBytes) {
			t.Fatalf("buffer %d: address %d, error %d", index, address, commandError)
		}
		ids[index] = gid
	}
	if _, _, commandError := table.BufferTableCreate(1, memory); commandError != CommandErrorBufferTableFull {
		t.Errorf("a full table gives error %d", commandError)
	}
	for _, index := range []int{4, 6} {
		if commandError := table.BufferTableReferenceRemove(ids[index]); commandError != CommandErrorNone {
			t.Fatal(commandError)
		}
	}
	if _, _, commandError := table.BufferTableCreate(2*BufferPageSizeBytes, memory); commandError != CommandErrorBufferMemoryFull {
		t.Errorf("two free pages apart give error %d", commandError)
	}
	if commandError := table.BufferTableReferenceRemove(ids[5]); commandError != CommandErrorNone {
		t.Fatal(commandError)
	}
	if _, address, commandError := table.BufferTableCreate(3*BufferPageSizeBytes, memory); commandError != CommandErrorNone || address != 4*BufferPageSizeBytes {
		t.Errorf("three free pages give address %d, error %d", address, commandError)
	}
}

// A gid of another tag, of a row outside the table or of generation 0 names
// nothing.
func TestFunctionalResourceGidForeign(t *testing.T) {
	strings, buffers, memory := &StringTable{}, &BufferTable{}, make([]byte, BufferMemorySizeBytes)
	stringID, _ := strings.StringTableCreate([]byte("a"))
	bufferID, _, _ := buffers.BufferTableCreate(8, memory)
	for _, gid := range []int64{0, -1, stringID, bufferID + 1, bufferID + BufferTableCountMaximum, bufferID &^ (resourceGidGenerationMaximum << resourceGidGenerationShift)} {
		if commandError := buffers.BufferTableReferenceAdd(gid); commandError != CommandErrorBufferInvalid {
			t.Errorf("buffer gid %#x gives error %d", gid, commandError)
		}
	}
	for _, gid := range []int64{0, -1, bufferID, stringID + 1} {
		if commandError := strings.StringTableReferenceRemove(gid); commandError != CommandErrorStringInvalid {
			t.Errorf("string gid %#x gives error %d", gid, commandError)
		}
	}
}
