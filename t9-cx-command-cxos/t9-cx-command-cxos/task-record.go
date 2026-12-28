package cxos

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// taskRecord is a task of a TaskServer: its child and what the child told
// the server so far.
type taskRecord struct {
	taskRecordRequest           TaskStartRequest
	taskRecordStdout            *outputTail
	taskRecordStderr            *outputTail
	taskRecordCommand           *exec.Cmd
	taskRecordStdin             io.WriteCloser
	taskRecordDone              chan struct{}
	taskRecordLock              sync.Mutex
	taskRecordStatus            TaskStatus
	taskRecordOpenFiles         map[int64]TaskOpenFile
	taskRecordStopAsked         bool
	taskRecordProtocolErrorText string
}

func taskRecordNew(identifier TaskIdentifier, request TaskStartRequest, outputLimitBytes int) *taskRecord {
	return &taskRecord{
		taskRecordRequest: request,
		taskRecordStdout:  outputTailNew(outputLimitBytes),
		taskRecordStderr:  outputTailNew(outputLimitBytes),
		taskRecordDone:    make(chan struct{}),
		taskRecordStatus: TaskStatus{
			TaskStatusIdentifier:              identifier,
			TaskStatusState:                   TaskStateRunning,
			TaskStatusSourcePathTexts:         request.TaskStartRequestSourcePathTexts,
			TaskStatusProgramArguments:        request.TaskStartRequestProgramArguments,
			TaskStatusFileSystemBackingName:   request.TaskStartRequestFileSystemBackingName,
			TaskStatusSandboxDirectoryText:    request.TaskStartRequestSandboxDirectoryText,
			TaskStatusStartedUnixMilliseconds: time.Now().UnixMilli(),
		},
		taskRecordOpenFiles: map[int64]TaskOpenFile{},
	}
}

// taskRecordStatusRead returns a copy of the status with the open files
// sorted by index.
func (record *taskRecord) taskRecordStatusRead() TaskStatus {
	record.taskRecordLock.Lock()
	defer record.taskRecordLock.Unlock()
	status := record.taskRecordStatus
	status.TaskStatusOpenFiles = make([]TaskOpenFile, 0, len(record.taskRecordOpenFiles))
	for _, file := range record.taskRecordOpenFiles {
		status.TaskStatusOpenFiles = append(status.TaskStatusOpenFiles, file)
	}
	slices.SortFunc(status.TaskStatusOpenFiles, func(a, b TaskOpenFile) int { return int(a.TaskOpenFileIndex - b.TaskOpenFileIndex) })
	return status
}

// taskRecordFail ends a task whose child did not start.
func (record *taskRecord) taskRecordFail(err error) {
	record.taskRecordLock.Lock()
	record.taskRecordStatus.TaskStatusState = TaskStateFailed
	record.taskRecordStatus.TaskStatusExitCode = -1
	record.taskRecordStatus.TaskStatusErrorText = err.Error()
	record.taskRecordStatus.TaskStatusEndedUnixMilliseconds = time.Now().UnixMilli()
	record.taskRecordLock.Unlock()
	close(record.taskRecordDone)
}

// taskRecordEventsRead reads the childEvent lines of the child until its
// stdout ends. What follows a broken line goes to stderr.
func (record *taskRecord) taskRecordEventsRead(childStdout io.Reader) {
	decoder := json.NewDecoder(childStdout)
	for {
		var event childEvent
		err := decoder.Decode(&event)
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			errorText := "the child broke the protocol: " + err.Error()
			if _, copyError := io.Copy(record.taskRecordStderr, io.MultiReader(decoder.Buffered(), childStdout)); copyError != nil {
				errorText += ", then its stdout failed: " + copyError.Error()
			}
			record.taskRecordLock.Lock()
			record.taskRecordProtocolErrorText = errorText
			record.taskRecordLock.Unlock()
			return
		}
		record.taskRecordEventApply(event)
	}
}

func (record *taskRecord) taskRecordEventApply(event childEvent) {
	switch event.ChildEventKindName {
	case childEventKindStdout:
		record.taskRecordStdout.outputTailAppend(event.ChildEventOutputBytes)
		return
	case childEventKindStderr:
		record.taskRecordStderr.outputTailAppend(event.ChildEventOutputBytes)
		return
	}
	if event.ChildEventFile == nil {
		return
	}
	file := *event.ChildEventFile
	index := file.TaskOpenFileIndex
	record.taskRecordLock.Lock()
	defer record.taskRecordLock.Unlock()
	switch event.ChildEventKindName {
	case childEventKindFileOpen:
		record.taskRecordOpenFiles[index] = file
	case childEventKindFileCount:
		if _, open := record.taskRecordOpenFiles[index]; open {
			record.taskRecordOpenFiles[index] = file
		}
	case childEventKindFileClose:
		delete(record.taskRecordOpenFiles, index)
	}
}

// taskRecordWait waits for the child to end after its events are read,
// sets the final status and closes taskRecordDone.
func (record *taskRecord) taskRecordWait(eventsDone <-chan struct{}) {
	<-eventsDone
	err := record.taskRecordCommand.Wait()
	record.taskRecordLock.Lock()
	status := &record.taskRecordStatus
	status.TaskStatusEndedUnixMilliseconds = time.Now().UnixMilli()
	status.TaskStatusExitCode = record.taskRecordCommand.ProcessState.ExitCode()
	clear(record.taskRecordOpenFiles)
	var exitError *exec.ExitError
	switch {
	case record.taskRecordProtocolErrorText != "":
		status.TaskStatusState = TaskStateFailed
		status.TaskStatusErrorText = record.taskRecordProtocolErrorText
	case err != nil && !errors.As(err, &exitError):
		status.TaskStatusState = TaskStateFailed
		status.TaskStatusErrorText = err.Error()
	case record.taskRecordStopAsked:
		status.TaskStatusState = TaskStateStopped
		if status.TaskStatusExitCode != valuetypes.CXRuntimeStopped {
			status.TaskStatusErrorText = "the program did not stop in time and its child was killed"
		}
	default:
		status.TaskStatusState = TaskStateExited
	}
	record.taskRecordLock.Unlock()
	close(record.taskRecordDone)
}

// taskRecordStop asks the program to stop by closing the stdin of its
// child, and kills the child when it has not ended after waitMilliseconds.
func (record *taskRecord) taskRecordStop(waitMilliseconds int) {
	record.taskRecordLock.Lock()
	running := record.taskRecordStatus.TaskStatusState == TaskStateRunning && !record.taskRecordStopAsked
	if running {
		record.taskRecordStopAsked = true
	}
	record.taskRecordLock.Unlock()
	if !running {
		return
	}
	if err := record.taskRecordStdin.Close(); err != nil {
		waitMilliseconds = 0
	}
	go func() {
		timer := time.NewTimer(time.Duration(waitMilliseconds) * time.Millisecond)
		defer timer.Stop()
		select {
		case <-record.taskRecordDone:
		case <-timer.C:
			record.taskRecordKill()
		}
	}()
}

// taskRecordKill kills the child. A child that ended meanwhile is no
// failure, and any other is kept in the error text of the status.
func (record *taskRecord) taskRecordKill() {
	err := record.taskRecordCommand.Process.Kill()
	if err == nil || errors.Is(err, os.ErrProcessDone) {
		return
	}
	record.taskRecordLock.Lock()
	record.taskRecordStatus.TaskStatusErrorText = "killing the child: " + err.Error()
	record.taskRecordLock.Unlock()
}
