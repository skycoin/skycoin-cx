package cxos

// TaskServerHealth is the health of a TaskServer, what GET /health answers.
type TaskServerHealth struct {
	// TaskServerHealthStatusText is ok while the server takes tasks and
	// closed after Close.
	TaskServerHealthStatusText   string `json:"status"`
	TaskServerHealthTaskCount    int    `json:"tasks"`
	TaskServerHealthRunningCount int    `json:"running"`
	TaskServerHealthExitedCount  int    `json:"exited"`
	TaskServerHealthStoppedCount int    `json:"stopped"`
	TaskServerHealthFailedCount  int    `json:"failed"`
}
