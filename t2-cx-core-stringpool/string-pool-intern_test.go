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

// The compiler interns only before the run freezes the pool and reads only
// the Gids it interned, so no program reaches these asserts.
func TestUnreachableAssertStringPoolAssertChild(t *testing.T) {
	name := os.Getenv(stringPoolTestCaseEnv)
	if name == "" {
		t.Skip("subprocess only")
	}
	stringPoolTestCases[name]()
	t.Fatal("returned after a failed assert")
}

func TestUnreachableAssertStringPoolAssert(t *testing.T) {
	for name := range stringPoolTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestUnreachableAssertStringPoolAssertChild$")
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

// BenchmarkStringPoolInternTextExisting measures an intern of a string the
// pool holds and a read of its text. Neither is on a run path, as a run
// freezes the program pool, so this reports them rather than enforcing them.
func BenchmarkStringPoolInternTextExisting(b *testing.B) {
	pool := stringPoolTestNew()
	name := []byte("a.longer.package.name")
	gid := pool.StringPoolIntern(name)
	b.ReportAllocs()
	for b.Loop() {
		pool.StringPoolIntern(name)
		_ = pool.StringPoolText(gid)
	}
}
