package cxos

// childEventKindName is what a childEvent reports.
type childEventKindName string

// The kinds of childEvent: output of the program, a file it opened, new
// read and written counts of an open file, and a file it closed.
const (
	childEventKindStdout    childEventKindName = "stdout"
	childEventKindStderr    childEventKindName = "stderr"
	childEventKindFileOpen  childEventKindName = "file-open"
	childEventKindFileCount childEventKindName = "file-count"
	childEventKindFileClose childEventKindName = "file-close"
)
