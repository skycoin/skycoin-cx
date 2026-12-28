package cxos

// TaskStatus is the state of a task at one moment.
type TaskStatus struct {
	TaskStatusIdentifier TaskIdentifier `json:"id"`
	TaskStatusState      TaskStateName  `json:"state"`
	// TaskStatusExitCode is the exit code of the program once the task has
	// exited or stopped, valuetypes.CXRuntimeStopped for a program that
	// TaskStop stopped, -1 for a killed child.
	TaskStatusExitCode int `json:"exit_code"`
	// TaskStatusErrorText says why a task failed, or what went wrong as a
	// running task was stopped.
	TaskStatusErrorText               string   `json:"error,omitempty"`
	TaskStatusSourcePathTexts         []string `json:"sources"`
	TaskStatusProgramArguments        []string `json:"arguments,omitempty"`
	TaskStatusFileSystemBackingName   string   `json:"file_system"`
	TaskStatusSandboxDirectoryText    string   `json:"sandbox,omitempty"`
	TaskStatusStartedUnixMilliseconds int64    `json:"started_unix_ms"`
	// TaskStatusEndedUnixMilliseconds is 0 while the task runs.
	TaskStatusEndedUnixMilliseconds int64 `json:"ended_unix_ms,omitempty"`
	// TaskStatusOpenFiles are the files the program has open, by index.
	TaskStatusOpenFiles []TaskOpenFile `json:"open_files"`
}
