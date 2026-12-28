package opcodetable

import "testing"

// The commands up to OpcodeHostAbiLibraryLast belong to cx-host-abi, and no
// later one does, as cx-core-image refuses that range for the whole library.
func TestFunctionalHostAbiLibraryRange(t *testing.T) {
	for code := OpcodeHostAbiFirst; code <= OpcodeHostAbiLast; code++ {
		if library := OpcodeLibraryOf(code); (library == LibraryCodeHostAbi) != (code <= OpcodeHostAbiLibraryLast) || library == 0 {
			t.Errorf("opcode %d belongs to library %d", code, library)
		}
	}
}
