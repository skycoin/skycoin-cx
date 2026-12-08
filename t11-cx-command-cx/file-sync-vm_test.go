//go:build !nocxos

package cx

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

const fileSyncVmSource = `package main

import "sys/os"

func main() {
	var f i32 = os.Create("synced.txt")
	printf("sync open %v\n", os.Sync(f))
	printf("seek %d\n", os.Seek(f, 0L, 2))
	printf("close %v\n", os.Close(f))
	printf("sync closed %v\n", os.Sync(f))
	printf("sync never %v\n", os.Sync(-1))
}
`

// os.Sync, os.Seek and os.Close on the vm loop go to the file system
// backing the run chose, and report a handle that is not open as a failure.
func TestFunctionalFileSyncVm(t *testing.T) {
	want := "sync open true\nseek 0\nclose true\nsync closed false\nsync never false\n"
	for _, backing := range []string{"os", "memory"} {
		code, output := astSourceProgramRunOutputText(t, "sync.cx", fileSyncVmSource, "--executor=vm", "--enable=file", "--file-system="+backing, "--sandbox", t.TempDir())
		if code != int(valuetypes.CXSuccess) || output != want {
			t.Errorf("%s: exit %d, output %q, want 0 and %q", backing, code, output, want)
		}
	}
}
