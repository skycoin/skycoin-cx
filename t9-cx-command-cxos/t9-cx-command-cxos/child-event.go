package cxos

// childEvent is one JSON line the child of a task writes on its stdout.
type childEvent struct {
	ChildEventKindName childEventKindName `json:"kind"`
	// ChildEventOutputBytes is the output of a stdout or stderr event.
	ChildEventOutputBytes []byte `json:"bytes,omitempty"`
	// ChildEventFile is the file of a file event.
	ChildEventFile *TaskOpenFile `json:"file,omitempty"`
}
