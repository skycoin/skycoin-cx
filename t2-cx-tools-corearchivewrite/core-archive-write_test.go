package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/skycoin/skycoin-cx/t1-cx-tools-corearchive"
)

// corearchivewriteRunMainEnvironment makes the test binary run main, so a
// test runs the command as make build does.
const corearchivewriteRunMainEnvironment = "CX_COREARCHIVEWRITE_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(corearchivewriteRunMainEnvironment) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// corearchivewriteRun runs the command with arguments and returns its exit
// code and standard error.
func corearchivewriteRun(t *testing.T, arguments ...string) (int, string) {
	t.Helper()
	command := exec.Command(os.Args[0], arguments...)
	command.Env = append(os.Environ(), corearchivewriteRunMainEnvironment+"=1")
	var errorOutput bytes.Buffer
	command.Stderr = &errorOutput
	err := command.Run()
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) {
		t.Fatal(err)
	}
	return command.ProcessState.ExitCode(), errorOutput.String()
}

// corearchivewriteCoresWrite writes a stand-in for every core of goos, which
// share most of their bytes as real cores do, and returns the directory and
// the cores by file name.
func corearchivewriteCoresWrite(t *testing.T, goos corearchive.PlatformOperatingSystemName) (string, map[corearchive.EntryFileName][]byte) {
	t.Helper()
	directory := t.TempDir()
	// Random bytes, so only the cores before a core in the window compress it.
	shared, generator := make([]byte, 128<<10), rand.New(rand.NewPCG(1, 2))
	for index := range shared {
		shared[index] = byte(generator.Uint32())
	}
	cores := map[corearchive.EntryFileName][]byte{}
	for index, libraries := range corearchive.LibrarySets {
		name := corearchive.FileName(libraries, goos)
		core := append([]byte(nil), shared...)
		core = append(core, []byte(strings.Repeat(string(name), index+1))...)
		if err := os.WriteFile(filepath.Join(directory, string(name)), core, 0o755); err != nil {
			t.Fatal(err)
		}
		cores[name] = core
	}
	return directory, cores
}

// corearchiveCoreByteFlip returns archive with one byte of the core
// coreFileName changed, recompressed, so its sums file no longer matches.
func corearchiveCoreByteFlip(t *testing.T, archive []byte, coreFileName corearchive.EntryFileName) []byte {
	t.Helper()
	decoder, err := zstd.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	var flipped bytes.Buffer
	encoder, err := zstd.NewWriter(&flipped)
	if err != nil {
		t.Fatal(err)
	}
	entries, writer := tar.NewReader(decoder), tar.NewWriter(encoder)
	for {
		header, err := entries.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(entries)
		if err != nil {
			t.Fatal(err)
		}
		if corearchive.EntryFileName(header.Name) == coreFileName {
			content[0] ^= 1
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}
	return flipped.Bytes()
}

// The archive the command writes holds every core and the platform, reads
// back through the reader cx uses, is one solid stream, is the same for the
// same cores, and a changed core in it is refused.
func TestIntegrationCoreArchiveWrite(t *testing.T) {
	for _, goos := range []corearchive.PlatformOperatingSystemName{"linux", "windows"} {
		directory, cores := corearchivewriteCoresWrite(t, goos)
		output := t.TempDir()
		first, second := filepath.Join(output, "first.tar.zst"), filepath.Join(output, "second.tar.zst")
		for _, path := range []string{first, second} {
			if code, errorOutput := corearchivewriteRun(t, "-goos", string(goos), "-goarch", "arm64", "-o", path, directory); code != 0 {
				t.Fatalf("%s: exit %d\n%s", goos, code, errorOutput)
			}
		}
		archive, err := os.ReadFile(first)
		if err != nil {
			t.Fatal(err)
		}
		if again, err := os.ReadFile(second); err != nil || !bytes.Equal(archive, again) {
			t.Fatalf("%s: two archives of the same cores differ", goos)
		}
		if platform, err := corearchive.Platform(archive); err != nil || string(platform) != string(goos)+"/arm64" {
			t.Fatalf("%s: platform %q, %v", goos, platform, err)
		}
		total := 0
		for name, want := range cores {
			total += len(want)
			if goos == "windows" && !strings.HasSuffix(string(name), ".exe") {
				t.Errorf("windows core %s has no .exe", name)
			}
			core, err := corearchive.CoreExtract(archive, name)
			if err != nil || !bytes.Equal(core, want) {
				t.Fatalf("%s: core %s extracted %d bytes, %v, want the %d written", goos, name, len(core), err, len(want))
			}
		}
		if len(archive)*10 > total {
			t.Errorf("%s: archive of %d bytes for %d bytes of cores that share their code, want one solid stream", goos, len(archive), total)
		}
		if _, err := corearchive.CoreExtract(archive, "cx-core-gl"); err == nil {
			t.Errorf("%s: a core the archive lacks was extracted", goos)
		}
		name := corearchive.FileName(corearchive.LibrarySets[1], goos)
		if _, err := corearchive.CoreExtract(corearchiveCoreByteFlip(t, archive, name), name); err == nil {
			t.Errorf("%s: a core that does not match the sums was extracted", goos)
		}
	}
}

func TestIntegrationCoreArchiveWriteRefusals(t *testing.T) {
	directory, _ := corearchivewriteCoresWrite(t, "linux")
	if err := os.Remove(filepath.Join(directory, "cx-core-net-cipher")); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "archive.tar.zst")
	if code, _ := corearchivewriteRun(t, "-goos", "linux", "-o", output, directory); code != 1 {
		t.Errorf("a missing core gave exit %d, want 1", code)
	}
	if _, err := os.Stat(output); err == nil {
		t.Error("an archive was written with a core missing")
	}
	if code, errorOutput := corearchivewriteRun(t, directory); code != 2 || !strings.Contains(errorOutput, "usage") {
		t.Errorf("no -o gave exit %d\n%s", code, errorOutput)
	}
	// The core directory and -o are host paths, and a core path in a relative
	// directory of 250 bytes is over 255. An absolute directory outside the
	// working folder is a system path, see docs/HostPaths.md.
	longDirectory := strings.Repeat("d", 250)
	for _, refusal := range []struct {
		arguments []string
		wantCode  int
		want      string
	}{
		{[]string{"-o", output, "caf\u00e9"}, 2, "core directory: path \"caf\u00e9\" holds byte 0xc3 at offset 3"},
		{[]string{"-o", "caf\u00e9.tar.zst", directory}, 2, "-o: path \"caf\u00e9.tar.zst\" holds byte 0xc3 at offset 3"},
		{[]string{"-o", output, longDirectory}, 1, "longer than 255"},
	} {
		if code, errorOutput := corearchivewriteRun(t, refusal.arguments...); code != refusal.wantCode || !strings.Contains(errorOutput, refusal.want) {
			t.Errorf("corearchivewrite %s gave exit %d\n%s\nwant exit %d and %q", strings.Join(refusal.arguments, " "), code, errorOutput, refusal.wantCode, refusal.want)
		}
	}
}
