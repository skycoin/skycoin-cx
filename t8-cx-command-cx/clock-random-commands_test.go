package cx

import (
	"math/rand/v2"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	hostabilive "github.com/skycoin/skycoin-cx/t2-cx-library-hostabilive"
	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

const clockRandomOldOpcodeSource = `package main

import "sys/time"

func main() {
	printf("%d %d\n", time.UnixNano(), time.UnixMilli())
	printf("%d %d %d %d\n", i8.rand(1B, 100B), i32.rand(-1000, 1000), i64.rand(0L, 1000000L), ui64.rand())
	f64.print(f64.rand())
}
`

// time.UnixNano, time.UnixMilli and the rand opcodes take what the host
// answers, so a replay prints the same times and numbers on either loop.
func TestIntegrationClockRandomOpcodesReplayEqual(t *testing.T) {
	path := hostAbiProgramWrite(t, clockRandomOldOpcodeSource)
	for _, executor := range []string{"old", "vm"} {
		recordPath := filepath.Join(t.TempDir(), "run.hostabi")
		recorded, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=clock,random", "--executor="+executor, "--host-abi-record="+recordPath)
		if code != valuetypes.CXSuccess {
			t.Fatalf("%s: exit %d\n%s", executor, code, recorded)
		}
		for _, replayExecutor := range []string{"old", "vm"} {
			replayed, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=clock,random", "--executor="+replayExecutor, "--host-abi-replay="+recordPath)
			if replayed != recorded || code != valuetypes.CXSuccess {
				t.Errorf("recorded on %s, replayed on %s: exit %d and\n%s, want\n%s", executor, replayExecutor, code, replayed, recorded)
			}
		}
	}
}

// A host with a seed gives the same numbers on every run and needs no
// --enable=random.
func TestFunctionalRandomSeededHost(t *testing.T) {
	initProgram()
	const source = "package main\n\nfunc main() {\n\tprintf(\"%d %d\\n\", i32.rand(0, 1000000), ui64.rand())\n}\n"
	var outputs []string
	for _, seed := range []byte{1, 1, 2} {
		compileRunSources(t, []string{"seeded.cx"}, []string{source})
		prgrm := astbuild.AST
		prgrm.ProgramRandomSeeded = true
		prgrm.ProgramHostAbiHost = hostabilive.LiveHostMake(nil, rand.NewChaCha8([32]byte{seed}).Uint64)
		outputs = append(outputs, captureStdout(t, func() {
			if code := programrun.ExecutorRun(prgrm, programrun.ExecutorAuto, nil); code != valuetypes.CXSuccess {
				t.Errorf("seed %d: exit %d", seed, code)
			}
		}))
	}
	if outputs[0] != outputs[1] || outputs[0] == outputs[2] {
		t.Errorf("seeds 1, 1 and 2 give %q", outputs)
	}
}
