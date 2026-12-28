package stringpool

import (
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

func stringPoolTestNew() *StringPool {
	pool := &StringPool{}
	pool.StringPoolInit(4, 16)
	return pool
}

var stringPoolTestCases = map[string]func(pool *StringPool){
	"intern frozen": func(pool *StringPool) {
		pool.StringPoolFreeze()
		pool.StringPoolIntern([]byte("x"))
	},
	"bytes tag": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(nil, 0x02, 1, 0)))
	},
	"bytes index": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(nil, StringGidTypeTag, 1, 1)))
	},
	"bytes generation": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGid(objmodel.GidCompose(nil, StringGidTypeTag, 2, 0)))
	},
	"bytes negative": func(pool *StringPool) {
		pool.StringPoolBytes(-1)
	},
}

// The compiler interns only before the run freezes the pool and reads only
// the Gids it interned, so no program reaches these asserts.
func TestUnreachableAssertStringPool(t *testing.T) {
	for name, poolCall := range stringPoolTestCases {
		t.Run(name, func(t *testing.T) {
			pool, run := stringPoolTestNew(), &assert.RunInvariantState{}
			pool.StringPoolRunInvariant = run
			func() {
				defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {})
				poolCall(pool)
			}()
			if run.RunInvariantStateFailure == nil {
				t.Error("the failed assert did not end the run")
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
