package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// Every file system backing gives a program the same output and exit code,
// decision D170. Each program runs in a sandbox that starts empty.
func TestIntegrationFileSystemBackingsDeterministic(t *testing.T) {
	programs := []string{"test-file-system-backing.cx", "test-os-directory.cx", "test-os-read-write-sync-remove.cx", "test-os-write-slice-size.cx"}
	backings := []sandbox.FileSystemBackingName{sandbox.FileSystemBackingOs, sandbox.FileSystemBackingMemory}
	for _, program := range programs {
		path, err := filepath.Abs(testsProgramPathText(program))
		if err != nil {
			t.Fatal(err)
		}
		var firstOutput string
		var firstCode int
		for i, backing := range backings {
			cmd := exec.Command(os.Args[0], "--enable=file", "--file-system="+string(backing), "--sandbox", t.TempDir(), path)
			cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
			out, err := cmd.CombinedOutput()
			if _, exited := err.(*exec.ExitError); err != nil && !exited {
				t.Fatal(err)
			}
			code := cmd.ProcessState.ExitCode()
			if code != 0 {
				t.Errorf("%s on %s exited with %d:\n%s", program, backing, code, out)
			}
			if i == 0 {
				firstOutput, firstCode = string(out), code
				continue
			}
			if string(out) != firstOutput || code != firstCode {
				t.Errorf("%s on %s gave exit %d and\n%s\nbut on %s exit %d and\n%s", program, backing, code, out, backings[0], firstCode, firstOutput)
			}
		}
	}
}
