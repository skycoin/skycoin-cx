package cx

import (
	"sync/atomic"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-runtime-sandbox"
)

// programRunFileCounter is a file system that counts its open files.
type programRunFileCounter struct {
	*sandbox.FileSystemMemory
	programRunFileCounterOpen atomic.Int32
}

func (counter *programRunFileCounter) FileSystemFileOpen(programPath sandbox.FileSystemPathText, flag int) (filetable.File, error) {
	file, err := counter.FileSystemMemory.FileSystemFileOpen(programPath, flag)
	if err != nil {
		return nil, err
	}
	counter.programRunFileCounterOpen.Add(1)
	return &programRunFileCounted{file, counter}, nil
}
