package cxos

// childOutputStream is the stdout or the stderr of the program in a child,
// which it sends to the server as events of childOutputStreamKindName.
type childOutputStream struct {
	childOutputStreamEvents   *childEventWriter
	childOutputStreamKindName childEventKindName
}

// childOutputChunkBytes is the most output one event carries.
const childOutputChunkBytes = 32 << 10

// Write sends buffer in events of at most childOutputChunkBytes.
func (stream childOutputStream) Write(buffer []byte) (int, error) {
	written := 0
	for written < len(buffer) {
		end := min(written+childOutputChunkBytes, len(buffer))
		event := childEvent{ChildEventKindName: stream.childOutputStreamKindName, ChildEventOutputBytes: buffer[written:end]}
		if err := stream.childOutputStreamEvents.childEventWrite(event); err != nil {
			return written, err
		}
		written = end
	}
	return written, nil
}
