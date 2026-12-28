package cx

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// sourceRunStreams runs source as fileName in a new folder and returns the
// exit code, stdout and stderr of the run.
func sourceRunStreams(t *testing.T, fileName string, source string, arguments ...string) (code int, stdout string, stderr string) {
	t.Helper()
	directory := t.TempDir()
	program := filepath.Join(directory, fileName)
	if err := os.WriteFile(program, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdoutBuffer, stderrBuffer bytes.Buffer
	code = ProgramRun(append(append([]string{"--sandbox=" + directory}, arguments...), program), ProgramRunOptions{
		ProgramRunOptionsStdoutWriter: &stdoutBuffer,
		ProgramRunOptionsStderrWriter: &stderrBuffer,
	})
	return code, stdoutBuffer.String(), stderrBuffer.String()
}
