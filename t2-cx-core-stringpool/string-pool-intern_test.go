package stringpool

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

func stringPoolTestNew() *StringPool {
	pool := &StringPool{}
	pool.StringPoolInit(4, 16)
	return pool
}

func TestStringPoolAllocs(t *testing.T) {
	pool := stringPoolTestNew()
	name := []byte("a.longer.package.name")
	gid := pool.StringPoolIntern(name)
	if allocs := testing.AllocsPerRun(100, func() { pool.StringPoolIntern(name) }); allocs != 0 {
		t.Errorf("intern of an existing string: %v allocations, want 0", allocs)
	}
	pool.StringPoolFreeze()
	if allocs := testing.AllocsPerRun(100, func() { pool.StringPoolBytes(gid) }); allocs != 0 {
		t.Errorf("Bytes: %v allocations, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { _ = pool.StringPoolText(gid) }); allocs != 0 {
		t.Errorf("Text: %v allocations, want 0", allocs)
	}
	if text := pool.StringPoolText(gid); text != string(name) {
		t.Errorf("Text = %q, want %q", text, name)
	}
}

const stringPoolTestCaseEnv = "CX_STRINGPOOL_TEST_CASE"

var stringPoolTestCases = map[string]func(){
	"intern frozen": func() {
		pool := stringPoolTestNew()
		pool.StringPoolFreeze()
		pool.StringPoolIntern([]byte("x"))
	},
	"bytes tag": func() {
		pool := stringPoolTestNew()
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(0x02, 1, 0)))
	},
	"bytes index": func() {
		pool := stringPoolTestNew()
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(StringGidTypeTag, 1, 1)))
	},
	"bytes generation": func() {
		pool := stringPoolTestNew()
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(StringGidTypeTag, 2, 0)))
	},
	"bytes negative": func() {
		pool := stringPoolTestNew()
		pool.StringPoolBytes(-1)
	},
}

func TestStringPoolAssertChild(t *testing.T) {
	name := os.Getenv(stringPoolTestCaseEnv)
	if name == "" {
		t.Skip("subprocess only")
	}
	stringPoolTestCases[name]()
	t.Fatal("returned after a failed assert")
}

func TestStringPoolAssert(t *testing.T) {
	for name := range stringPoolTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestStringPoolAssertChild$")
			cmd.Env = append(os.Environ(), stringPoolTestCaseEnv+"="+name)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			err := cmd.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != assert.ExitCode {
				t.Fatalf("exit = %v, want status %d\nstderr:\n%s", err, assert.ExitCode, stderr.String())
			}
			if !strings.Contains(stderr.String(), "assert failed: precondition") {
				t.Errorf("stderr lacks the precondition assert:\n%s", stderr.String())
			}
		})
	}
}

// TestStringPoolInternBounded fills a pool to StringPoolSlotCountMax. A new
// string then reports no room and leaves the pool as it was, and a string
// the pool holds still interns.
func TestStringPoolInternBounded(t *testing.T) {
	var pool StringPool
	pool.StringPoolInit(4, 64)
	pool.StringPoolSlotCountMax = 2
	first, room := pool.StringPoolInternBounded([]byte("first"))
	if !room {
		t.Fatal("no room for the first string")
	}
	if _, room = pool.StringPoolInternBounded([]byte("second")); !room {
		t.Fatal("no room for the second string")
	}
	if _, room = pool.StringPoolInternBounded([]byte("third")); room || pool.StringPoolLen() != 2 || len(pool.StringPoolArena) != len("firstsecond") {
		t.Fatalf("third string: room %v, %d strings, arena %q", room, pool.StringPoolLen(), pool.StringPoolArena)
	}
	if gid, room := pool.StringPoolInternBounded([]byte("first")); !room || gid != first {
		t.Fatalf("first string again: %#x %v, want %#x", gid, room, first)
	}
}
