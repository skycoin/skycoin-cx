package cxos

// TaskStateName is where a task is in its life.
type TaskStateName string

// The states of a task. A task is running until its child ends. It then
// exited with the exit code of its program, stopped when TaskStop ended it,
// or failed when the child did not start or broke the child protocol.
const (
	TaskStateRunning TaskStateName = "running"
	TaskStateExited  TaskStateName = "exited"
	TaskStateStopped TaskStateName = "stopped"
	TaskStateFailed  TaskStateName = "failed"
)
