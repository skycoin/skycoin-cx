package hosttrace

import (
	"strings"
	"testing"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
)

// fileMapProvider is a provider over a map of paths to contents, with one
// handle per open file, enough to drive TraceProvider.
type fileMapProvider struct {
	files   map[string][]byte
	handles map[int64]string
	next    int64
}

func (provider *fileMapProvider) ProviderCommandClass(kind hostcommand.CommandKind) hostcommand.CommandClass {
	return hostcommand.CommandClassPure
}

func (provider *fileMapProvider) ProviderCommandRun(command *hostcommand.Command, result *hostcommand.CommandResult) {
	*result = hostcommand.CommandResult{}
	path := string(command.CommandBytes)
	switch command.CommandKind {
	case hostcommand.CommandKindFileOpen:
		if _, found := provider.files[path]; !found && command.CommandIntegers[0] == hostcommand.CommandFileOpenModeRead {
			result.CommandResultCode = 1
			return
		}
		if command.CommandIntegers[0] == hostcommand.CommandFileOpenModeCreate {
			provider.files[path] = nil
		}
		provider.next++
		provider.handles[provider.next] = path
		result.CommandResultResource = provider.next
	case hostcommand.CommandKindFileRead:
		content, found := provider.files[path]
		if !found {
			result.CommandResultCode = 1
			return
		}
		result.CommandResultBytes = content
	case hostcommand.CommandKindFileWrite:
		name := provider.handles[command.CommandResource]
		provider.files[name] = append(provider.files[name], command.CommandBytes...)
		result.CommandResultIntegers[0] = int64(len(command.CommandBytes))
	case hostcommand.CommandKindFileClose:
		delete(provider.handles, command.CommandResource)
	case hostcommand.CommandKindFileRemove:
		delete(provider.files, path)
	}
}

// traceLines keeps the text line of every entry.
type traceLines struct {
	lines    []string
	sequence uint64
}

func (sink *traceLines) TraceEntryWrite(entry *TraceEntry) {
	sink.sequence++
	sink.lines = append(sink.lines, string(TraceEntryTextAppend(nil, sink.sequence, entry)))
}

func (sink *traceLines) TraceProgramRunWrite(run *TraceProgramRun) {
	sink.sequence++
	sink.lines = append(sink.lines, string(TraceProgramRunTextAppend(nil, sink.sequence, run)))
}

func providerRun(t *testing.T, provider hostcommand.Provider, command hostcommand.Command) hostcommand.CommandResult {
	t.Helper()
	var result hostcommand.CommandResult
	provider.ProviderCommandRun(&command, &result)
	return result
}

// fieldsAfterTime drops the sequence, start and duration of a text line,
// which vary.
func fieldsAfterTime(line string) string {
	fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
	return strings.Join(append(fields[:1:1], fields[4:]...), "\t")
}

func TestTraceProviderWriteHasContentBeforeAndAfter(t *testing.T) {
	inner := &fileMapProvider{files: map[string][]byte{"notes.md": []byte("a\nb\n")}, handles: map[int64]string{}}
	sink := &traceLines{}
	provider := TraceProviderMake(inner, sink)

	handle := providerRun(t, provider, hostcommand.CommandFileOpenMake([]byte("notes.md"), hostcommand.CommandFileOpenModeCreate)).CommandResultResource
	providerRun(t, provider, hostcommand.CommandFileWriteMake(handle, []byte("a\nc\n")))
	providerRun(t, provider, hostcommand.CommandFileCloseMake(handle))
	if read := providerRun(t, provider, hostcommand.CommandFileReadWholeMake([]byte("notes.md"))); string(read.CommandResultBytes) != "a\nc\n" {
		t.Fatalf("the read through the trace gave %q", read.CommandResultBytes)
	}
	providerRun(t, provider, hostcommand.CommandFileRemoveMake([]byte("notes.md")))
	providerRun(t, provider, hostcommand.CommandFileReadWholeMake([]byte("missing.md")))

	want := []string{
		"file\tFileOpen\t0\t1\t2\t0\tnotes.md",
		"file\tFileWrite\t0\t1\t0\t4\tnotes.md",
		"file\tFileClose\t0\t1\t0\t0\tnotes.md\ttrue\ta\\nb\\n\ta\\nc\\n",
		"file\tFileRead\t0\t-\t0\t4\tnotes.md",
		"file\tFileRemove\t0\t-\t0\t0\tnotes.md",
		"file\tFileRead\t1\t-\t0\t0\tmissing.md",
	}
	if len(sink.lines) != len(want) {
		t.Fatalf("got %d entries, want %d:\n%s", len(sink.lines), len(want), strings.Join(sink.lines, ""))
	}
	for i, line := range sink.lines {
		if got := fieldsAfterTime(line); got != want[i] {
			t.Errorf("entry %d is %q, want %q", i+1, got, want[i])
		}
	}
}

func TestTraceProviderNewFileWasNotFoundBefore(t *testing.T) {
	inner := &fileMapProvider{files: map[string][]byte{}, handles: map[int64]string{}}
	sink := &traceLines{}
	provider := TraceProviderMake(inner, sink)
	handle := providerRun(t, provider, hostcommand.CommandFileOpenMake([]byte("new.txt"), hostcommand.CommandFileOpenModeCreate)).CommandResultResource
	providerRun(t, provider, hostcommand.CommandFileCloseMake(handle))
	if got, want := fieldsAfterTime(sink.lines[1]), "file\tFileClose\t0\t1\t0\t0\tnew.txt\tfalse\t\t"; got != want {
		t.Errorf("the close of a new empty file is %q, want %q", got, want)
	}
}

func TestTraceTextEscapes(t *testing.T) {
	if got := string(TraceTextEscapeAppend(nil, []byte("a\tb\nc\\d\r"))); got != `a\tb\nc\\d\r` {
		t.Errorf("escaped %q", got)
	}
	run := &TraceProgramRun{TraceProgramRunExitCode: 3, TraceProgramRunCommand: []byte("sh -c 'exit 3'"), TraceProgramRunDirectory: []byte("."), TraceProgramRunOutput: []byte("hi\n")}
	if got, want := string(TraceProgramRunTextAppend(nil, 7, run)), "proc\t7\t0\t0\t0\t3\tsh -c 'exit 3'\t.\thi\\n\t\n"; got != want {
		t.Errorf("program run line %q, want %q", got, want)
	}
}
