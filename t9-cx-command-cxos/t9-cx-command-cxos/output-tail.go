package cxos

import "sync"

// outputTail keeps the last outputTailLimitBytes written to it and counts
// the bytes it dropped. It is safe for concurrent use.
type outputTail struct {
	outputTailLock         sync.Mutex
	outputTailBytes        []byte
	outputTailLimitBytes   int
	outputTailDroppedBytes int64
}

func outputTailNew(limitBytes int) *outputTail {
	return &outputTail{outputTailLimitBytes: limitBytes}
}

// Write keeps the end of buffer and never fails, so the stderr of a child
// can be written to it.
func (tail *outputTail) Write(buffer []byte) (int, error) {
	tail.outputTailAppend(buffer)
	return len(buffer), nil
}

// outputTailAppend keeps the end of buffer.
func (tail *outputTail) outputTailAppend(buffer []byte) {
	tail.outputTailLock.Lock()
	defer tail.outputTailLock.Unlock()
	tail.outputTailBytes = append(tail.outputTailBytes, buffer...)
	if over := len(tail.outputTailBytes) - tail.outputTailLimitBytes; over > 0 {
		tail.outputTailDroppedBytes += int64(over)
		tail.outputTailBytes = append(tail.outputTailBytes[:0], tail.outputTailBytes[over:]...)
	}
}

// outputTailRead returns the kept text and the count of dropped bytes.
func (tail *outputTail) outputTailRead() (string, int64) {
	tail.outputTailLock.Lock()
	defer tail.outputTailLock.Unlock()
	return string(tail.outputTailBytes), tail.outputTailDroppedBytes
}
