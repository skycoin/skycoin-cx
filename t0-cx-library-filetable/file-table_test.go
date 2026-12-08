package filetable

import (
	"os"
	"testing"
)

// FileSync makes no Go allocation, for an open file and for an index
// that is not open, as the vm runs it.
func TestFileSyncAllocs(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "sync")
	if err != nil {
		t.Fatal(err)
	}
	handle := FileIndexTake(file)
	defer FileClose(handle)
	for _, h := range []int32{handle, -1, 1000} {
		allocs := testing.AllocsPerRun(100, func() { FileSync(h) })
		if allocs != 0 {
			t.Errorf("handle %d: %v allocations", h, allocs)
		}
		if synced := FileSync(h); synced != (h == handle) {
			t.Errorf("handle %d: synced %v", h, synced)
		}
	}
}
