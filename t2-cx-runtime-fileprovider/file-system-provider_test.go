package fileprovider

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-filetable"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
	sandbox "github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
)

var fileCommandsGoldenWrite = flag.Bool("golden-write", false, "write testdata/file-commands.txt instead of comparing")

// fileScriptResourceNone marks a step that names no handle.
const fileScriptResourceNone = -1

// fileScriptStep is one command of the script. fileScriptStepResource is the
// index of the earlier step whose result resource is the handle, so the
// script does not depend on the handles other tests hold.
type fileScriptStep struct {
	fileScriptStepCommand  hostcommand.Command
	fileScriptStepResource int
}

// fileScriptSteps is a run of every file kind, its failures included.
func fileScriptSteps() []fileScriptStep {
	none := fileScriptResourceNone
	length := binary.LittleEndian.AppendUint64(nil, 7)
	return []fileScriptStep{
		{hostcommand.CommandDirectoryTreeCreateMake([]byte("d/e")), none},
		{hostcommand.CommandFileOpenMake([]byte("d/a.bin"), hostcommand.CommandFileOpenModeCreate), none},
		{hostcommand.CommandFileWriteMake(0, []byte("hello\r\nworld")), 1},
		{hostcommand.CommandFileWriteMake(0, length), 1},
		{hostcommand.CommandFileSyncMake(0), 1},
		{hostcommand.CommandFileSeekMake(0, 0, io.SeekStart), 1},
		{hostcommand.CommandFileReadMake(0, 5), 1},
		{hostcommand.CommandFileSeekMake(0, -1, io.SeekStart), 1},
		{hostcommand.CommandFileSeekMake(0, -8, io.SeekEnd), 1},
		{hostcommand.CommandFileReadMake(0, 8), 1},
		{hostcommand.CommandFileReadMake(0, 1), 1},
		{hostcommand.CommandFileReadMake(0, -1), 1},
		{hostcommand.CommandFileCloseMake(0), 1},
		{hostcommand.CommandFileCloseMake(0), 1},
		{hostcommand.CommandFileReadMake(0, 1), 1},
		{hostcommand.CommandFileWriteMake(0, []byte("x")), 1},
		{hostcommand.CommandFileSeekMake(0, 0, io.SeekStart), 1},
		{hostcommand.CommandFileSyncMake(0), 1},
		{hostcommand.CommandFileOpenMake([]byte("d/a.bin"), hostcommand.CommandFileOpenModeRead), none},
		{hostcommand.CommandFileWriteMake(0, []byte("x")), 18},
		{hostcommand.CommandFileCloseMake(0), 18},
		{hostcommand.CommandFileOpenMake([]byte("d/./a.bin"), hostcommand.CommandFileOpenModeReadWrite), none},
		{hostcommand.CommandFileSeekMake(0, 0, io.SeekEnd), 21},
		{hostcommand.CommandFileCloseMake(0), 21},
		{hostcommand.CommandFileReadWholeMake([]byte("d/a.bin")), none},
		{hostcommand.CommandDirectoryEntriesReadMake([]byte("d")), none},
		{hostcommand.CommandDirectoryEntriesReadMake([]byte("d/a.bin")), none},
		{hostcommand.CommandFileOpenMake([]byte("missing"), hostcommand.CommandFileOpenModeRead), none},
		{hostcommand.CommandFileOpenMake([]byte("../escape"), hostcommand.CommandFileOpenModeRead), none},
		{hostcommand.CommandFileOpenMake([]byte("/absolute"), hostcommand.CommandFileOpenModeCreate), none},
		{hostcommand.CommandFileOpenMake([]byte("d/a.bin"), 9), none},
		{hostcommand.CommandFileRemoveMake([]byte("d")), none},
		{hostcommand.CommandDirectoryTreeRemoveMake([]byte("d")), none},
		{hostcommand.CommandDirectoryTreeRemoveMake([]byte(".")), none},
		{hostcommand.CommandDirectoryTreeRemoveMake([]byte("d")), none},
		{hostcommand.CommandFileRemoveMake([]byte("d")), none},
		{hostcommand.CommandWorkingDirectoryReadMake(), none},
		{hostcommand.Command{CommandKind: hostcommand.CommandKindNetUpdate}, none},
	}
}

