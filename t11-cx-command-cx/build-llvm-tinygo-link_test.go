package cx

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// buildLlvmTinygoTestPrograms print every kind of number the runtime
// formats and stop with an error. TinyGo links a C library whose printf
// may format no float and no 64 bit integer.
var buildLlvmTinygoTestPrograms = []struct{ name, source string }{
	{"hello", "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(\"hello from tinygo\")\n}\n"},
	{"numbers", `package main

func main() {
	var big i64 = -9223372036854775807L
	var huge ui64 = 18446744073709551615UL
	i64.print(big)
	ui64.print(huge)
	i32.print(-2147483647)
	var third f64 = 1.0D / 3.0D
	var tenth f32 = 0.1
	f64.print(third)
	f32.print(tenth)
	f64.print(1.5e300D)
	f64.print(0.00001D)
	printf("%f %f\n", tenth, third)
}
`},
	{"divide", "package main\n\nfunc main() {\n\tvar zero i32\n\ti32.print(7 / zero)\n}\n"},
}

// TestIntegrationBuildLlvmTinygo links each program with TinyGo for the host and checks
// that it prints what cx prints and exits as cx exits. It needs tinygo.
func TestIntegrationBuildLlvmTinygo(t *testing.T) {
	if buildLlvmTinygo() == "" {
		t.Skip("no tinygo on this machine")
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, program := range buildLlvmTinygoTestPrograms {
		source := program.name + ".cx"
		if err := os.WriteFile(filepath.Join(dir, source), []byte(program.source), 0o644); err != nil {
			t.Fatal(err)
		}
		want := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", "--executor=vm", source)
		output := filepath.Join(dir, program.name)
		build := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, dir, "", buildCommand, "--target="+buildTargetLlvm, "--llvm-linker="+buildLlvmLinkerTinygo, source, "-o", output)
		if build.exitCode != valuetypes.CXSuccess {
			t.Fatalf("%s: cx build exit code %d, stderr %s", program.name, build.exitCode, build.stderr)
		}
		run := executionRecordProcess(t, output, nil, dir, "")
		wantStdout := want.stdout
		if cut := bytes.Index(wantStdout, executionRecordCallStack); cut >= 0 {
			wantStdout = append(wantStdout[:cut:cut], '\n')
		}
		if run.exitCode != want.exitCode || string(run.stdout) != string(wantStdout) {
			t.Errorf("%s: exit code %d stdout %q, cx gives %d %q", program.name, run.exitCode, run.stdout, want.exitCode, wantStdout)
		}
	}
}

// buildLlvmToolchainStandInScript stands in for clang or tinygo. It logs
// each call to CX_STAND_IN_LOG, answers tinygo info and version from the
// CX_STAND_IN_* variables, keeps the main.go of tinygo build and writes
// every -o file.
const buildLlvmToolchainStandInScript = `#!/bin/sh
echo "$(basename "$0") $*" >> "$CX_STAND_IN_LOG"
case "$1" in
info) printf '{"llvm-target": "%s", "cpu": "%s", "features": "%s"%s}\n' "$CX_STAND_IN_TRIPLE" "$CX_STAND_IN_CPU" "$CX_STAND_IN_FEATURES" "$CX_STAND_IN_STACK"; exit 0 ;;
version) echo "$CX_STAND_IN_VERSION"; exit 0 ;;
build) cp main.go "$CX_STAND_IN_LOG.main.go" ;;
esac
while [ $# -gt 0 ]; do
	if [ "$1" = "-o" ]; then : > "$2"; fi
	shift
done
`

