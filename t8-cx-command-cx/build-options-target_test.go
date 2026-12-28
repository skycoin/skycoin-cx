package cx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// TestFunctionalBuildOptionsTarget checks that cx build reads each --target
// spelling into its code, core without one, refuses one it does not know,
// and keeps the text of --llvm-linker and --llvm-stack-bytes as given.
func TestFunctionalBuildOptionsTarget(t *testing.T) {
	for _, c := range []struct {
		arguments   []string
		target      buildTargetCode
		linkerName  string
		stackBytes  string
		problemText string
	}{
		{arguments: []string{"main.cx"}, target: buildTargetCodeCore},
		{arguments: []string{"--target=core", "main.cx"}, target: buildTargetCodeCore},
		{arguments: []string{"--target=llvm", "main.cx"}, target: buildTargetCodeLlvm},
		{arguments: []string{"--target", "image", "main.cx"}, target: buildTargetCodeImage},
		{arguments: []string{"-target=image", "--recursion-refuse", "main.cx"}, target: buildTargetCodeImage},
		{arguments: []string{"--target=wasm", "main.cx"}, problemText: `unknown --target "wasm", want core, llvm or image`},
		{arguments: []string{"--target=", "--recursion-refuse", "main.cx"}, problemText: "--recursion-refuse needs --target=llvm or image, which build the call graph"},
		{arguments: []string{"--recursion-refuse", "main.cx"}, problemText: "--recursion-refuse needs --target=llvm or image, which build the call graph"},
		{arguments: []string{"--target=llvm", "--llvm-linker=tinygo", "--llvm-stack-guard", "--llvm-stack-bytes", "4096", "main.cx"}, target: buildTargetCodeLlvm, linkerName: "tinygo", stackBytes: "4096"},
		{arguments: []string{"--target=llvm", "--llvm-stack-bytes=4096", "main.cx"}, problemText: "--llvm-stack-bytes needs --llvm-stack-guard"},
	} {
		options, problemText := buildOptionsParse(c.arguments)
		if problemText != c.problemText {
			t.Errorf("%q gave the problem %q, want %q", c.arguments, problemText, c.problemText)
			continue
		}
		if problemText != "" {
			continue
		}
		if options.buildOptionsTarget != c.target || options.buildOptionsLlvmLinkerName != c.linkerName || options.buildOptionsLlvmStackBytesText != c.stackBytes {
			t.Errorf("%q gave target %d linker %q stack bytes %q, want %d %q %q", c.arguments, options.buildOptionsTarget, options.buildOptionsLlvmLinkerName, options.buildOptionsLlvmStackBytesText, c.target, c.linkerName, c.stackBytes)
		}
		if len(options.buildOptionsCompile) != 1 || options.buildOptionsCompile[0] != "main.cx" {
			t.Errorf("%q left %q for the compiler, want main.cx", c.arguments, options.buildOptionsCompile)
		}
	}
	for code, text := range buildTargetTexts {
		if found, known := buildTargetCodeFind(text); !known || found != buildTargetCode(code) {
			t.Errorf("--target=%s reads as %d %v, want %d", text, found, known, code)
		}
	}
}

// TestIntegrationBuildTargetCodes checks what each --target code changes in
// cx build: image names the output after the source with .cximage, and llvm
// compiles the program for the executor llvm, which cx.Executor reads.
func TestIntegrationBuildTargetCodes(t *testing.T) {
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "seven.cx"), []byte("package main\n\nfunc main() {\n\ti32.print(7)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	image := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, directory, "", buildCommand, "--target=image", "seven.cx")
	if _, err := os.Stat(filepath.Join(directory, "seven"+buildImageExtension)); image.exitCode != valuetypes.CXSuccess || err != nil {
		t.Errorf("cx build --target=image: exit code %d, stderr %q, output %v", image.exitCode, image.stderr, err)
	}
	executorSource := "package main\n\nfunc main() {\n\t#if cx.Executor == \"llvm\" {\n\t\ti32.print(1)\n\t} #else {\n\t\tnotDeclared()\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(directory, "executor.cx"), []byte(executorSource), 0o644); err != nil {
		t.Fatal(err)
	}
	llvm := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, directory, "", buildCommand, "--target=llvm", "executor.cx", "-o", "executor"+buildLlvmExtension)
	if _, err := os.Stat(filepath.Join(directory, "executor"+buildLlvmExtension)); llvm.exitCode != valuetypes.CXSuccess || err != nil {
		t.Errorf("cx build --target=llvm: exit code %d, stderr %q, output %v", llvm.exitCode, llvm.stderr, err)
	}
}
