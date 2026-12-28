package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// hostAbiClockSource compares the clock commands with sys/time.
const hostAbiClockSource = `package main

import "sys/cx_host_abi"
import "sys/time"

func main() {
	first, error1 := cx_host_abi.clock_monotonic_nanoseconds_read()
	before := time.UnixNano()
	wall, error2 := cx_host_abi.clock_wall_nanoseconds_read()
	after := time.UnixNano()
	second, error3 := cx_host_abi.clock_monotonic_nanoseconds_read()
	test(error1 + error2 + error3, 0L, "errors")
	test(first >= 0L && second >= first, true, "monotonic order")
	test(after < before || wall >= before && wall <= after, true, "wall clock")
}
`

const hostAbiClockRandomPrintSource = `package main

import "sys/cx_host_abi"

func main() {
	wall, error1 := cx_host_abi.clock_wall_nanoseconds_read()
	monotonic, error2 := cx_host_abi.clock_monotonic_nanoseconds_read()
	number, error3 := cx_host_abi.random_i64_generate()
	printf("%d %d %d %d\n", wall, monotonic, number, error1 + error2 + error3)
}
`

func hostAbiProgramWrite(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.cx")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The clock and random commands belong to the libraries clock and random, which
// alone allow them, and --enable=cx-host-abi does not.
func TestIntegrationHostAbiClockLibraries(t *testing.T) {
	clock, both := hostAbiProgramWrite(t, hostAbiClockSource), hostAbiProgramWrite(t, hostAbiClockRandomPrintSource)
	for _, executor := range []string{"old", "vm"} {
		if out, code := hostAbiFileRun(t, t.TempDir(), clock, "--executor="+executor, "--enable=clock"); code != valuetypes.CXSuccess {
			t.Errorf("%s: exit %d\n%s", executor, code, out)
		}
		for _, refused := range []struct{ libraries, want string }{
			{"cx-host-abi", "library clock is not enabled"},
			{"cx-host-abi,random", "library clock is not enabled"},
			{"cx-host-abi,clock", "library random is not enabled"},
		} {
			out, code := hostAbiFileRun(t, t.TempDir(), both, "--executor="+executor, "--enable="+refused.libraries)
			if code != valuetypes.CXRuntimeLibraryDisabled || !strings.Contains(out, refused.want) {
				t.Errorf("%s %s: exit %d\n%s", executor, refused.libraries, code, out)
			}
		}
	}
}

// A replay gives the time and the random numbers of the recorded run.
func TestIntegrationHostAbiClockReplayEqual(t *testing.T) {
	program := hostAbiProgramWrite(t, hostAbiClockRandomPrintSource)
	record := filepath.Join(t.TempDir(), "run.hostabi")
	recorded, code := hostAbiFileRun(t, t.TempDir(), program, "--enable=clock,random", "--host-abi-record="+record)
	if code != valuetypes.CXSuccess || !strings.HasSuffix(recorded, " 0\n") {
		t.Fatalf("exit %d\n%s", code, recorded)
	}
	for _, executor := range []string{"old", "vm"} {
		if replayed, code := hostAbiFileRun(t, t.TempDir(), program, "--executor="+executor, "--enable=clock,random", "--host-abi-replay="+record); code != valuetypes.CXSuccess || replayed != recorded {
			t.Errorf("%s: exit %d and %s, recorded %s", executor, code, replayed, recorded)
		}
	}
}

// An image cannot call the host ABI, and a program with the library clock that
// does not call it still builds.
func TestIntegrationHostAbiClockImageRefused(t *testing.T) {
	image := filepath.Join(t.TempDir(), "p.cximage")
	for _, build := range []struct {
		source string
		code   int
	}{{hostAbiClockSource, valuetypes.CXCompilationError}, {"package main\n\nimport \"sys/time\"\n\nfunc main() {\n\tnow := time.UnixNano()\n}\n", valuetypes.CXSuccess}} {
		cmd := exec.Command(os.Args[0], buildCommand, "--target=image", "--enable=clock", "-o", image, hostAbiProgramWrite(t, build.source))
		cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		if out, err := cmd.CombinedOutput(); cmd.ProcessState.ExitCode() != build.code {
			t.Errorf("exit %d, want %d, %v\n%s", cmd.ProcessState.ExitCode(), build.code, err, out)
		}
	}
}
