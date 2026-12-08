package cx

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-runtime-buildversion"
)

// cxVersionBuild builds cx from the root cx.go with the build flags flags
// and returns the path of the binary.
func cxVersionBuild(t *testing.T, flags ...string) string {
	cx := filepath.Join(t.TempDir(), "cx")
	if runtime.GOOS == "windows" {
		cx += ".exe"
	}
	build := exec.Command("go", append(append([]string{"build"}, flags...), "-o", cx, "..")...)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return cx
}

// cxVersionPrinted returns what cx --version prints, without the newline.
func cxVersionPrinted(t *testing.T, cx string) string {
	out, err := exec.Command(cx, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("cx --version: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// cx --version prints the module version the toolchain stamped into the
// binary, the version go version -m reads, with no -ldflags -X.
func TestIntegrationVersionBuildInfo(t *testing.T) {
	cx := cxVersionBuild(t, "-trimpath")
	out, err := exec.Command("go", "version", "-m", cx).CombinedOutput()
	if err != nil {
		t.Fatalf("go version -m: %v\n%s", err, out)
	}
	stamped := ""
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) >= 3 && fields[0] == "mod" && fields[1] == buildversion.ModulePath {
			stamped = fields[2]
		}
	}
	if stamped == "" {
		t.Fatalf("go version -m names no version of %s:\n%s", buildversion.ModulePath, out)
	}
	printed := cxVersionPrinted(t, cx)
	if stamped == "(devel)" {
		if !strings.HasPrefix(printed, "CX version (devel)") {
			t.Fatalf("cx --version printed %q, want the (devel) of a build without vcs", printed)
		}
		return
	}
	if want := "CX version " + stamped + " " + runtime.GOOS + "/" + runtime.GOARCH; printed != want {
		t.Fatalf("cx --version printed %q, want %q", printed, want)
	}
}

// A build without vcs stamps prints (devel), never a made-up number.
func TestIntegrationVersionWithoutVcs(t *testing.T) {
	cx := cxVersionBuild(t, "-buildvcs=false")
	want := "CX version (devel) " + runtime.GOOS + "/" + runtime.GOARCH
	if printed := cxVersionPrinted(t, cx); printed != want {
		t.Fatalf("cx --version printed %q, want %q", printed, want)
	}
}
