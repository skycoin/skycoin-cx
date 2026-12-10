package cx

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-runtime-buildversion"
)

// versionDependencyFiles are the files of skycoin-cx that a program printing
// buildversion.Version needs, keyed by slash separated path.
func versionDependencyFiles(t *testing.T) map[string][]byte {
	files := map[string][]byte{
		"go.mod": []byte("module " + buildversion.ModulePath + "\n\ngo 1.24\n"),
	}
	sourcePaths, err := filepath.Glob(filepath.Join("..", "t0-cx-runtime-buildversion", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sourcePath := range sourcePaths {
		if strings.HasSuffix(sourcePath, "_test.go") {
			continue
		}
		source, err := os.ReadFile(sourcePath)
		if err != nil {
			t.Fatal(err)
		}
		files["t0-cx-runtime-buildversion/"+filepath.Base(sourcePath)] = source
	}
	return files
}

// versionProxyModuleWrite writes the module modulePath at version into the
// file module proxy at proxy, holding files.
func versionProxyModuleWrite(t *testing.T, proxy string, modulePath string, version string, files map[string][]byte) {
	directory := filepath.Join(proxy, filepath.FromSlash(modulePath), "@v")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, content []byte) {
		if err := os.WriteFile(filepath.Join(directory, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("list", []byte(version+"\n"))
	write(version+".info", []byte(`{"Version":"`+version+`","Time":"2026-12-01T00:00:00Z"}`))
	write(version+".mod", files["go.mod"])
	archive, err := os.Create(filepath.Join(directory, version+".zip"))
	if err != nil {
		t.Fatal(err)
	}
	zipWriter := zip.NewWriter(archive)
	for name, content := range files {
		entry, err := zipWriter.Create(modulePath + "@" + version + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

// versionDependencyCommand returns the go or git command name with
// arguments, run in directory with the module proxy at proxy and a module
// cache of its own.
func versionDependencyCommand(directory string, proxy string, cache string, name string, arguments ...string) *exec.Cmd {
	command := exec.Command(name, arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GOPROXY=file://"+filepath.ToSlash(proxy), "GOSUMDB=off", "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=mod -modcacherw", "GOMODCACHE="+cache)
	return command
}

// A program that links cx as a dependency, as skywire does, prints the
// version of cx it required, the version of the module that replaced it,
// or for a directory replacement (devel) and the commit of the program.
func TestIntegrationVersionCxAsDependency(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the module proxy is a file:// URL of a Unix path")
	}
	files := versionDependencyFiles(t)
	proxy, cache := t.TempDir(), t.TempDir()
	versionProxyModuleWrite(t, proxy, buildversion.ModulePath, "v0.9.1", files)
	versionProxyModuleWrite(t, proxy, "github.com/0magnet/skycoin-cx", "v0.9.2", files)
	replacement := t.TempDir()
	for name, content := range files {
		path := filepath.Join(replacement, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name    string
		replace string
		commit  bool
		dirty   bool
		want    string
	}{
		{"required at a version", "", false, false, "v0.9.1"},
		{"replaced by another module", "github.com/0magnet/skycoin-cx v0.9.2", false, false, "v0.9.2"},
		{"replaced by a directory, no vcs", replacement, false, false, "(devel)"},
		{"replaced by a directory, committed", replacement, true, false, "(devel) COMMIT"},
		{"replaced by a directory, changed", replacement, true, true, "(devel) COMMIT+dirty"},
	}
	for _, linked := range cases {
		t.Run(linked.name, func(t *testing.T) {
			program := t.TempDir()
			module := "module example.com/linker\n\ngo 1.24\n\nrequire " + buildversion.ModulePath + " v0.9.1\n"
			if linked.replace != "" {
				module += "\nreplace " + buildversion.ModulePath + " => " + linked.replace + "\n"
			}
			source := "package main\n\nimport (\n\t\"fmt\"\n\n\t\"" + buildversion.ModulePath + "/t0-cx-runtime-buildversion\"\n)\n\nfunc main() {\n\tfmt.Println(buildversion.Version())\n}\n"
			for name, content := range map[string]string{"go.mod": module, "main.go": source} {
				if err := os.WriteFile(filepath.Join(program, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			run := func(name string, arguments ...string) string {
				out, err := versionDependencyCommand(program, proxy, cache, name, arguments...).CombinedOutput()
				if err != nil {
					t.Fatalf("%s %v: %v\n%s", name, arguments, err, out)
				}
				return strings.TrimSpace(string(out))
			}
			run("go", "mod", "tidy")
			want, buildFlag := linked.want, "-buildvcs=false"
			if linked.commit {
				run("git", "init", "-q")
				run("git", "add", ".")
				run("git", "-c", "user.name=cx", "-c", "user.email=cx@example.com", "commit", "-q", "-m", "linker")
				want = strings.ReplaceAll(want, "COMMIT", run("git", "rev-parse", "HEAD"))
				buildFlag = "-buildvcs=true"
			}
			if linked.dirty {
				if err := os.WriteFile(filepath.Join(program, "main.go"), []byte(source+"\n// changed\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			executable := filepath.Join(t.TempDir(), "linker")
			run("go", "build", buildFlag, "-o", executable, ".")
			if printed := run(executable); printed != want {
				t.Errorf("printed %q, want %q", printed, want)
			}
		})
	}
}
