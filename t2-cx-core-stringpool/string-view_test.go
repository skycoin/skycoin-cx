package stringpool

import "testing"

// stringViewSink keeps each view alive, so a view that copied its bytes
// would show as an allocation.
var stringViewSink string

// BenchmarkStringView measures a view of shader text. A view shares the
// bytes, so it reports no allocation.
func BenchmarkStringView(b *testing.B) {
	text := []byte("void main() { gl_FragColor = vec4(1.0); }")
	b.ReportAllocs()
	for b.Loop() {
		stringViewSink = StringView(text)
	}
}
