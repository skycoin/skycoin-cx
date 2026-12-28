package cx

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t0-cx-runtime-buildversion"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-corearchive"
)

// coresTestArchive writes stand-in cores for this platform, each its own
// name, and returns the archive of them for goos/goarch.
func coresTestArchive(t *testing.T, goos string, goarch string) []byte {
	t.Helper()
	directoryText := t.TempDir()
	directory, err := hostpath.CoreDirectoryNew(directoryText)
	if err != nil {
		t.Fatal(err)
	}
	for _, libraries := range corearchive.LibrarySets {
		name := string(corearchive.FileName(libraries, corearchive.PlatformOperatingSystemName(goos)))
		if err := os.WriteFile(filepath.Join(directoryText, name), []byte("archived "+name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var archive bytes.Buffer
	if err := corearchive.Write(&archive, directory, corearchive.PlatformOperatingSystemName(goos), corearchive.PlatformArchitectureName(goarch)); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

// coresTestDirectory returns directoryText as a core directory.
func coresTestDirectory(t *testing.T, directoryText string) hostpath.CoreDirectory {
	t.Helper()
	directory, err := hostpath.CoreDirectoryNew(directoryText)
	if err != nil {
		t.Fatal(err)
	}
	return directory
}

// coresTestCache returns cacheText as the cores cache.
func coresTestCache(t *testing.T, cacheText string) hostpath.Path {
	t.Helper()
	cache, err := hostpath.PathNew(cacheText)
	if err != nil {
		t.Fatal(err)
	}
	return cache
}

// coresTestRead returns the content of the core at path, or the problem.
func coresTestRead(t *testing.T, path hostpath.Path, problem string) string {
	t.Helper()
	if problem != "" {
		t.Fatalf("no core: %s", problem)
	}
	content, err := os.ReadFile(path.Text())
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// coresTestFound returns the content of the core buildCoreFind finds.
func coresTestFound(t *testing.T, sources coresSources, libraries []syspackages.PackageLibraryName) string {
	t.Helper()
	path, problem := buildCoreFind(sources, libraries)
	return coresTestRead(t, path, problem)
}

func TestIntegrationBuildCoreFindOrder(t *testing.T) {
	libraries := []syspackages.PackageLibraryName{"file", "net"}
	name := string(buildCoreFileName(libraries))
	executableDirectory := t.TempDir()
	cache := t.TempDir()
	archive := coresTestArchive(t, runtime.GOOS, runtime.GOARCH)
	sources := coresSources{
		coresSourcesExecutableDirectory: coresTestDirectory(t, executableDirectory),
		coresSourcesArchive:             archive,
		coresSourcesCacheDirectory:      coresTestCache(t, cache),
		coresSourcesVersion:             "v0.9.1",
	}

	// cx cores filled the cache of v0.9.1.
	built := filepath.Join(cache, coresCacheKey("v0.9.1", ""))
	if err := os.MkdirAll(built, 0o755); err != nil {
		t.Fatal(err)
	}
	cores := map[corearchive.EntryFileName][]byte{corearchive.EntryFileName(name): []byte("built " + name)}
	if err := os.WriteFile(filepath.Join(built, name), cores[corearchive.EntryFileName(name)], 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(built, string(corearchive.SumsFileName)), corearchive.SumsFormat(cores), 0o644); err != nil {
		t.Fatal(err)
	}

	// A core next to cx comes first.
	if err := os.WriteFile(filepath.Join(executableDirectory, name), []byte("next to cx"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := coresTestFound(t, sources, libraries); got != "next to cx" {
		t.Fatalf("with a core next to cx, got %q", got)
	}

	// Then the archive cx carries, unpacked into the cache.
	sources.coresSourcesExecutableDirectory = coresTestDirectory(t, t.TempDir())
	path, problem := buildCoreFind(sources, libraries)
	if got := coresTestRead(t, path, problem); got != "archived "+name {
		t.Fatalf("with an archive, got %q", got)
	}
	if !strings.HasPrefix(path.Text(), cache) || !strings.Contains(filepath.Base(filepath.Dir(path.Text())), "v0.9.1-"+runtime.GOOS+"-"+runtime.GOARCH+"-") {
		t.Fatalf("unpacked to %s, want a directory of v0.9.1 and the archive hash in %s", path.Text(), cache)
	}
	if pathStat, err := os.Stat(path.Text()); err != nil || runtime.GOOS != "windows" && pathStat.Mode().Perm()&0o100 == 0 {
		t.Fatalf("unpacked core %s is not executable: %v", path.Text(), err)
	}
	// A damaged unpacked core is unpacked again.
	if err := os.WriteFile(path.Text(), []byte("damaged"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := coresTestFound(t, sources, libraries); got != "archived "+name {
		t.Fatalf("after damage, got %q", got)
	}

	// Then the cache of cx cores, checked against its sums.
	sources.coresSourcesArchive = nil
	if got := coresTestFound(t, sources, libraries); got != "built "+name {
		t.Fatalf("with the cache of cx cores, got %q", got)
	}
	if err := os.WriteFile(filepath.Join(built, name), []byte("damaged"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, problem := buildCoreFind(sources, libraries); !strings.Contains(problem, "run cx cores") {
		t.Fatalf("with a damaged cached core, problem %q does not name cx cores", problem)
	}

	// A cx from a checkout has no cache of cx cores.
	sources.coresSourcesVersion = "(devel)"
	if _, problem := buildCoreFind(sources, libraries); !strings.Contains(problem, "run cx cores") || !strings.Contains(problem, "make build") {
		t.Fatalf("problem %q does not name cx cores and make build", problem)
	}

	// No module version and a dirty tree are checkouts too, which skip a sound
	// cache. A clean pseudo-version is a release, and + becomes _ in the key.
	platform := runtime.GOOS + "-" + runtime.GOARCH
	for _, cached := range []struct {
		version   buildversion.ModuleVersionText
		directory string
		found     bool
	}{
		{"", "-" + platform, false},
		{"v0.9.0-alpha2.0.20261202172759-4a4c118ae81c+dirty", "v0.9.0-alpha2.0.20261202172759-4a4c118ae81c_dirty-" + platform, false},
		{"v0.9.0-alpha2.0.20261202172759-4a4c118ae81c", "v0.9.0-alpha2.0.20261202172759-4a4c118ae81c-" + platform, true},
		{"v0.9.1+meta", "v0.9.1_meta-" + platform, true},
	} {
		directory := filepath.Join(cache, cached.directory)
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, name), cores[corearchive.EntryFileName(name)], 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, string(corearchive.SumsFileName)), corearchive.SumsFormat(cores), 0o644); err != nil {
			t.Fatal(err)
		}
		sources.coresSourcesVersion = cached.version
		if _, problem := buildCoreFind(sources, libraries); (problem == "") != cached.found {
			t.Errorf("version %q with a sound cache in %s: problem %q, want found %v", cached.version, cached.directory, problem, cached.found)
		}
	}

	// A cx from a checkout unpacks the archive it carries under devel.
	sources.coresSourcesVersion = "(devel)"
	sources.coresSourcesArchive = archive
	path, problem = buildCoreFind(sources, libraries)
	if problem != "" || !strings.HasPrefix(filepath.Base(filepath.Dir(path.Text())), "devel-"+platform+"-") {
		t.Errorf("a checkout cx unpacked its archive to %s, problem %q", path.Text(), problem)
	}
	sources.coresSourcesArchive = nil

	// The cores cache is a system path above the project (docs/HostPaths.md,
	// dev group 2026-12-09), so a cache whose cores lie over 255 bytes from
	// the root is used, for a cached core and for the archive cx carries.
	key := coresCacheKey("v0.9.1", "")
	longCache := filepath.Join(t.TempDir(), "x")
	longCache += strings.Repeat("l", 255-1-len(corearchive.SumsFileName)-len(longCache)-1-len(key))
	longBuilt := filepath.Join(longCache, key)
	if err := os.MkdirAll(longBuilt, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(longBuilt, name), cores[corearchive.EntryFileName(name)], 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(longBuilt, string(corearchive.SumsFileName)), corearchive.SumsFormat(cores), 0o644); err != nil {
		t.Fatal(err)
	}
	longSources := coresSources{coresSourcesCacheDirectory: coresTestCache(t, longCache), coresSourcesVersion: "v0.9.1"}
	if got := coresTestFound(t, longSources, libraries); got != "built "+name {
		t.Errorf("a cached core over 255 bytes from the root: got %q, want the cached core", got)
	}
	longSources.coresSourcesArchive = archive
	if got := coresTestFound(t, longSources, libraries); got != "archived "+name {
		t.Errorf("the archive in a cache over 255 bytes from the root: got %q, want it unpacked", got)
	}
}

func TestIntegrationBuildCoreFindArchiveOtherPlatform(t *testing.T) {
	goarch := "arm64"
	if runtime.GOARCH == goarch {
		goarch = "amd64"
	}
	sources := coresSources{
		coresSourcesArchive:        coresTestArchive(t, runtime.GOOS, goarch),
		coresSourcesCacheDirectory: coresTestCache(t, t.TempDir()),
		coresSourcesVersion:        "v0.9.1",
	}
	if _, problem := buildCoreFind(sources, nil); !strings.Contains(problem, runtime.GOOS+"/"+goarch) {
		t.Fatalf("an archive of %s/%s gave problem %q", runtime.GOOS, goarch, problem)
	}
}

// TestIntegrationCoresRunCheckout checks that cx cores in a test binary, which is built
// from a checkout, refuses and names make build.
func TestIntegrationCoresRunCheckout(t *testing.T) {
	if len(buildCoresArchive()) > 0 {
		t.Skip("this cx carries its cores")
	}
	if version := buildversion.ModuleVersion(); !moduleVersionDevel(version) {
		t.Skipf("the test binary has the version %s", version)
	}
	if code := coresRun(commandCores(), nil); code != valuetypes.CXCompilationError {
		t.Fatalf("cx cores from a checkout gave %d", code)
	}
	output, succeeded := sourceFilePathRun(t, t.TempDir(), nil, coresCommand)
	if succeeded || !strings.Contains(output, "this cx was built from a checkout (version \""+string(buildversion.ModuleVersion())+"\")") {
		t.Fatalf("cx cores from a checkout succeeded %v, printed\n%s", succeeded, output)
	}
}

// TestIntegrationReleaseArchiveSingleBinary runs make release-archives for this
// platform and checks that its archive holds one binary, cx, which builds
// and runs hello world from the cores it carries. It takes minutes, so it
// runs only with CX_RELEASE_ARCHIVE_TEST=1.
func TestIntegrationReleaseArchiveSingleBinary(t *testing.T) {
	if os.Getenv("CX_RELEASE_ARCHIVE_TEST") != "1" || runtime.GOOS == "windows" {
		t.Skip("set CX_RELEASE_ARCHIVE_TEST=1 to run make release-archives")
	}
	release := t.TempDir()
	platform := runtime.GOOS + "/" + runtime.GOARCH
	archives := exec.Command("make", "release-archives", "VERSION=v0.0.0-test", "RELEASE_TAG_REQUIRED=0", "RELEASE_PLATFORMS="+platform, "RELEASE_DIR="+release)
	archives.Dir = ".."
	if out, err := archives.CombinedOutput(); err != nil {
		t.Fatalf("make release-archives: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join("..", "t11-cx-command-cx", "build_cores", "build_cores.tar.zst")); err == nil {
		t.Error("make release-archives left the core archive behind")
	}
	name := "cx-v0.0.0-test-" + runtime.GOOS + "-" + runtime.GOARCH
	compressed, err := os.Open(filepath.Join(release, name+".tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := compressed.Close(); err != nil {
			t.Error(err)
		}
	}()
	decompressed, err := gzip.NewReader(compressed)
	if err != nil {
		t.Fatal(err)
	}
	cx := filepath.Join(t.TempDir(), "cx")
	var files []string
	entries := tar.NewReader(decompressed)
	for {
		header, err := entries.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		files = append(files, header.Name)
		if header.Name != name+"/bin/cx" {
			continue
		}
		content, err := io.ReadAll(entries)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cx, content, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(files)
	want := []string{name + "/CHANGELOG.md", name + "/LICENSE", name + "/README.md", name + "/bin/cx"}
	if strings.Join(files, " ") != strings.Join(want, " ") {
		t.Fatalf("the archive holds %v, want %v", files, want)
	}

	hello := filepath.Join(t.TempDir(), "hello")
	environment := append(os.Environ(), "XDG_CACHE_HOME="+t.TempDir(), "HOME="+t.TempDir(), "PATH=")
	build := exec.Command(cx, "build", "-o", hello, filepath.Join("..", "tests", "examples", "hello-world.cx"))
	build.Env = environment
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("cx build without Go on PATH: %v\n%s", err, out)
	}
	out, err := exec.Command(hello).CombinedOutput()
	if err != nil || !strings.HasSuffix(string(out), "Hello World!\n") {
		t.Fatalf("the built hello world gave %q, %v", out, err)
	}
}

// cx build --core with a directory that lacks the core the program needs
// names the missing core, instead of failing on a file that is not there.
func TestFunctionalBuildCoreDirectoryWithoutCore(t *testing.T) {
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "seven.cx"), []byte("package main\n\nfunc main() {\n\ti32.print(7)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	build := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, directory, "", buildCommand, "seven.cx", "-o", "seven", "--core", empty)
	want := "no core " + filepath.Join(empty, string(buildCoreFileName(nil)))
	if build.exitCode == valuetypes.CXSuccess || !strings.Contains(string(build.stderr), want) || !strings.Contains(string(build.stderr), "give one with --core") {
		t.Fatalf("exit code %d stderr %q, want a failure naming %q", build.exitCode, build.stderr, want)
	}
}

// coresBuildStandInScript takes the place of go for coresBuild. It logs each
// call, names CX_STAND_IN_MODULE as the module directory and writes the
// file of -o.
const coresBuildStandInScript = `#!/bin/sh
echo "go $*" >> "$CX_STAND_IN_LOG"
if [ "$1" = list ]; then echo "$CX_STAND_IN_MODULE"; fi
while [ $# -gt 0 ]; do
	if [ "$1" = "-o" ]; then echo core > "$2"; fi
	shift
done
`

// TestFunctionalCoresBuildVersion checks that cx cores downloads and lists
// the module at its version and puts every core under the cache key of
// that version. A stand-in script takes the place of go.
func TestFunctionalCoresBuildVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in go is a shell script")
	}
	tools := t.TempDir()
	goTool := filepath.Join(tools, "go")
	if err := os.WriteFile(goTool, []byte(coresBuildStandInScript), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(tools, "calls.txt")
	t.Setenv("CX_STAND_IN_LOG", log)
	t.Setenv("CX_STAND_IN_MODULE", t.TempDir())
	cache := t.TempDir()
	directory, err := coresBuild(goTool, "v0.9.1", coresTestCache(t, cache))
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(cache, coresCacheKey("v0.9.1", "")); directory.Text() != want {
		t.Errorf("the cores are in %s, want %s", directory.Text(), want)
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	module := buildversion.ModulePath + "@v0.9.1"
	for _, want := range []string{"go mod download " + module + "\n", "go list -m -f {{.Dir}} " + module + "\n"} {
		if !strings.Contains(string(calls), want) {
			t.Errorf("the calls lack %q:\n%s", want, calls)
		}
	}
	for _, libraries := range corearchive.LibrarySets {
		if _, err := os.Stat(filepath.Join(directory.Text(), string(buildCoreFileName(libraries)))); err != nil {
			t.Errorf("no core %s: %v", buildCoreFileName(libraries), err)
		}
	}
}
