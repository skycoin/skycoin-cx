package cxos

// TaskOpenFile is a file a task has open in its sandbox.
type TaskOpenFile struct {
	// TaskOpenFileIndex counts the opens of the task from 1.
	TaskOpenFileIndex int64 `json:"index"`
	// TaskOpenFilePathText is the path inside the sandbox.
	TaskOpenFilePathText string `json:"path"`
	// TaskOpenFileModeName is read, read-write or create.
	TaskOpenFileModeName string `json:"mode"`
	// TaskOpenFileReadBytes and TaskOpenFileWrittenBytes count what the
	// program read and wrote, as of the last report of the child, at most
	// taskChildCountReportMilliseconds old.
	TaskOpenFileReadBytes    int64 `json:"read_bytes"`
	TaskOpenFileWrittenBytes int64 `json:"written_bytes"`
}
