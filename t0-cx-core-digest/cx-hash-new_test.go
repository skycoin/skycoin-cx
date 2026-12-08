package digest

import (
	"fmt"
	"testing"
)

func BenchmarkCxHashOfBytes(b *testing.B) {
	for _, size := range []int{64, 512, 1024, 1 << 16} {
		data := make([]byte, size)
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(size))
			for b.Loop() {
				CxHashOfBytes(data)
			}
		})
	}
}
