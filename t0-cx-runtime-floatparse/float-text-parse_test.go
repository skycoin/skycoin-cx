package floatparse

import (
	"strconv"
	"testing"
)

var floatParseBenchTexts = []string{
	"333", "1.5", "0.1", "-2.5e-3", "3.4028235e38", "1.7976931348623157e308", "4.9406564584124654e-324",
	"123456789012345678901234567890", "0x1.8p-3", "1_000.25", "inf",
}

func BenchmarkFloatParseBytes(b *testing.B) {
	texts := make([][]byte, len(floatParseBenchTexts))
	for i, text := range floatParseBenchTexts {
		texts[i] = []byte(text)
	}
	b.Run("floatparse", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, text := range texts {
				FloatParseBytes(text, 64)
			}
		}
	})
	b.Run("strconv", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, text := range floatParseBenchTexts {
				strconv.ParseFloat(text, 64)
			}
		}
	})
}
