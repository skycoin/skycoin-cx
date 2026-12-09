package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fuzzerRunMainEnvironment makes the test binary run main, so a test
// runs the command as a person does.
const fuzzerRunMainEnvironment = "CX_FUZZER_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(fuzzerRunMainEnvironment) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// tokenfuzzerRun runs the command with arguments and returns whether it
// succeeded and what it printed.
func tokenfuzzerRun(t *testing.T, arguments ...string) (bool, string) {
	t.Helper()
	command := exec.Command(os.Args[0], arguments...)
	command.Env = append(os.Environ(), fuzzerRunMainEnvironment+"=1")
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		t.Fatal(err)
	}
	return err == nil, string(output)
}

// The token file of -o is written, an -o that is not a host path is refused
// before the tokens are made, and a file that cannot be written fails.
func TestIntegrationTokenFuzzerOutput(t *testing.T) {
	dir := t.TempDir()
	tokensPath := filepath.Join(dir, "tokens.txt")
	if succeeded, output := tokenfuzzerRun(t, "-o", tokensPath, "-b", "1", "-c", "1"); !succeeded || !strings.Contains(output, "Completed.") {
		t.Fatalf("tokenfuzzer -o %s succeeded %v, printed\n%s", tokensPath, succeeded, output)
	}
	if tokens, err := os.ReadFile(tokensPath); err != nil || len(tokens) == 0 {
		t.Errorf("tokenfuzzer wrote %d bytes, %v, want the tokens", len(tokens), err)
	}
	for _, refusal := range []struct {
		outputText string
		want       string
	}{
		{"caf\u00e9.txt", "invalid -o: path \"caf\u00e9.txt\" holds byte 0xc3 at offset 3"},
		{strings.Repeat("t", 256), "invalid -o: path of 256 bytes is longer than 255"},
		{filepath.Join(dir, "missing", "tokens.txt"), "cannot write -o"},
	} {
		succeeded, output := tokenfuzzerRun(t, "-o", refusal.outputText, "-b", "1", "-c", "1")
		if succeeded || !strings.Contains(output, refusal.want) {
			t.Errorf("tokenfuzzer -o %s succeeded %v, printed\n%s\nwant %q", refusal.outputText, succeeded, output, refusal.want)
		}
	}
}