// cx build --target=llvm picks clang or tinygo, refuses flags that do not go
// together, and passes tinygo the triple, cpu, features, scheduler and stack
// of its target. Stand-in scripts take the place of clang and tinygo.
func TestIntegrationBuildLlvmToolchainChoice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in toolchain is a shell script")
	}
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	for _, name := range []string{"clang", "tinygo"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(buildLlvmToolchainStandInScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, "seven.cx"), []byte("package main\n\nfunc main() {\n\ti32.print(7)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clang, tinygo, missing := filepath.Join(directory, "clang"), filepath.Join(directory, "tinygo"), "cx-no-such-tool"
	llvm23 := "tinygo version 0.44.0 linux/amd64 (using go version go1.27.3 and LLVM version 23.1.3)"
	llvm20 := "tinygo version 0.39.0 linux/amd64 (using go version go1.25.0 and LLVM version 20.1.1)"
	llvm22 := "tinygo version 0.40.0 linux/amd64 (using go version go1.25.0 and LLVM version 22.1.0)"
	llvm21 := "tinygo version 0.39.0 linux/amd64 (using go version go1.25.0 and LLVM version 21.1.0)"
	cases := []struct {
		name            string
		clang, tinygo   string
		arguments       []string
		triple, version string
		cpu, features   string
		stack           string
		problem         string
		calls           []string
		absent          []string
		mainText        string
	}{
		{name: "clang first", clang: clang, tinygo: tinygo, calls: []string{"\nclang "}, absent: []string{"tinygo "}},
		{name: "tinygo without clang", clang: missing, tinygo: tinygo, triple: "x86_64-unknown-linux", calls: []string{"tinygo info -json\n", "tinygo build "}, absent: []string{"\nclang ", "-scheduler"}},
		{name: "neither", clang: missing, tinygo: missing, problem: "found no clang"},
		{name: "linker flag", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-linker=tinygo"}, triple: "x86_64-unknown-linux", calls: []string{"tinygo build "}, absent: []string{"\nclang "}},
		{name: "clang flag without clang", clang: missing, tinygo: tinygo, arguments: []string{"--llvm-linker=clang"}, problem: "found no clang"},
		{name: "unknown linker", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-linker=gcc"}, problem: `unknown --llvm-linker "gcc"`},
		{name: "target with clang", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-linker=clang", "--llvm-tinygo-target=pico"}, problem: "--llvm-tinygo-target needs --llvm-linker=tinygo"},
		{name: "board", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=pico"}, triple: "thumbv6m-unknown-unknown-eabi", cpu: "cortex-m0plus", features: "+armv6-m,+soft-float", stack: `, "default-stack-size": 4096`,
			calls:    []string{"tinygo info -json -target=pico", "--target=thumbv6m-unknown-unknown-eabi -Xclang -target-cpu -Xclang cortex-m0plus -Xclang -target-feature -Xclang +armv6-m -Xclang -target-feature -Xclang +soft-float", "tinygo build -o ", "-target=pico -no-debug ."},
			absent:   []string{"\nclang ", "-scheduler", "tinygo version"},
			mainText: "-DCX_RT_STACK_SIZE=4096 "},
		{name: "wasi on LLVM 23", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasip1"}, triple: "wasm32-unknown-wasi", version: llvm23, cpu: "generic",
			calls:    []string{"tinygo version", "--target=wasm32-unknown-wasip1 -o ", "-target=wasip1 -no-debug -scheduler=none ."},
			absent:   []string{"-target-cpu"},
			mainText: "-DCX_RT_STACK_SIZE=65536 "},
		{name: "wasi on LLVM 22", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasip1"}, triple: "wasm32-unknown-wasi", version: llvm22,
			calls: []string{"--target=wasm32-unknown-wasip1 -o "}},
		{name: "wasi on LLVM 21", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasip1"}, triple: "wasm32-unknown-wasi", version: llvm21,
			calls: []string{"--target=wasm32-unknown-wasi -o "}},
		{name: "wasi on LLVM 20", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasip1"}, triple: "wasm32-unknown-wasi", version: llvm20,
			calls: []string{"--target=wasm32-unknown-wasi -o ", "-scheduler=none ."}},
		{name: "wasi without a version", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasip1"}, triple: "wasm32-unknown-wasi", version: "no version here",
			calls: []string{"--target=wasm32-unknown-wasi -o "}},
		{name: "other wasm", clang: clang, tinygo: tinygo, arguments: []string{"--llvm-tinygo-target=wasm"}, triple: "wasm32-unknown-unknown",
			calls: []string{"--target=wasm32-unknown-unknown -o ", "-scheduler=none ."}, absent: []string{"tinygo version"}},
	}
	for index, c := range cases {
		log := filepath.Join(directory, fmt.Sprintf("calls%d.txt", index))
		environment := []string{"CX_TEST_RUN_MAIN=1", buildLlvmClangEnv + "=" + c.clang, buildLlvmTinygoEnv + "=" + c.tinygo, buildLlvmTinygoFlagsEnv + "=",
			"CX_STAND_IN_LOG=" + log, "CX_STAND_IN_TRIPLE=" + c.triple, "CX_STAND_IN_VERSION=" + c.version, "CX_STAND_IN_CPU=" + c.cpu, "CX_STAND_IN_FEATURES=" + c.features, "CX_STAND_IN_STACK=" + c.stack}
		arguments := append(append([]string{buildCommand, "--target=" + buildTargetLlvm}, c.arguments...), "seven.cx", "-o", filepath.Join(directory, fmt.Sprintf("seven%d", index)))
		build := executionRecordProcess(t, executable, environment, directory, "", arguments...)
		if c.problem != "" {
			if build.exitCode == valuetypes.CXSuccess || !strings.Contains(string(build.stderr), c.problem) {
				t.Errorf("%s: exit code %d stderr %q, want a failure naming %q", c.name, build.exitCode, build.stderr, c.problem)
			}
			continue
		}
		if build.exitCode != valuetypes.CXSuccess {
			t.Errorf("%s: exit code %d stderr %s", c.name, build.exitCode, build.stderr)
			continue
		}
		calls, err := os.ReadFile(log)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		text := "\n" + string(calls)
		for _, want := range c.calls {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the calls lack %q:%s", c.name, want, text)
			}
		}
		for _, unwanted := range c.absent {
			if strings.Contains(text, unwanted) {
				t.Errorf("%s: the calls have %q:%s", c.name, unwanted, text)
			}
		}
		if c.mainText != "" {
			mainGo, err := os.ReadFile(log + ".main.go")
			if err != nil || !bytes.Contains(mainGo, []byte(c.mainText)) {
				t.Errorf("%s: main.go lacks %q: %v", c.name, c.mainText, err)
			}
		}
	}
}
