package cxos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
)

// TaskServer runs CX programs as tasks, each in its own child process, see
// the package documentation. Its methods are safe for concurrent use. It
// serves its HTTP API as an http.Handler:
//
//	POST /tasks              start a task from a TaskStartRequest, 201 and its TaskStatus
//	GET  /tasks              the TaskStatus of every task, oldest first
//	GET  /tasks/{id}         the TaskStatus of one task
//	POST /tasks/{id}/stop    stop one task, 202 and its TaskStatus
//	GET  /tasks/{id}/output  the TaskOutput of one task
//	GET  /health             the TaskServerHealth
//
// A failure answers {"error": text} with 400, 404 or 409.
type TaskServer struct {
	taskServerOptions TaskServerOptions
	taskServerRoutes  *http.ServeMux
	taskServerLock    sync.Mutex
	taskServerCount   int64
	taskServerTasks   map[TaskIdentifier]*taskRecord
	taskServerOrder   []TaskIdentifier
	taskServerClosed  bool

	taskServerMCPSourceFolder string
}

// ErrTaskNotFound is the error of a call that names a task the server does
// not have.
var ErrTaskNotFound = errors.New("no task with that id")

// ErrTaskServerClosed is the error of TaskStart after Close.
var ErrTaskServerClosed = errors.New("the task server is closed")

// TaskServerNew returns a server with options, its defaults filled in.
func TaskServerNew(options TaskServerOptions) (*TaskServer, error) {
	if options.TaskServerOptionsChildCommandPathText == "" {
		executable, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("cxos: the child command: %w", err)
		}
		options.TaskServerOptionsChildCommandPathText = executable
	}
	if options.TaskServerOptionsChildCommandArguments == nil {
		options.TaskServerOptionsChildCommandArguments = []string{TaskChildCommandWord}
	}
	if options.TaskServerOptionsOutputLimitBytes <= 0 {
		options.TaskServerOptionsOutputLimitBytes = 1 << 20
	}
	if options.TaskServerOptionsStopWaitMilliseconds <= 0 {
		options.TaskServerOptionsStopWaitMilliseconds = 5000
	}
	server := &TaskServer{taskServerOptions: options, taskServerTasks: map[TaskIdentifier]*taskRecord{}}
	server.taskServerRoutes = http.NewServeMux()
	server.taskServerRoutes.HandleFunc("POST /tasks", server.taskServerStartServe)
	server.taskServerRoutes.HandleFunc("GET /tasks", server.taskServerListServe)
	server.taskServerRoutes.HandleFunc("GET /tasks/{id}", server.taskServerStatusServe)
	server.taskServerRoutes.HandleFunc("POST /tasks/{id}/stop", server.taskServerStopServe)
	server.taskServerRoutes.HandleFunc("GET /tasks/{id}/output", server.taskServerOutputServe)
	server.taskServerRoutes.HandleFunc("GET /health", server.taskServerHealthServe)
	return server, nil
}

// TaskStart starts the program of request as a new task and returns its
// status. A child that fails to start gives a failed task and its error.
func (server *TaskServer) TaskStart(request TaskStartRequest) (TaskStatus, error) {
	request, err := taskStartRequestNormal(request)
	if err != nil {
		return TaskStatus{}, err
	}
	server.taskServerLock.Lock()
	defer server.taskServerLock.Unlock()
	if server.taskServerClosed {
		return TaskStatus{}, ErrTaskServerClosed
	}
	server.taskServerCount++
	identifier := TaskIdentifier(strconv.FormatInt(server.taskServerCount, 10))
	record := taskRecordNew(identifier, request, server.taskServerOptions.TaskServerOptionsOutputLimitBytes)
	server.taskServerTasks[identifier] = record
	server.taskServerOrder = append(server.taskServerOrder, identifier)

	arguments := append(append([]string(nil), server.taskServerOptions.TaskServerOptionsChildCommandArguments...), taskStartRequestChildArguments(request)...)
	// #nosec G204 -- the child is the command the embedder chose, and the request only adds arguments.
	command := exec.Command(server.taskServerOptions.TaskServerOptionsChildCommandPathText, arguments...)
	command.Stderr = record.taskRecordStderr
	stdin, err := command.StdinPipe()
	if err != nil {
		record.taskRecordFail(err)
		return record.taskRecordStatusRead(), err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		record.taskRecordFail(err)
		return record.taskRecordStatusRead(), err
	}
	if err := command.Start(); err != nil {
		record.taskRecordFail(err)
		return record.taskRecordStatusRead(), err
	}
	record.taskRecordCommand, record.taskRecordStdin = command, stdin
	eventsDone := make(chan struct{})
	go func() {
		defer close(eventsDone)
		record.taskRecordEventsRead(stdout)
	}()
	go record.taskRecordWait(eventsDone)
	return record.taskRecordStatusRead(), nil
}

