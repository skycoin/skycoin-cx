package cxos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// TestMain makes the test binary the child of its own tasks, as the cxos
// command is.
func TestMain(m *testing.M) {
	if code, child := TaskChildRun(os.Args[1:]); child {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

const taskTestHelloSource = "package main\n\nfunc main() {\n\tprintf(\"hello\\n\")\n}\n"

// taskTestLoopSource prints its name and counts forever without a host
// call, so only a stop ends it.
const taskTestLoopSource = `package main

import "sys/os"

func main() {
	global os.Args
	printf("started %s\n", os.Args[0])
	var count i64
	for true {
		count = count + 1L
	}
}
`

// taskTestFileSource writes eight bytes to a file, keeps it open and then
// loops forever.
const taskTestFileSource = `package main

import "sys/os"

func main() {
	var f i32
	var ok bool
	f = os.OpenReadWrite("note.bin")
	ok = os.WriteUI32(f, 10U)
	ok = os.WriteUI32(f, 20U)
	printf("written %v\n", ok)
	var count i64
	for true {
		count = count + 1L
	}
}
`

func taskTestProgramWrite(t *testing.T, name string, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func taskTestServerNew(t *testing.T) *TaskServer {
	t.Helper()
	server, err := TaskServerNew(TaskServerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := server.Close(ctx); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return server
}

func taskTestWait(t *testing.T, server *TaskServer, identifier TaskIdentifier) TaskStatus {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	status, err := server.TaskWait(ctx, identifier)
	if err != nil {
		t.Fatalf("task %s did not end: %v, status %+v", identifier, err, status)
	}
	return status
}

// taskTestUntil polls check every 20 ms for up to 60 s.
func taskTestUntil(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func taskTestOutput(t *testing.T, server *TaskServer, identifier TaskIdentifier) TaskOutput {
	t.Helper()
	output, err := server.TaskOutputRead(identifier)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

// A hello program exits with 0 and its output is kept.
func TestFunctionalTaskServerHello(t *testing.T) {
	server := taskTestServerNew(t)
	started, err := server.TaskStart(TaskStartRequest{TaskStartRequestSourcePathTexts: []string{taskTestProgramWrite(t, "hello.cx", taskTestHelloSource)}})
	if err != nil {
		t.Fatal(err)
	}
	if started.TaskStatusState != TaskStateRunning || started.TaskStatusIdentifier != "1" {
		t.Errorf("started %+v", started)
	}
	status := taskTestWait(t, server, started.TaskStatusIdentifier)
	output := taskTestOutput(t, server, started.TaskStatusIdentifier)
	if status.TaskStatusState != TaskStateExited || status.TaskStatusExitCode != 0 {
		t.Fatalf("status %+v, output %+v", status, output)
	}
	if output.TaskOutputStdoutText != "hello\n" || output.TaskOutputStderrText != "" {
		t.Errorf("output %+v", output)
	}
}

// Two programs run at the same time, each with its own output, and a stop
// ends each loop through the stop context of the VM, not a kill.
func TestFunctionalTaskServerConcurrentStop(t *testing.T) {
	server := taskTestServerNew(t)
	loop := taskTestProgramWrite(t, "loop.cx", taskTestLoopSource)
	var identifiers []TaskIdentifier
	for _, name := range []string{"++first", "++second"} {
		status, err := server.TaskStart(TaskStartRequest{TaskStartRequestSourcePathTexts: []string{loop}, TaskStartRequestProgramArguments: []string{name}})
		if err != nil {
			t.Fatal(err)
		}
		identifiers = append(identifiers, status.TaskStatusIdentifier)
	}
	for _, identifier := range identifiers {
		taskTestUntil(t, "task "+string(identifier)+" to print", func() bool {
			return strings.HasPrefix(taskTestOutput(t, server, identifier).TaskOutputStdoutText, "started ")
		})
	}
	if first, second := taskTestOutput(t, server, identifiers[0]).TaskOutputStdoutText, taskTestOutput(t, server, identifiers[1]).TaskOutputStdoutText; first == second {
		t.Errorf("both tasks printed %q", first)
	}
	for _, status := range server.TaskList() {
		if status.TaskStatusState != TaskStateRunning {
			t.Fatalf("task %s is %s while the other loops", status.TaskStatusIdentifier, status.TaskStatusState)
		}
	}
	if health := server.HealthRead(); health.TaskServerHealthRunningCount != 2 || health.TaskServerHealthStatusText != "ok" {
		t.Errorf("health %+v", health)
	}
	for _, identifier := range identifiers {
		if err := server.TaskStop(identifier); err != nil {
			t.Fatal(err)
		}
		status := taskTestWait(t, server, identifier)
		if status.TaskStatusState != TaskStateStopped || status.TaskStatusExitCode != valuetypes.CXRuntimeStopped || status.TaskStatusErrorText != "" {
			t.Errorf("stopped task %+v, want exit code %d", status, valuetypes.CXRuntimeStopped)
		}
	}
	if health := server.HealthRead(); health.TaskServerHealthStoppedCount != 2 || health.TaskServerHealthRunningCount != 0 {
		t.Errorf("health %+v", health)
	}
}

// The file a program writes on the ram disk shows in its status with the
// bytes written, and leaves the status when the task ends.
func TestFunctionalTaskServerMemoryFileStatus(t *testing.T) {
	server := taskTestServerNew(t)
	started, err := server.TaskStart(TaskStartRequest{
		TaskStartRequestSourcePathTexts: []string{taskTestProgramWrite(t, "file.cx", taskTestFileSource)},
		TaskStartRequestEnableText:      "file",
	})
	if err != nil {
		t.Fatal(err)
	}
	var status TaskStatus
	taskTestUntil(t, "the open file in the status", func() bool {
		status, err = server.TaskStatusRead(started.TaskStatusIdentifier)
		if err != nil {
			t.Fatal(err)
		}
		if status.TaskStatusState != TaskStateRunning {
			t.Fatalf("status %+v, output %+v", status, taskTestOutput(t, server, started.TaskStatusIdentifier))
		}
		return len(status.TaskStatusOpenFiles) == 1 && status.TaskStatusOpenFiles[0].TaskOpenFileWrittenBytes == 8
	})
	want := TaskOpenFile{TaskOpenFileIndex: 1, TaskOpenFilePathText: "note.bin", TaskOpenFileModeName: "read-write", TaskOpenFileWrittenBytes: 8}
	if status.TaskStatusOpenFiles[0] != want || status.TaskStatusFileSystemBackingName != "memory" {
		t.Errorf("status %+v, want the open file %+v on memory", status, want)
	}
	if err := server.TaskStop(started.TaskStatusIdentifier); err != nil {
		t.Fatal(err)
	}
	if status := taskTestWait(t, server, started.TaskStatusIdentifier); len(status.TaskStatusOpenFiles) != 0 || status.TaskStatusState != TaskStateStopped {
		t.Errorf("ended task %+v", status)
	}
}

// The os backing writes in the folder the caller gives.
func TestFunctionalTaskServerOsSandbox(t *testing.T) {
	server := taskTestServerNew(t)
	source := "package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tvar f i32\n\tvar ok bool\n\tf = os.OpenReadWrite(\"out.bin\")\n\tok = os.WriteUI32(f, 7U)\n\tok = os.Close(f)\n}\n"
	sandboxDirectory := t.TempDir()
	started, err := server.TaskStart(TaskStartRequest{
		TaskStartRequestSourcePathTexts:       []string{taskTestProgramWrite(t, "os.cx", source)},
		TaskStartRequestEnableText:            "file",
		TaskStartRequestFileSystemBackingName: "os",
		TaskStartRequestSandboxDirectoryText:  sandboxDirectory,
	})
	if err != nil {
		t.Fatal(err)
	}
	if status := taskTestWait(t, server, started.TaskStatusIdentifier); status.TaskStatusExitCode != 0 {
		t.Fatalf("status %+v, output %+v", status, taskTestOutput(t, server, started.TaskStatusIdentifier))
	}
	if content, err := os.ReadFile(filepath.Join(sandboxDirectory, "out.bin")); err != nil || len(content) != 4 {
		t.Errorf("the sandbox file holds %q, %v", content, err)
	}
}

// A request that cx would read as flags, or that names no sandbox for the
// os backing, does not start.
func TestFunctionalTaskServerStartRefused(t *testing.T) {
	server := taskTestServerNew(t)
	hello := taskTestProgramWrite(t, "hello.cx", taskTestHelloSource)
	for _, request := range []TaskStartRequest{
		{},
		{TaskStartRequestSourcePathTexts: []string{"--sandbox=/"}},
		{TaskStartRequestSourcePathTexts: []string{hello}, TaskStartRequestProgramArguments: []string{"plain"}},
		{TaskStartRequestSourcePathTexts: []string{hello}, TaskStartRequestFileSystemBackingName: "os"},
		{TaskStartRequestSourcePathTexts: []string{hello}, TaskStartRequestFileSystemBackingName: "disk"},
	} {
		if status, err := server.TaskStart(request); err == nil {
			t.Errorf("%+v started %+v", request, status)
		}
	}
	if len(server.TaskList()) != 0 {
		t.Errorf("refused requests left tasks %+v", server.TaskList())
	}
}

func taskTestHTTP(t *testing.T, method string, url string, body string, wantStatusCode int, answer any) {
	t.Helper()
	request, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if response.StatusCode != wantStatusCode {
		t.Fatalf("%s %s answered %d, want %d", method, url, response.StatusCode, wantStatusCode)
	}
	if answer != nil {
		if err := json.NewDecoder(response.Body).Decode(answer); err != nil {
			t.Fatal(err)
		}
	}
}

// The HTTP API starts, lists, reads, stops and reports the health of tasks.
func TestFunctionalTaskServerHTTP(t *testing.T) {
	server := taskTestServerNew(t)
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	base := httpServer.URL

	var health TaskServerHealth
	taskTestHTTP(t, "GET", base+"/health", "", http.StatusOK, &health)
	if health != (TaskServerHealth{TaskServerHealthStatusText: "ok"}) {
		t.Errorf("health %+v", health)
	}

	request, err := json.Marshal(TaskStartRequest{TaskStartRequestSourcePathTexts: []string{taskTestProgramWrite(t, "hello.cx", taskTestHelloSource)}})
	if err != nil {
		t.Fatal(err)
	}
	var hello TaskStatus
	taskTestHTTP(t, "POST", base+"/tasks", string(request), http.StatusCreated, &hello)
	taskTestUntil(t, "hello to exit", func() bool {
		taskTestHTTP(t, "GET", base+"/tasks/"+string(hello.TaskStatusIdentifier), "", http.StatusOK, &hello)
		return hello.TaskStatusState == TaskStateExited
	})
	var output TaskOutput
	taskTestHTTP(t, "GET", base+"/tasks/"+string(hello.TaskStatusIdentifier)+"/output", "", http.StatusOK, &output)
	if output.TaskOutputStdoutText != "hello\n" || hello.TaskStatusExitCode != 0 {
		t.Errorf("hello %+v, output %+v", hello, output)
	}

	var loop TaskStatus
	taskTestHTTP(t, "POST", base+"/tasks", `{"sources": ["`+filepath.ToSlash(taskTestProgramWrite(t, "loop.cx", taskTestLoopSource))+`"], "arguments": ["++http"]}`, http.StatusCreated, &loop)
	var list []TaskStatus
	taskTestHTTP(t, "GET", base+"/tasks", "", http.StatusOK, &list)
	if len(list) != 2 || list[0].TaskStatusIdentifier != hello.TaskStatusIdentifier || list[1].TaskStatusIdentifier != loop.TaskStatusIdentifier {
		t.Errorf("list %+v", list)
	}
	taskTestHTTP(t, "POST", base+"/tasks/"+string(loop.TaskStatusIdentifier)+"/stop", "", http.StatusAccepted, nil)
	if status := taskTestWait(t, server, loop.TaskStatusIdentifier); status.TaskStatusState != TaskStateStopped {
		t.Errorf("loop %+v", status)
	}
	taskTestHTTP(t, "GET", base+"/health", "", http.StatusOK, &health)
	if health.TaskServerHealthTaskCount != 2 || health.TaskServerHealthExitedCount != 1 || health.TaskServerHealthStoppedCount != 1 {
		t.Errorf("health %+v", health)
	}

	var refusal map[string]string
	taskTestHTTP(t, "GET", base+"/tasks/99", "", http.StatusNotFound, &refusal)
	if refusal["error"] == "" {
		t.Errorf("no error text in %v", refusal)
	}
	taskTestHTTP(t, "POST", base+"/tasks/99/stop", "", http.StatusNotFound, nil)
	taskTestHTTP(t, "POST", base+"/tasks", `{"sources": []}`, http.StatusBadRequest, nil)
	taskTestHTTP(t, "POST", base+"/tasks", `{"unknown": 1}`, http.StatusBadRequest, nil)
}
