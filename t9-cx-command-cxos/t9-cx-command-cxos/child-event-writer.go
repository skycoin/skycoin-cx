package cxos

import (
	"encoding/json"
	"io"
	"sync"
)

// childEventWriter writes the childEvent lines of a child to the server,
// one at a time from any goroutine. When a write fails the server is gone,
// so it calls childEventWriterBroken once and drops later events.
type childEventWriter struct {
	childEventWriterLock    sync.Mutex
	childEventWriterEncoder *json.Encoder
	childEventWriterBroken  func()
	childEventWriterError   error
}

func childEventWriterNew(output io.Writer, broken func()) *childEventWriter {
	return &childEventWriter{childEventWriterEncoder: json.NewEncoder(output), childEventWriterBroken: broken}
}

// childEventWrite writes event as one line and returns the first failure
// of the writer.
func (writer *childEventWriter) childEventWrite(event childEvent) error {
	writer.childEventWriterLock.Lock()
	defer writer.childEventWriterLock.Unlock()
	if writer.childEventWriterError != nil {
		return writer.childEventWriterError
	}
	if err := writer.childEventWriterEncoder.Encode(event); err != nil {
		writer.childEventWriterError = err
		writer.childEventWriterBroken()
	}
	return writer.childEventWriterError
}

// childEventSend writes event where a failure needs nothing more than the
// childEventWriterBroken call.
func (writer *childEventWriter) childEventSend(event childEvent) {
	if err := writer.childEventWrite(event); err != nil {
		return
	}
}