func (server *TaskServer) taskServerRecordFind(identifier TaskIdentifier) (*taskRecord, error) {
	server.taskServerLock.Lock()
	defer server.taskServerLock.Unlock()
	record, found := server.taskServerTasks[identifier]
	if !found {
		return nil, ErrTaskNotFound
	}
	return record, nil
}

// TaskList returns the status of every task, oldest first.
func (server *TaskServer) TaskList() []TaskStatus {
	server.taskServerLock.Lock()
	records := make([]*taskRecord, len(server.taskServerOrder))
	for i, identifier := range server.taskServerOrder {
		records[i] = server.taskServerTasks[identifier]
	}
	server.taskServerLock.Unlock()
	statuses := make([]TaskStatus, len(records))
	for i, record := range records {
		statuses[i] = record.taskRecordStatusRead()
	}
	return statuses
}

// TaskStatusRead returns the status of one task.
func (server *TaskServer) TaskStatusRead(identifier TaskIdentifier) (TaskStatus, error) {
	record, err := server.taskServerRecordFind(identifier)
	if err != nil {
		return TaskStatus{}, err
	}
	return record.taskRecordStatusRead(), nil
}

// TaskWait waits until the task ends or ctx is done and returns its status.
func (server *TaskServer) TaskWait(ctx context.Context, identifier TaskIdentifier) (TaskStatus, error) {
	record, err := server.taskServerRecordFind(identifier)
	if err != nil {
		return TaskStatus{}, err
	}
	select {
	case <-record.taskRecordDone:
		return record.taskRecordStatusRead(), nil
	case <-ctx.Done():
		return record.taskRecordStatusRead(), ctx.Err()
	}
}

// TaskStop asks the program of a task to stop and returns at once. The
// program stops at its next step or backward jump with
// valuetypes.CXRuntimeStopped, and a child that has not ended after
// TaskServerOptionsStopWaitMilliseconds is killed. TaskWait waits for the
// end. Stopping a task that has ended does nothing.
func (server *TaskServer) TaskStop(identifier TaskIdentifier) error {
	record, err := server.taskServerRecordFind(identifier)
	if err != nil {
		return err
	}
	record.taskRecordStop(server.taskServerOptions.TaskServerOptionsStopWaitMilliseconds)
	return nil
}

// TaskOutputRead returns what the task wrote so far.
func (server *TaskServer) TaskOutputRead(identifier TaskIdentifier) (TaskOutput, error) {
	record, err := server.taskServerRecordFind(identifier)
	if err != nil {
		return TaskOutput{}, err
	}
	var output TaskOutput
	output.TaskOutputStdoutText, output.TaskOutputStdoutDroppedBytes = record.taskRecordStdout.outputTailRead()
	output.TaskOutputStderrText, output.TaskOutputStderrDroppedBytes = record.taskRecordStderr.outputTailRead()
	return output, nil
}

// HealthRead returns the health of the server and its task counts.
func (server *TaskServer) HealthRead() TaskServerHealth {
	server.taskServerLock.Lock()
	closed := server.taskServerClosed
	server.taskServerLock.Unlock()
	health := TaskServerHealth{TaskServerHealthStatusText: "ok"}
	if closed {
		health.TaskServerHealthStatusText = "closed"
	}
	for _, status := range server.TaskList() {
		health.TaskServerHealthTaskCount++
		switch status.TaskStatusState {
		case TaskStateRunning:
			health.TaskServerHealthRunningCount++
		case TaskStateExited:
			health.TaskServerHealthExitedCount++
		case TaskStateStopped:
			health.TaskServerHealthStoppedCount++
		case TaskStateFailed:
			health.TaskServerHealthFailedCount++
		}
	}
	return health
}

