//go:build unix && !nocxos

package fileopcodes

import (
	"runtime"
	"testing"
	"time"
)

// The processes write until they are killed, so a run that reads what a
// process still writes fails with the race detector.
func TestFunctionalOsprocRunTimeoutEndsItsGoroutines(t *testing.T) {
	command := []byte("sh -c 'while :; do echo line; done'")
	goroutineCount := runtime.NumGoroutine()
	for range 5 {
		runError, _, output := OsprocRunBytes(command, 100, 20, nil)
		if runError != OsprocRunTimeout || len(output) > 100 {
			t.Fatalf("error %d, %d bytes, want %d and at most 100 bytes", runError, len(output), OsprocRunTimeout)
		}
	}
	for range 100 {
		if runtime.NumGoroutine() <= goroutineCount {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("%d goroutines after the runs, %d before", runtime.NumGoroutine(), goroutineCount)
}
