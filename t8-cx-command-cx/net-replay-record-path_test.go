package cx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// cx refuses a --net-record or --net-replay path that is not a host path
// that names a file, before the program runs. A record written by
// --net-record replays the same output under --net-replay and under
// CX_NET_REPLAY in a built program, which refuses a CX_NET_REPLAY that is
// not printable ASCII before it runs.
func TestIntegrationNetReplayRecordPathAscii(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "tests", "integration", "test-net-udp.cx"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sourceFilePathFilesWrite(t, dir, map[string]string{"udp.cx": string(source)})

	for _, refusal := range []struct {
		flagText string
		want     string
	}{
		{"--net-record=caf\u00e9.netreplay", "--net-record: path \"caf\u00e9.netreplay\" holds byte 0xc3 at offset 3"},
		{"--net-replay=" + strings.Repeat("r", 256), "--net-replay: path of 256 bytes is longer than 255"},
		{"--net-replay=records/", `--net-replay: path "records/" names a directory`},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, "--enable=net", refusal.flagText, "udp.cx")
		if succeeded || !strings.Contains(output, refusal.want) || strings.Contains(output, "client got") {
			t.Errorf("cx %s succeeded %v, printed\n%s\nwant a refusal naming %q", refusal.flagText, succeeded, output, refusal.want)
		}
	}

	live, succeeded := sourceFilePathRun(t, dir, nil, "--enable=net", "--net-record=udp.netreplay", "udp.cx")
	if !succeeded || !strings.Contains(live, "client got 1 bytes, first 113") {
		t.Fatalf("cx --net-record succeeded %v, printed\n%s", succeeded, live)
	}
	replayed, succeeded := sourceFilePathRun(t, dir, nil, "--enable=net", "--net-replay=udp.netreplay", "udp.cx")
	if !succeeded || replayed != live {
		t.Fatalf("cx --net-replay succeeded %v, printed\n%s\nwant what the live run printed\n%s", succeeded, replayed, live)
	}

	buildTestCore(t, dir, "net")
	program := filepath.Join(dir, "udp-program")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	if output, succeeded := sourceFilePathRun(t, dir, nil, buildCommand, "--enable=net", "udp.cx", "-o", program, "--core", dir); !succeeded {
		t.Fatalf("cx build: %s", output)
	}
	builtRun, builtStderr := buildTestProcess(t, program, []string{"CX_NET_REPLAY=udp.netreplay"}, dir)
	if builtRun.exitCode != valuetypes.CXSuccess || string(builtRun.stdout) != live {
		t.Errorf("the built program under CX_NET_REPLAY exited %d, printed\n%s%s\nwant what the live run printed\n%s", builtRun.exitCode, builtRun.stdout, builtStderr, live)
	}
	builtRun, builtStderr = buildTestProcess(t, program, []string{"CX_NET_REPLAY=caf\u00e9.netreplay"}, dir)
	if want := "cx-core: CX_NET_REPLAY: path \"caf\u00e9.netreplay\" holds byte 0xc3 at offset 3"; builtRun.exitCode != valuetypes.CXCompilationError || !strings.Contains(string(builtStderr), want) || len(builtRun.stdout) != 0 {
		t.Errorf("the built program under a non-ASCII CX_NET_REPLAY exited %d, printed\n%s%s\nwant exit %d and %q", builtRun.exitCode, builtRun.stdout, builtStderr, valuetypes.CXCompilationError, want)
	}
}
