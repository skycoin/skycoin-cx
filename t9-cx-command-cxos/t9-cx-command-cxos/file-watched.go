package cxos

import "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"

// fileWatched is an open file of a fileSystemWatched. It counts the bytes
// the program reads and writes, under the lock of its owner.
type fileWatched struct {
	fileWatchedFile  filetable.File
	fileWatchedOwner *fileSystemWatched
	// fileWatchedRecord holds the counts so far and fileWatchedReported
	// the counts the server last got.
	fileWatchedRecord   TaskOpenFile
	fileWatchedReported TaskOpenFile
}

func (watched *fileWatched) Read(buffer []byte) (int, error) {
	count, err := watched.fileWatchedFile.Read(buffer)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileReadBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) Write(buffer []byte) (int, error) {
	count, err := watched.fileWatchedFile.Write(buffer)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileWrittenBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) Seek(offset int64, whence int) (int64, error) {
	return watched.fileWatchedFile.Seek(offset, whence)
}

func (watched *fileWatched) Sync() error {
	return watched.fileWatchedFile.Sync()
}

// Close closes the file and reports the close.
func (watched *fileWatched) Close() error {
	err := watched.fileWatchedFile.Close()
	watched.fileWatchedOwner.fileSystemWatchedClosed(watched)
	return err
}
