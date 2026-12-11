package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-hosttrace"
)

// commandFilePathRefusalWant is the refusal of the host path "caf\u00e9".
const commandFilePathRefusalWant = "path \"caf\u00e9\" holds byte 0xc3 at offset 3"

// cx --trace refuses a path that is not a host path naming a file before the
// program runs, and writes the trace to one that is.
func TestIntegrationTraceFilePathAscii(t *testing.T) {
	dir := t.TempDir()
	sourceFilePathFilesWrite(t, dir, map[string]string{"main.cx": "package main\n\nfunc main() {\n\ti32.print(1234567)\n}\n"})
	for _, refusal := range []struct {
		traceText string
		want      string
	}{
		{"caf\u00e9", commandFilePathRefusalWant},
		{"traces/", "path \"traces/\" names a directory"},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, "--trace="+refusal.traceText, "main.cx")
		if succeeded || !strings.Contains(output, "cannot open the --trace file: "+refusal.want) || strings.Contains(output, "1234567") {
			t.Errorf("cx --trace=%s succeeded %v, printed\n%s\nwant a refusal naming %q", refusal.traceText, succeeded, output, refusal.want)
		}
	}
	output, succeeded := sourceFilePathRun(t, dir, nil, "--trace=run.trace", "main.cx")
	trace, err := os.ReadFile(filepath.Join(dir, "run.trace"))
	if !succeeded || !strings.Contains(output, "1234567") || err != nil || !strings.HasPrefix(string(trace), string(hosttrace.TraceTextHeader)) {
		t.Errorf("cx --trace=run.trace succeeded %v, printed\n%s\nwrote %q, %v", succeeded, output, trace, err)
	}
}

// cx shell refuses a script argument that is not a host path naming a file,
// and runs one that is.
func TestIntegrationShellScriptPathAscii(t *testing.T) {
	dir := t.TempDir()
	sourceFilePathFilesWrite(t, dir, map[string]string{"greet.sh": "echo \"hello $1\"\n"})
	for _, refusal := range []struct {
		scriptText string
		want       string
	}{
		{"caf\u00e9", commandFilePathRefusalWant},
		{"scripts/", "path \"scripts/\" names a directory"},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, "shell", refusal.scriptText)
		if succeeded || !strings.Contains(output, "cx shell: script: "+refusal.want) {
			t.Errorf("cx shell %s succeeded %v, printed\n%s\nwant a refusal naming %q", refusal.scriptText, succeeded, output, refusal.want)
		}
	}
	if output, succeeded := sourceFilePathRun(t, dir, nil, "shell", "greet.sh", "world"); !succeeded || output != "hello world\n" {
		t.Errorf("cx shell greet.sh world succeeded %v, printed %q, want hello world", succeeded, output)
	}
}
