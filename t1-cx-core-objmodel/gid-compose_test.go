package objmodel

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
)

const gidTestCaseEnv = "CX_OBJMODEL_GID_TEST_CASE"

var gidTestCases = map[string]func(){
	"tag zero":       func() { GidCompose(0, 1, 0) },
	"tag high":       func() { GidCompose(0x80, 1, 0) },
	"generation 0":   func() { GidCompose(1, 0, 0) },
	"generation max": func() { GidCompose(1, GidGenerationLast, 0) },
	"check nil":      func() { GidAssertFailure(GidNil, 1, 4) },
	"check negative": func() { GidAssertFailure(-5, 1, 4) },
	"check tag":      func() { GidAssertFailure(GidCompose(2, 1, 0), 1, 4) },
	"check index":    func() { GidAssertFailure(GidCompose(1, 1, 4), 1, 4) },
}

func TestGidAssertChild(t *testing.T) {
	name := os.Getenv(gidTestCaseEnv)
	if name == "" {
		t.Skip("subprocess only")
	}
	gidTestCases[name]()
	t.Fatal("returned after a failed assert")
}

func TestGidAssert(t *testing.T) {
	for name := range gidTestCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestGidAssertChild$")
			cmd.Env = append(os.Environ(), gidTestCaseEnv+"="+name)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			err := cmd.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != assert.ExitCode {
				t.Fatalf("exit = %v, want status %d\nstderr:\n%s", err, assert.ExitCode, stderr.String())
			}
			if !strings.Contains(stderr.String(), "assert failed: precondition") {
				t.Errorf("stderr lacks the precondition assert:\n%s", stderr.String())
			}
			if strings.HasPrefix(name, "check ") && !strings.Contains(stderr.String(), "CXProgram Gid") {
				t.Errorf("stderr lacks the type name of tag 1:\n%s", stderr.String())
			}
		})
	}
}

func TestGidAssertFailureReturnsOnAWellFormedGid(t *testing.T) {
	GidAssertFailure(GidCompose(1, 7, 3), 1, 4)
}