// fileScriptEntry is one step as it ran, with the handles numbered by the
// step that opened them.
type fileScriptEntry struct {
	fileScriptEntryCommand hostcommand.Command
	fileScriptEntryResult  hostcommand.CommandResult
}

// fileScriptRun runs the script on provider and closes what it left open.
func fileScriptRun(t *testing.T, provider hostcommand.Provider) []fileScriptEntry {
	t.Helper()
	steps := fileScriptSteps()
	resources := make([]int64, len(steps))
	entries := make([]fileScriptEntry, len(steps))
	for index, step := range steps {
		command := step.fileScriptStepCommand
		if step.fileScriptStepResource != fileScriptResourceNone {
			command.CommandResource = resources[step.fileScriptStepResource]
		}
		var result hostcommand.CommandResult
		provider.ProviderCommandRun(&command, &result)
		resources[index] = result.CommandResultResource
		result.CommandResultBytes = bytes.Clone(result.CommandResultBytes)
		if step.fileScriptStepResource != fileScriptResourceNone {
			command.CommandResource = int64(step.fileScriptStepResource)
		}
		if command.CommandKind == hostcommand.CommandKindFileOpen && result.CommandResultCode == 0 {
			result.CommandResultResource = int64(index)
		}
		entries[index] = fileScriptEntry{command, result}
	}
	return entries
}

// fileScriptTranscript is what a program sees of entries: whether each
// command worked and what it gave, without the failure codes, which follow
// the host (Windows reports listing a file as not found), and without the
// working directory, which is a host path on the OS backing.
func fileScriptTranscript(entries []fileScriptEntry) string {
	var out strings.Builder
	for _, entry := range entries {
		result := &entry.fileScriptEntryResult
		content := result.CommandResultBytes
		if entry.fileScriptEntryCommand.CommandKind == hostcommand.CommandKindWorkingDirectoryRead {
			content = nil
		}
		fmt.Fprintf(&out, "%s worked=%v resource=%d integers=%v bytes=%q\n", hostcommand.CommandKindName(entry.fileScriptEntryCommand.CommandKind), result.CommandResultCode == 0, result.CommandResultResource, result.CommandResultIntegers, content)
	}
	return out.String()
}

func fileProviderOsMake(t *testing.T) *FileSystemProvider {
	t.Helper()
	sandboxRoot, err := hostpath.SandboxRootNew(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fileSystem, fileError := sandbox.FileSystemOsOpen(sandboxRoot)
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf(nil))
	}
	t.Cleanup(func() {
		if err := sandbox.FileSystemClose(fileSystem); err != nil {
			t.Error(err)
		}
	})
	return FileSystemProviderMake(fileSystem)
}

// Every file command gives a program the same results on the OS backing
// and on the ram disk, decision D170.
func TestFunctionalFileSystemProviderBackingsAgree(t *testing.T) {
	want := fileScriptTranscript(fileScriptRun(t, fileProviderOsMake(t)))
	if got := fileScriptTranscript(fileScriptRun(t, FileSystemProviderMake(sandbox.FileSystemMemoryMake()))); got != want {
		t.Errorf("ram disk gave\n%s\nOS backing gave\n%s", got, want)
	}
	for _, line := range []string{
		"FileRead worked=true resource=0 integers=[5 0 0 0] bytes=\"hello\"\n",
		"FileRead worked=true resource=0 integers=[8 0 0 0] bytes=\"\\a\\x00\\x00\\x00\\x00\\x00\\x00\\x00\"\n",
		"FileRead worked=true resource=0 integers=[0 0 0 0] bytes=\"hello\\r\\nworld\\a\\x00\\x00\\x00\\x00\\x00\\x00\\x00\"\n",
		"DirectoryEntriesRead worked=true resource=0 integers=[0 0 0 0] bytes=\"a.bin\\ne/\\n\"\n",
		"FileSeek worked=true resource=0 integers=[20 0 0 0] bytes=\"\"\n",
	} {
		if !strings.Contains(want, line) {
			t.Errorf("the transcript lacks %q:\n%s", line, want)
		}
	}
}

