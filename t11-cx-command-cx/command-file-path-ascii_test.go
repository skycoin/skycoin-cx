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

// Every file flag of cx chain is refused when it is not a host path naming
// a file, in both spellings. Without -o, genesis writes chain.cxstate, apply
// writes over --state and publish writes chain.cxlog, and -o wins over each.
func TestIntegrationChainFilePathAscii(t *testing.T) {
	dir := t.TempDir()
	source, err := os.ReadFile(filepath.Join(chainTestExamples, "counter.cx"))
	if err != nil {
		t.Fatal(err)
	}
	sourceFilePathFilesWrite(t, dir, map[string]string{"counter.cx": string(source), "counter.calls": "bc.incCounter\nbc.addCounter 10\n"})
	spec, succeeded := sourceFilePathRun(t, dir, nil, "chain", "spec")
	if !succeeded {
		t.Fatalf("cx chain spec failed:\n%s", spec)
	}
	keys, succeeded := sourceFilePathRun(t, dir, nil, "chain", "key")
	keyFields := strings.Fields(keys)
	if !succeeded || len(keyFields) != 4 {
		t.Fatalf("cx chain key succeeded %v, printed\n%s", succeeded, keys)
	}
	sourceFilePathFilesWrite(t, dir, map[string]string{"chain.spec": spec, "secret.key": keyFields[3]})

	for _, refusal := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"genesis", "--spec", "caf\u00e9", "counter.cx"}, "flag --spec: " + commandFilePathRefusalWant},
		{[]string{"apply", "--spec", "chain.spec", "--state=caf\u00e9", "--call", "bc.incCounter"}, "flag --state: " + commandFilePathRefusalWant},
		{[]string{"genesis", "--spec", "chain.spec", "-o", "caf\u00e9", "counter.cx"}, "flag -o: " + commandFilePathRefusalWant},
		{[]string{"genesis", "--spec", "chain.spec", "--output", "states/", "counter.cx"}, "flag --output: path \"states/\" names a directory"},
		{[]string{"publish", "--spec", "chain.spec", "--calls", "caf\u00e9", "--secret-key", "secret.key", "counter.cx"}, "flag --calls: " + commandFilePathRefusalWant},
		{[]string{"publish", "--spec", "chain.spec", "--calls", "counter.calls", "--secret-key", strings.Repeat("k", 256), "counter.cx"}, "flag --secret-key: path of 256 bytes is longer than 255"},
		{[]string{"replay", "--spec", "chain.spec", "--log=caf\u00e9", "--public-key", keyFields[1], "counter.cx"}, "flag --log: " + commandFilePathRefusalWant},
	} {
		output, succeeded := sourceFilePathRun(t, dir, nil, append([]string{"chain"}, refusal.arguments...)...)
		if succeeded || !strings.Contains(output, refusal.want) {
			t.Errorf("cx chain %s succeeded %v, printed\n%s\nwant a refusal naming %q", strings.Join(refusal.arguments, " "), succeeded, output, refusal.want)
		}
	}

	chainRun := func(arguments ...string) string {
		t.Helper()
		output, succeeded := sourceFilePathRun(t, dir, nil, append([]string{"chain"}, arguments...)...)
		if !succeeded {
			t.Fatalf("cx chain %s failed:\n%s", strings.Join(arguments, " "), output)
		}
		return output
	}
	fileRead := func(fileName string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(dir, fileName))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	chainRun("genesis", "--spec", "chain.spec", "counter.cx")
	genesis := fileRead("chain.cxstate")
	chainRun("genesis", "--spec", "chain.spec", "-o", "genesis.cxstate", "counter.cx")
	if fileRead("genesis.cxstate") != genesis {
		t.Error("genesis -o wrote another state than genesis without it")
	}
	chainRun("apply", "--spec", "chain.spec", "--state", "genesis.cxstate", "-o", "next.cxstate", "--call", "bc.incCounter")
	if fileRead("genesis.cxstate") != genesis || fileRead("next.cxstate") == genesis {
		t.Error("apply -o changed --state or did not write the next state to -o")
	}
	chainRun("apply", "--spec", "chain.spec", "--state", "genesis.cxstate", "--call", "bc.incCounter")
	if fileRead("genesis.cxstate") != fileRead("next.cxstate") {
		t.Error("apply without -o did not write the next state over --state")
	}
	chainRun("publish", "--spec", "chain.spec", "--calls", "counter.calls", "--secret-key", "secret.key", "counter.cx")
	chainRun("publish", "--spec", "chain.spec", "--calls", "counter.calls", "--secret-key", "secret.key", "-o", "other.cxlog", "counter.cx")
	// The signatures differ between runs, so each log is checked by its replay.
	for _, logFileName := range []string{"chain.cxlog", "other.cxlog"} {
		if replayed := chainRun("replay", "--spec", "chain.spec", "--log", logFileName, "--public-key", keyFields[1], "counter.cx"); !strings.Contains(replayed, "Blockchain counter: 11") {
			t.Errorf("cx chain replay of %s printed\n%s\nwant the counter at 11", logFileName, replayed)
		}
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
