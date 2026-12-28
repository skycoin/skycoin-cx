package compression_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-compression"
)

func newCodec(tb testing.TB, cfg compression.Config) *compression.Codec {
	tb.Helper()
	c := &compression.Codec{}
	if err := c.Init(cfg); err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if err := c.Close(); err != nil && !errors.Is(err, compression.ErrClosed) {
			tb.Error(err)
		}
	})
	return c
}

// BenchmarkCodecCompressDecompress measures a codec reused after Init. The
// package loader makes one codec per value, so no caller depends on reuse
// allocating nothing, and this reports it rather than enforcing it.
func BenchmarkCodecCompressDecompress(b *testing.B) {
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 2000)
	c := newCodec(b, compression.Config{MaxInput: len(text), MaxOutput: len(text)})
	block, err := c.Compress(text)
	if err != nil {
		b.Fatal(err)
	}
	block = append([]byte(nil), block...)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := c.Compress(text); err != nil {
			b.Fatal(err)
		}
		if _, err := c.Decompress(block); err != nil {
			b.Fatal(err)
		}
	}
}

// The package loader sizes MaxInput to the text and MaxOutput to the most a
// block can expand to, so no database value reaches either limit.
func TestUnreachableAssertCodecLimits(t *testing.T) {
	c := newCodec(t, compression.Config{MaxInput: 16, MaxOutput: 1 << 10})
	if _, err := c.Compress(make([]byte, 17)); err == nil {
		t.Error("want an error for input over MaxInput")
	}
	big := newCodec(t, compression.Config{MaxInput: 1 << 12, MaxOutput: 1 << 12})
	b, err := big.Compress(make([]byte, 1<<12))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Decompress(b); err == nil {
		t.Error("want an error for output over MaxOutput")
	}
}

// The package loader always passes positive limits.
func TestUnreachableAssertCodecInitConfigRefused(t *testing.T) {
	for _, cfg := range []compression.Config{{}, {MaxInput: 1}, {MaxOutput: 1}, {MaxInput: -1, MaxOutput: 1}} {
		c := &compression.Codec{}
		if err := c.Init(cfg); err == nil {
			t.Errorf("Init(%+v): want an error", cfg)
		}
		if _, err := c.Compress(nil); !errors.Is(err, compression.ErrNotInitialized) {
			t.Errorf("after a failed Init: got %v, want ErrNotInitialized", err)
		}
	}
}

// The package loader makes, uses and closes each codec in one function, so
// no codec is used nil, before Init, after Close or initialized twice.
func TestUnreachableAssertCodecMisuse(t *testing.T) {
	cfg := compression.Config{MaxInput: 64, MaxOutput: 64}
	check := func(t *testing.T, c *compression.Codec, want error) {
		t.Helper()
		if _, err := c.Compress([]byte("abc")); !errors.Is(err, want) {
			t.Errorf("Compress: got %v, want %v", err, want)
		}
		if _, err := c.Decompress([]byte{0x30, 'a', 'b', 'c'}); !errors.Is(err, want) {
			t.Errorf("Decompress: got %v, want %v", err, want)
		}
		if err := c.Close(); !errors.Is(err, want) {
			t.Errorf("Close: got %v, want %v", err, want)
		}
	}

	t.Run("before Init", func(t *testing.T) {
		check(t, &compression.Codec{}, compression.ErrNotInitialized)
	})
	t.Run("nil", func(t *testing.T) {
		var c *compression.Codec
		check(t, c, compression.ErrNilCodec)
		if err := c.Init(cfg); !errors.Is(err, compression.ErrNilCodec) {
			t.Errorf("Init: got %v", err)
		}
	})
	t.Run("Init twice", func(t *testing.T) {
		c := newCodec(t, cfg)
		if err := c.Init(cfg); !errors.Is(err, compression.ErrInitialized) {
			t.Errorf("got %v, want ErrInitialized", err)
		}
		if _, err := c.Compress([]byte("abc")); err != nil {
			t.Errorf("the second Init broke the codec: %v", err)
		}
	})
	t.Run("after Close", func(t *testing.T) {
		c := &compression.Codec{}
		if err := c.Init(cfg); err != nil {
			t.Fatal(err)
		}
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
		check(t, c, compression.ErrClosed)
		if err := c.Init(cfg); !errors.Is(err, compression.ErrClosed) {
			t.Errorf("Init after Close: got %v, want ErrClosed", err)
		}
	})
}
