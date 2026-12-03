package valuetypes

import "testing"

// TestCodeTypeNameBytes fails when TypeNameBytes differs from TypeName or can
// be appended to in place.
func TestCodeTypeNameBytes(t *testing.T) {
	for code := Code(0); int(code) < len(definitions); code++ {
		name := code.TypeNameBytes()
		if CXTypeName(name) != code.TypeName() || cap(name) != len(name) {
			t.Errorf("code %d: TypeNameBytes %q with cap %d, want %q with no spare capacity", code, name, cap(name), code.TypeName())
		}
	}
}

// TestCodeTypeNameBytesAllocs fails when TypeNameBytes allocates.
func TestCodeTypeNameBytesAllocs(t *testing.T) {
	if allocs := testing.AllocsPerRun(100, func() { _ = I32.TypeNameBytes() }); allocs != 0 {
		t.Errorf("%.0f allocations, want 0", allocs)
	}
}
