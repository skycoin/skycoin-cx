package compression_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-compression"
)

func newCodec(t *testing.T, cfg compression.Config) *compression.Codec {
	t.Helper()
	c := &compression.Codec{}
	if err := c.Init(cfg); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil && !errors.Is(err, compression.ErrClosed) {
			t.Error(err)
		}
	})
	return c
}

// Buffers come from Init, so neither direction allocates.
func TestNoAllocations(t *testing.T) {
	data := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 2000)
	c := newCodec(t, compression.Config{MaxInput: len(data), MaxOutput: len(data)})
	b, err := c.Compress(data)
	if err != nil {
		t.Fatal(err)
	}
	b = append([]byte(nil), b...)
	if n := testing.AllocsPerRun(10, func() { _, _ = c.Compress(data) }); n != 0 {
		t.Errorf("Compress allocates %v times", n)
	}
	if n := testing.AllocsPerRun(10, func() { _, _ = c.Decompress(b) }); n != 0 {
		t.Errorf("Decompress allocates %v times", n)
	}
}

func TestLimits(t *testing.T) {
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
	if _, err := c.Decompress([]byte{0xff, 0xff}); err == nil {
		t.Error("want an error for a corrupt block")
	}
}

func TestInitConfig(t *testing.T) {
	for _, cfg := range []compression.Config{{}, {MaxInput: 1}, {MaxOutput: 1}, {MaxInput: -1, MaxOutput: 1}} {
		c := &compression.Codec{}
		if err := c.Init(cfg); err == nil {
			t.Errorf("Init(%+v): want an error", cfg)
		}
		if _, err := c.Compress(nil); !errors.Is(err, compression.ErrNotInitialized) {
			t.Errorf("after a failed Init: got %v, want ErrNotInitialized", err)
		}
	}
	c := newCodec(t, compression.Config{MaxInput: 1, MaxOutput: 2})
	if got, err := c.Config(); err != nil || got != (compression.Config{MaxInput: 1, MaxOutput: 2}) {
		t.Errorf("Config: %+v, %v", got, err)
	}
}

func TestMisuse(t *testing.T) {
	cfg := compression.Config{MaxInput: 64, MaxOutput: 64}
	check := func(t *testing.T, c *compression.Codec, want error) {
		t.Helper()
		if _, err := c.Compress([]byte("abc")); !errors.Is(err, want) {
			t.Errorf("Compress: got %v, want %v", err, want)
		}
		if _, err := c.Decompress([]byte{0x30, 'a', 'b', 'c'}); !errors.Is(err, want) {
			t.Errorf("Decompress: got %v, want %v", err, want)
		}
		if _, err := c.Config(); !errors.Is(err, want) {
			t.Errorf("Config: got %v, want %v", err, want)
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
