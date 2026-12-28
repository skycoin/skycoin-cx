package cx

import (
	"bytes"
	"os"
	"testing"
)

// astSourceProgramRunOutputText writes source to fileName in a new working
// directory, runs it with cx and arguments as a user does, and returns the
// exit code and the standard output and standard error together.
func astSourceProgramRunOutputText(t *testing.T, fileName string, source string, arguments ...string) (int, string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(fileName, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	code := ProgramRun(append(arguments, fileName), ProgramRunOptions{
		ProgramRunOptionsStdoutWriter: &output,
		ProgramRunOptionsStderrWriter: &output,
	})
	return code, output.String()
}
