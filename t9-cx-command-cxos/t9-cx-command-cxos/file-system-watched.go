package cxos

import (
	"os"
	"sync"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// fileSystemWatched is the backing of a program in a child. It passes every
// call to the backing the task asked for and reports the opens, the counts
// and the closes of files to the server.
type fileSystemWatched struct {
	fileSystemWatchedBacking sandbox.FileSystem
	fileSystemWatchedEvents  *childEventWriter
	fileSystemWatchedLock    sync.Mutex
	fileSystemWatchedCount   int64
	fileSystemWatchedFiles   map[int64]*fileWatched
}

func fileSystemWatchedNew(backing sandbox.FileSystem, events *childEventWriter) *fileSystemWatched {
	return &fileSystemWatched{fileSystemWatchedBacking: backing, fileSystemWatchedEvents: events, fileSystemWatchedFiles: map[int64]*fileWatched{}}
}

// FileSystemName names the backing it watches.
func (fileSystem *fileSystemWatched) FileSystemName() sandbox.FileSystemLogName {
	return fileSystem.fileSystemWatchedBacking.FileSystemName()
}

// FileSystemFileOpen opens the file in the backing and reports it.
func (fileSystem *fileSystemWatched) FileSystemFileOpen(programPath sandbox.FileSystemPathText, flag int) (filetable.File, error) {
	file, err := fileSystem.fileSystemWatchedBacking.FileSystemFileOpen(programPath, flag)
	if err != nil {
		return nil, err
	}
	modeName := "read"
	switch {
	case flag&os.O_TRUNC != 0:
		modeName = "create"
	case flag&(os.O_RDWR|os.O_WRONLY) != 0:
		modeName = "read-write"
	}
	fileSystem.fileSystemWatchedLock.Lock()
	fileSystem.fileSystemWatchedCount++
	watched := &fileWatched{fileWatchedFile: file, fileWatchedOwner: fileSystem, fileWatchedRecord: TaskOpenFile{
		TaskOpenFileIndex:    fileSystem.fileSystemWatchedCount,
		TaskOpenFilePathText: string(programPath),
		TaskOpenFileModeName: modeName,
	}}
	fileSystem.fileSystemWatchedFiles[watched.fileWatchedRecord.TaskOpenFileIndex] = watched
	record := watched.fileWatchedRecord
	fileSystem.fileSystemWatchedLock.Unlock()
	fileSystem.fileSystemWatchedEvents.childEventSend(childEvent{ChildEventKindName: childEventKindFileOpen, ChildEventFile: &record})
	return watched, nil
}

// fileSystemWatchedClosed reports the close of watched with its last counts.
func (fileSystem *fileSystemWatched) fileSystemWatchedClosed(watched *fileWatched) {
	fileSystem.fileSystemWatchedLock.Lock()
	delete(fileSystem.fileSystemWatchedFiles, watched.fileWatchedRecord.TaskOpenFileIndex)
	record := watched.fileWatchedRecord
	fileSystem.fileSystemWatchedLock.Unlock()
	fileSystem.fileSystemWatchedEvents.childEventSend(childEvent{ChildEventKindName: childEventKindFileClose, ChildEventFile: &record})
}

// fileSystemWatchedCountsReport reports the counts of every open file that
// read or wrote since its last report.
func (fileSystem *fileSystemWatched) fileSystemWatchedCountsReport() {
	var changed []TaskOpenFile
	fileSystem.fileSystemWatchedLock.Lock()
	for _, watched := range fileSystem.fileSystemWatchedFiles {
		if watched.fileWatchedRecord != watched.fileWatchedReported {
			watched.fileWatchedReported = watched.fileWatchedRecord
			changed = append(changed, watched.fileWatchedRecord)
		}
	}
	fileSystem.fileSystemWatchedLock.Unlock()
	for _, record := range changed {
		fileSystem.fileSystemWatchedEvents.childEventSend(childEvent{ChildEventKindName: childEventKindFileCount, ChildEventFile: &record})
	}
}

// FileSystemFileRemove removes the file in the backing.
func (fileSystem *fileSystemWatched) FileSystemFileRemove(programPath sandbox.FileSystemPathText) error {
	return fileSystem.fileSystemWatchedBacking.FileSystemFileRemove(programPath)
}

// FileSystemDirectoryTreeCreate creates the folders in the backing.
func (fileSystem *fileSystemWatched) FileSystemDirectoryTreeCreate(programPath sandbox.FileSystemPathText) error {
	return fileSystem.fileSystemWatchedBacking.FileSystemDirectoryTreeCreate(programPath)
}

// FileSystemDirectoryTreeRemove removes the tree in the backing.
func (fileSystem *fileSystemWatched) FileSystemDirectoryTreeRemove(programPath sandbox.FileSystemPathText) error {
	return fileSystem.fileSystemWatchedBacking.FileSystemDirectoryTreeRemove(programPath)
}

// FileSystemDirectoryEntriesRead reads the folder in the backing.
func (fileSystem *fileSystemWatched) FileSystemDirectoryEntriesRead(programPath sandbox.FileSystemPathText) ([]sandbox.FileSystemEntry, error) {
	return fileSystem.fileSystemWatchedBacking.FileSystemDirectoryEntriesRead(programPath)
}

// FileSystemWorkingDirectoryRead is the working folder of the backing.
func (fileSystem *fileSystemWatched) FileSystemWorkingDirectoryRead() string {
	return fileSystem.fileSystemWatchedBacking.FileSystemWorkingDirectoryRead()
}
