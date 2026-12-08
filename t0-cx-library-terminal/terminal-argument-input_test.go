package terminal

import (
	"strings"
	"testing"
)

// InputLineRead makes no Go allocation once the reader exists, as the vm
// runs it.
func TestInputLineReadAllocs(t *testing.T) {
	InputSet(strings.NewReader(strings.Repeat("12345\n", 1000)))
	defer InputSet(strings.NewReader(""))
	var buffer [16]byte
	if allocs := testing.AllocsPerRun(100, func() { InputLineRead(buffer[:]) }); allocs != 0 {
		t.Errorf("InputLineRead allocates %v times a call, want 0", allocs)
	}
}
