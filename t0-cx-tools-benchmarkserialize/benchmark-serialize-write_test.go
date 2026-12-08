package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin/src/cipher/encoder"
)

func TestMain(m *testing.M) {
	if os.Getenv("BENCHMARKSERIALIZE_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestFunctionalBenchmarkSerializeWritesFile runs the benchmark in a
// directory. It prints its three timings and leaves the file serial with the
// serialized arrays, written with mode 0644 before the umask (#155, #178).
func TestFunctionalBenchmarkSerializeWritesFile(t *testing.T) {
	directory := t.TempDir()
	command := exec.Command(os.Args[0])
	command.Dir = directory
	command.Env = append(os.Environ(), "BENCHMARKSERIALIZE_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("benchmark: %v\n%s", err, output)
	}
	lines := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "s\t") || !strings.HasPrefix(lines[1], "s+w\t") || !strings.HasPrefix(lines[2], "w\t") {
		t.Errorf("output %q, want the s, s+w and w timings", output)
	}
	written, err := os.ReadFile(filepath.Join(directory, "serial"))
	if err != nil {
		t.Fatal(err)
	}
	want := encoder.Serialize(Arrays{Ints: []int32{1, 2, 3}, Floats: []float32{1.0, 2.0, 3.0}})
	if len(written) == 0 || string(written) != string(want) {
		t.Errorf("serial holds %x, want %x", written, want)
	}
	fileStat, err := os.Stat(filepath.Join(directory, "serial"))
	if err != nil {
		t.Fatal(err)
	}
	if fileStat.Mode()&os.ModeSticky != 0 || fileStat.Mode().Perm()&0o400 == 0 {
		t.Errorf("mode %v, want 0644 before the umask", fileStat.Mode())
	}
}

// The structs had only unexported fields, which the encoder skips, so the
// benchmark serialized and wrote nothing. See #178.
func TestStructsSerializeToBytes(t *testing.T) {
	for name, v := range map[string]interface{}{"Point": Point{}, "Arrays": Arrays{}, "Structs": Structs{}} {
		if n := len(encoder.Serialize(v)); n == 0 {
			t.Errorf("%s serialized to 0 bytes", name)
		}
	}
}
