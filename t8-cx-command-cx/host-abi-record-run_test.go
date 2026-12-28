package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// A replay prints what the recorded run printed, on either loop, and leaves its
// empty sandbox empty.
func TestIntegrationHostAbiReplayEqual(t *testing.T) {
	path, err := filepath.Abs(testsProgramPathText("test-host-abi-file.cx"))
	if err != nil {
		t.Fatal(err)
	}
	var records [2]string
	for index, executor := range []string{"old", "vm"} {
		recordPath := filepath.Join(t.TempDir(), "run.hostabi")
		recorded, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=file,cx-host-abi", "--executor="+executor, "--host-abi-record="+recordPath)
		if code != valuetypes.CXSuccess {
			t.Fatalf("%s: exit %d\n%s", executor, code, recorded)
		}
		record, err := os.ReadFile(recordPath)
		if err != nil {
			t.Fatal(err)
		}
		records[index] = string(record)
		for _, replayExecutor := range []string{"old", "vm"} {
			sandbox := t.TempDir()
			replayed, code := hostAbiFileRun(t, sandbox, path, "--enable=file,cx-host-abi", "--executor="+replayExecutor, "--host-abi-replay="+recordPath)
			if replayed != recorded || code != valuetypes.CXSuccess {
				t.Errorf("recorded on %s, replayed on %s: exit %d and\n%s", executor, replayExecutor, code, replayed)
			}
			if entries, err := os.ReadDir(sandbox); err != nil || len(entries) != 0 {
				t.Errorf("the replay left %d files, %v", len(entries), err)
			}
		}
	}
	if records[0] != records[1] {
		t.Error("the loops write different records of one run")
	}
}

// The program copies the first byte of in.txt and the count its argument names,
// and ends with os.Exit.
const hostAbiReplaySource = `package main

import "sys/cx_host_abi"
import "sys/os"

func main() {
	global cx_host_abi.buffer_memory
	path, stored := cx_host_abi.string_create("in.txt")
	file, opened := cx_host_abi.file_open_read(path)
	buffer, address, created := cx_host_abi.buffer_create(8L)
	count, error := cx_host_abi.file_bytes_read(file, 0L, buffer, 0L, BYTECOUNT)
	printf("%d %d %d\n", count, error, cx_host_abi.buffer_memory[address])
	os.Exit(3)
}
`

func TestIntegrationHostAbiReplayDiffers(t *testing.T) {
	dir := t.TempDir()
	recordPath, input := filepath.Join(dir, "run.hostabi"), filepath.Join(dir, "in.txt")
	fileWrite := func(path string, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	program, other := filepath.Join(dir, "p.cx"), filepath.Join(dir, "other.cx")
	fileWrite(program, strings.ReplaceAll(hostAbiReplaySource, "BYTECOUNT", "2L"))
	fileWrite(other, strings.ReplaceAll(hostAbiReplaySource, "BYTECOUNT", "3L"))
	for _, executor := range []string{"old", "vm"} {
		fileWrite(input, "AB")
		arguments := []string{"--enable=file,cx-host-abi", "--executor=" + executor}
		out, code := hostAbiFileRun(t, dir, program, append(arguments, "--host-abi-record="+recordPath)...)
		if out != "2 0 65\n" || code != 3 {
			t.Fatalf("%s: exit %d\n%s", executor, code, out)
		}
		// The replay reads the old bytes from the record, not the new file.
		fileWrite(input, "ZZ")
		replay := append(arguments, "--host-abi-replay="+recordPath)
		if out, code = hostAbiFileRun(t, dir, program, replay...); out != "2 0 65\n" || code != 3 {
			t.Errorf("%s: replay exit %d\n%s", executor, code, out)
		}
		out, code = hostAbiFileRun(t, dir, other, replay...)
		if code != valuetypes.CXRuntimeError || !strings.Contains(out, "command 4, file_bytes-read, has other inputs than the record") {
			t.Errorf("%s: replay of another program exit %d\n%s", executor, code, out)
		}
	}
	record, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	fileWrite(recordPath, string(record[:len(record)-1]))
	for _, refused := range []struct{ argument, want string }{
		{"--host-abi-replay=" + recordPath, "the end of the record is damaged"},
		{"--host-abi-replay=" + input, "not a host ABI record"},
		{"--host-abi-replay=" + filepath.Join(dir, "missing"), "--host-abi-replay: "},
	} {
		if out, code := hostAbiFileRun(t, dir, program, "--enable=file,cx-host-abi", refused.argument); code != valuetypes.CXCompilationError || !strings.Contains(out, refused.want) {
			t.Errorf("%s: exit %d\n%s", refused.argument, code, out)
		}
	}
	if out, code := hostAbiFileRun(t, dir, program, "--host-abi-record=a", "--host-abi-replay=b"); code != valuetypes.CXCompilationError || !strings.Contains(out, "cannot both be given") {
		t.Errorf("both flags: exit %d\n%s", code, out)
	}
}