// Close takes no more tasks, stops every running task and waits until all
// have ended or ctx is done.
func (server *TaskServer) Close(ctx context.Context) error {
	server.taskServerLock.Lock()
	server.taskServerClosed = true
	records := make([]*taskRecord, 0, len(server.taskServerTasks))
	for _, record := range server.taskServerTasks {
		records = append(records, record)
	}
	server.taskServerLock.Unlock()
	for _, record := range records {
		record.taskRecordStop(server.taskServerOptions.TaskServerOptionsStopWaitMilliseconds)
	}
	for _, record := range records {
		select {
		case <-record.taskRecordDone:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	server.taskServerLock.Lock()
	sourceFolder := server.taskServerMCPSourceFolder
	server.taskServerMCPSourceFolder = ""
	server.taskServerLock.Unlock()
	if sourceFolder != "" {
		return os.RemoveAll(sourceFolder)
	}
	return nil
}

// ServeHTTP serves the HTTP API of the server.
func (server *TaskServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	server.taskServerRoutes.ServeHTTP(writer, request)
}

// taskServerRequestBodyLimitBytes is the largest TaskStartRequest body.
const taskServerRequestBodyLimitBytes = 1 << 20

func (server *TaskServer) taskServerStartServe(writer http.ResponseWriter, request *http.Request) {
	var start TaskStartRequest
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, taskServerRequestBodyLimitBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&start); err != nil {
		taskServerJSONWrite(writer, http.StatusBadRequest, taskServerErrorBody(err))
		return
	}
	status, err := server.TaskStart(start)
	switch {
	case errors.Is(err, ErrTaskServerClosed):
		taskServerJSONWrite(writer, http.StatusConflict, taskServerErrorBody(err))
	case err != nil && status.TaskStatusIdentifier == "":
		taskServerJSONWrite(writer, http.StatusBadRequest, taskServerErrorBody(err))
	default:
		taskServerJSONWrite(writer, http.StatusCreated, status)
	}
}

func (server *TaskServer) taskServerListServe(writer http.ResponseWriter, _ *http.Request) {
	taskServerJSONWrite(writer, http.StatusOK, server.TaskList())
}

func (server *TaskServer) taskServerStatusServe(writer http.ResponseWriter, request *http.Request) {
	status, err := server.TaskStatusRead(TaskIdentifier(request.PathValue("id")))
	if err != nil {
		taskServerJSONWrite(writer, http.StatusNotFound, taskServerErrorBody(err))
		return
	}
	taskServerJSONWrite(writer, http.StatusOK, status)
}

func (server *TaskServer) taskServerStopServe(writer http.ResponseWriter, request *http.Request) {
	identifier := TaskIdentifier(request.PathValue("id"))
	if err := server.TaskStop(identifier); err != nil {
		taskServerJSONWrite(writer, http.StatusNotFound, taskServerErrorBody(err))
		return
	}
	status, err := server.TaskStatusRead(identifier)
	if err != nil {
		taskServerJSONWrite(writer, http.StatusNotFound, taskServerErrorBody(err))
		return
	}
	taskServerJSONWrite(writer, http.StatusAccepted, status)
}

func (server *TaskServer) taskServerOutputServe(writer http.ResponseWriter, request *http.Request) {
	output, err := server.TaskOutputRead(TaskIdentifier(request.PathValue("id")))
	if err != nil {
		taskServerJSONWrite(writer, http.StatusNotFound, taskServerErrorBody(err))
		return
	}
	taskServerJSONWrite(writer, http.StatusOK, output)
}

func (server *TaskServer) taskServerHealthServe(writer http.ResponseWriter, _ *http.Request) {
	taskServerJSONWrite(writer, http.StatusOK, server.HealthRead())
}

// taskServerErrorBody is the JSON body of a failed request.
func taskServerErrorBody(err error) map[string]string {
	return map[string]string{"error": err.Error()}
}

// taskServerJSONWrite answers statusCode with body as JSON.
func taskServerJSONWrite(writer http.ResponseWriter, statusCode int, body any) {
	bodyJSONText, err := json.Marshal(body)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	if _, err := writer.Write(append(bodyJSONText, '\n')); err != nil {
		return
	}
}
