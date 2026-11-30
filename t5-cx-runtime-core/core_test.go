package core

import "testing"

// TestOpcodeNameWithoutLiveRow names an opcode number that only a damaged
// program holds by its number, where an assert ended the process.
func TestOpcodeNameWithoutLiveRow(t *testing.T) {
	if name := OpcodeName(1 << 30); name != "opcode 1073741824" {
		t.Fatalf("OpcodeName gave %q", name)
	}
}
