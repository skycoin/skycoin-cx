package assert

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const sharedInvariantTestEnv = "CX_ASSERT_TEST_CASE"

// TestIntegrationSharedInvariantChild is the subprocess body. It does nothing in a normal run.
func TestIntegrationSharedInvariantChild(t *testing.T) {
	if os.Getenv(sharedInvariantTestEnv) == "" {
		t.Skip("subprocess only")
	}
	defer os.Stderr.WriteString("deferred function ran") //nolint:errcheck // the parent reads what arrives
	SharedInvariantTrue(true, "holds")
	SharedInvariantTrue(false, "the shared table is damaged")
	os.Stderr.WriteString("returned after a failed assert") //nolint:errcheck // the parent reads what arrives
}

func TestIntegrationSharedInvariantEndsTheProcess(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestIntegrationSharedInvariantChild$")
	cmd.Env = append(os.Environ(), sharedInvariantTestEnv+"=1")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitCode {
		t.Fatalf("exit = %v, want status %d\nstderr:\n%s", err, ExitCode, stderr.String())
	}
	text := stderr.String()
	for _, want := range []string{"assert failed: shared invariant violated at ", "shared-invariant_test.go:20: the shared table is damaged", "goroutine "} {
		if !strings.Contains(text, want) {
			t.Errorf("stderr lacks %q:\n%s", want, text)
		}
	}
	for _, bad := range []string{"deferred function ran", "returned after a failed assert"} {
		if strings.Contains(text, bad) {
			t.Errorf("stderr has %q, the assert did not end the process at once", bad)
		}
	}
}
