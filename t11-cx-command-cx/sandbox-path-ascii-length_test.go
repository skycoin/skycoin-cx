package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sandboxPathOfLength returns a relative path of length bytes made of
// elements of at most 50 bytes, so no single element nears a file system limit.
func sandboxPathOfLength(length int) string {
	var elements []string
	for remaining := length; remaining > 0; {
		elementLength := min(50, remaining)
		if remaining-elementLength == 1 {
			elementLength--
		}
		elements = append(elements, strings.Repeat("d", elementLength))
		remaining -= elementLength + 1
	}
	return strings.Join(elements, "/")
}

// A program path of 255 bytes of printable ASCII, a space included, is
// created, and one of 256 bytes or holding a byte that is not printable ASCII
// is refused with a text that names the rule and the offset of the byte.
func TestIntegrationProgramPathAsciiAndLength(t *testing.T) {
	sandbox := filepath.Join(t.TempDir(), "sandbox")
	accepted := []string{sandboxPathOfLength(255), "my file~.txt"}
	refused := map[string]string{
		sandboxPathOfLength(256): "longer than 255 bytes",
		"caf\u00e9.txt":          "holds byte 0xc3 at offset 3, a path holds only printable ASCII, 0x20 to 0x7e",
		"\u65e5\u672c.txt":       "holds byte 0xe6 at offset 0",
		"a\U0001f600.txt":        "holds byte 0xf0 at offset 1",
		"a\tb.txt":               "holds byte 0x09 at offset 1",
		"a\x1fb.txt":             "holds byte 0x1f at offset 1",
		"ab\x7fc.txt":            "holds byte 0x7f at offset 2",
	}
	for _, path := range append(append([]string{}, accepted...), sandboxPathOfLength(256)) {
		if err := os.MkdirAll(filepath.Join(sandbox, filepath.Dir(filepath.FromSlash(path))), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var source strings.Builder
	source.WriteString("package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tvar h i32\n")
	for _, path := range accepted {
		source.WriteString("\th = os.Create(" + sandboxPathCxQuote(path) + ")\n\ttest(h >= 0, true, " + sandboxPathCxQuote("create "+path) + ")\n\ttest(os.Close(h), true, \"close\")\n")
	}
	for path := range refused {
		source.WriteString("\ttest(os.Create(" + sandboxPathCxQuote(path) + "), -1, \"create a refused path\")\n")
		source.WriteString("\tStartCPUProfile(" + sandboxPathCxQuote(path) + ", 100)\n")
	}
	source.WriteString("}\n")
	program := filepath.Join(t.TempDir(), "paths.cx")
	if err := os.WriteFile(program, []byte(source.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=file", "--sandbox", sandbox, program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, output)
	}
	for _, path := range accepted {
		if _, err := os.Stat(filepath.Join(sandbox, filepath.FromSlash(path))); err != nil {
			t.Errorf("%q of %d bytes was not created: %v", path, len(path), err)
		}
	}
	for path, want := range refused {
		if _, err := os.Lstat(filepath.Join(sandbox, filepath.FromSlash(path))); err == nil {
			t.Errorf("%q was created", path)
		}
		if !strings.Contains(string(output), want) {
			t.Errorf("no %q in the output for %q:\n%s", want, path, output)
		}
	}
}

// sandboxPathCxQuote is sandboxCxQuote that also writes the control bytes
// as octal escapes, which CX takes.
func sandboxPathCxQuote(s string) string {
	quoted := sandboxCxQuote(s)
	for _, control := range []string{"\t", "\x1f", "\x7f"} {
		quoted = strings.ReplaceAll(quoted, control, fmt.Sprintf("\\%03o", control[0]))
	}
	return quoted
}
