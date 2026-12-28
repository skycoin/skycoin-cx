package cxos

// TaskOutput is what a task wrote, the last
// TaskServerOptionsOutputLimitBytes of each stream.
type TaskOutput struct {
	TaskOutputStdoutText string `json:"stdout"`
	TaskOutputStderrText string `json:"stderr"`
	// TaskOutputStdoutDroppedBytes and TaskOutputStderrDroppedBytes count
	// the earlier bytes the limit dropped.
	TaskOutputStdoutDroppedBytes int64 `json:"stdout_dropped_bytes"`
	TaskOutputStderrDroppedBytes int64 `json:"stderr_dropped_bytes"`
}