// fileCommandsGolden is the encoding of every command and result of the
// script on the ram disk, one line per step: the kind name, the command and
// the result in hex. Hex lines keep the file the same under any line ending
// conversion, and the comparison ignores CR.
func fileCommandsGolden(entries []fileScriptEntry) []byte {
	var out bytes.Buffer
	for _, entry := range entries {
		fmt.Fprintf(&out, "%s %x %x\n", hostcommand.CommandKindName(entry.fileScriptEntryCommand.CommandKind), hostcommand.CommandAppend(nil, &entry.fileScriptEntryCommand), hostcommand.CommandResultAppend(nil, &entry.fileScriptEntryResult))
	}
	return out.Bytes()
}

func TestFunctionalFileSystemProviderGolden(t *testing.T) {
	got := fileCommandsGolden(fileScriptRun(t, FileSystemProviderMake(sandbox.FileSystemMemoryMake())))
	path := filepath.Join("testdata", "file-commands.txt")
	if *fileCommandsGoldenWrite {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(got, want) {
		t.Errorf("the file commands encode as\n%s\nwant\n%s", got, want)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(want)), "\n") {
		fields := strings.Fields(line)
		encoded, err := hex.DecodeString(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		var command hostcommand.Command
		if used, code := hostcommand.CommandDecode(encoded, &command); code != hostcommand.RecordErrorCodeNone || used != len(encoded) || string(hostcommand.CommandKindName(command.CommandKind)) != fields[0] {
			t.Errorf("%s: decodes with code %d, %d of %d bytes", line, code, used, len(encoded))
		}
	}
}

func TestFunctionalFileSystemProviderClass(t *testing.T) {
	providers := []struct {
		provider *FileSystemProvider
		name     string
		class    hostcommand.CommandClass
	}{
		{fileProviderOsMake(t), "host", hostcommand.CommandClassHostState},
		{FileSystemProviderMake(sandbox.FileSystemMemoryMake()), "memory", hostcommand.CommandClassPure},
		{&FileSystemProvider{}, "none", hostcommand.CommandClassPure},
	}
	for _, test := range providers {
		for _, row := range hostcommand.CommandKindTable {
			want := row.CommandKindRowClass
			if row.CommandKindRowGroup == hostcommand.CommandGroupFile {
				want = test.class
			}
			if got := test.provider.ProviderCommandClass(row.CommandKindRowKind); got != want {
				t.Errorf("%s: %s is %s, want %s", test.name, row.CommandKindRowName, hostcommand.CommandClassName(got), hostcommand.CommandClassName(want))
			}
		}
	}
}

// Without a backing every path command fails as the file opcodes did with
// no sandbox, and the handle commands still reach the open handles.
func TestFileSystemProviderNoBacking(t *testing.T) {
	provider := &FileSystemProvider{}
	var result hostcommand.CommandResult
	command := hostcommand.CommandFileOpenMake([]byte("a"), hostcommand.CommandFileOpenModeCreate)
	provider.ProviderCommandRun(&command, &result)
	if result.CommandResultCode != int32(sandbox.FileErrorCodeSandboxRootMissing) {
		t.Errorf("open without a backing gives code %d", result.CommandResultCode)
	}
	command = hostcommand.CommandWorkingDirectoryReadMake()
	provider.ProviderCommandRun(&command, &result)
	if result.CommandResultCode != 0 || len(result.CommandResultBytes) != 0 {
		t.Errorf("working directory without a backing gives %d %q", result.CommandResultCode, result.CommandResultBytes)
	}
}

// fileProviderMemoryResource opens a file of 8 bytes on a ram disk and
// returns its provider and handle.
func fileProviderMemoryResource(t testing.TB) (*FileSystemProvider, int64) {
	provider := FileSystemProviderMake(sandbox.FileSystemMemoryMake())
	var result hostcommand.CommandResult
	command := hostcommand.CommandFileOpenMake([]byte("a"), hostcommand.CommandFileOpenModeCreate)
	provider.ProviderCommandRun(&command, &result)
	if result.CommandResultCode != 0 {
		t.Fatalf("open gives code %d", result.CommandResultCode)
	}
	resource := result.CommandResultResource
	command = hostcommand.CommandFileWriteMake(resource, make([]byte, 8))
	provider.ProviderCommandRun(&command, &result)
	t.Cleanup(func() { filetable.FileClose(int32(resource)) })
	return provider, resource
}

// The handle commands of the vm, and a read and a write that fit what the
// provider holds, allocate nothing, docs/Sandbox.md section 2.
func TestFileSystemProviderAllocatesNothing(t *testing.T) {
	provider, resource := fileProviderMemoryResource(t)
	content := []byte{1, 2, 3, 4}
	var command hostcommand.Command
	var result hostcommand.CommandResult
	run := func() {
		command = hostcommand.CommandFileSeekMake(resource, 0, io.SeekStart)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileWriteMake(resource, content)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileSeekMake(resource, 0, io.SeekStart)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileReadMake(resource, 4)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileSyncMake(resource)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileCloseMake(1 << 20)
		provider.ProviderCommandRun(&command, &result)
	}
	run()
	if allocations := testing.AllocsPerRun(100, run); allocations != 0 {
		t.Errorf("the resource commands allocate %v times", allocations)
	}
}

// BenchmarkFileI32Direct is an i32 write and read the way the file opcodes
// did them before commands: binary.Write and binary.Read on the handle.
func BenchmarkFileI32Direct(b *testing.B) {
	_, resource := fileProviderMemoryResource(b)
	file := filetable.FileGet(int32(resource))
	var value int32
	b.ReportAllocs()
	for b.Loop() {
		filetable.FileSeek(int32(resource), 0, io.SeekStart)
		if binary.Write(file, binary.LittleEndian, int32(7)) != nil {
			b.Fatal("write")
		}
		filetable.FileSeek(int32(resource), 0, io.SeekStart)
		if binary.Read(file, binary.LittleEndian, &value) != nil {
			b.Fatal("read")
		}
	}
}

// BenchmarkFileI32Command is the same i32 write and read as four commands
// on the provider, as the file opcodes run them now.
func BenchmarkFileI32Command(b *testing.B) {
	provider, resource := fileProviderMemoryResource(b)
	var command hostcommand.Command
	var result hostcommand.CommandResult
	encoded := make([]byte, 0, 8)
	var value int32
	b.ReportAllocs()
	for b.Loop() {
		command = hostcommand.CommandFileSeekMake(resource, 0, io.SeekStart)
		provider.ProviderCommandRun(&command, &result)
		encoded = binary.LittleEndian.AppendUint32(encoded[:0], 7)
		command = hostcommand.CommandFileWriteMake(resource, encoded)
		provider.ProviderCommandRun(&command, &result)
		if result.CommandResultCode != 0 {
			b.Fatal("write")
		}
		command = hostcommand.CommandFileSeekMake(resource, 0, io.SeekStart)
		provider.ProviderCommandRun(&command, &result)
		command = hostcommand.CommandFileReadMake(resource, 4)
		provider.ProviderCommandRun(&command, &result)
		if result.CommandResultCode != 0 {
			b.Fatal("read")
		}
		value = int32(binary.LittleEndian.Uint32(result.CommandResultBytes))
	}
	_ = value
}
