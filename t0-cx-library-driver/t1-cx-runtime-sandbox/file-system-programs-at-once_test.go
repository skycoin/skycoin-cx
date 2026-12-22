package sandbox

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filetable"
)

// fileProgramRun does what one program does on fileSystem: it writes a file
// under a file index of its own table, reads it back and lists the root, its
// file log going to log.
func fileProgramRun(fileSystem FileSystem, table *filetable.FileTable, log *FileLog, content string) error {
	programPath, fileError := PathCleanLogged(nil, []byte(content+"/./data"), log)
	if fileError != nil {
		return fmt.Errorf("path: %s", fileError.FileErrorTextOf(nil))
	}
	directory, _ := PathCleanLogged(nil, []byte(content), log)
	if fileError := DirectoryCreate(fileSystem, directory); fileError != nil {
		return fmt.Errorf("directory: %s", fileError.FileErrorText)
	}
	for range 200 {
		file, fileError := FileCreate(fileSystem, programPath)
		if fileError != nil {
			return fmt.Errorf("create: %s", fileError.FileErrorText)
		}
		fileIndex := table.FileIndexTake(file)
		if fileIndex != 0 {
			return fmt.Errorf("file index %d, want 0 in a table of its own", fileIndex)
		}
		if _, err := table.FileGet(fileIndex).Write([]byte(content)); err != nil {
			return err
		}
		table.FileSeek(fileIndex, 0, io.SeekStart)
		read, err := io.ReadAll(table.FileGet(fileIndex))
		if err != nil || string(read) != content {
			return fmt.Errorf("read %q, %v, want %q", read, err, content)
		}
		root, _ := PathClean(nil, []byte("."))
		if _, fileError := DirectoryList(nil, fileSystem, root); fileError != nil {
			return fmt.Errorf("list: %s", fileError.FileErrorText)
		}
		if !table.FileClose(fileIndex) {
			return fmt.Errorf("the file index %d did not close", fileIndex)
		}
	}
	return nil
}

// Two programs on one ram disk use the same file index at the same time for
// files of their own, and each logs only its own calls.
func TestFunctionalFileSystemProgramsAtOnce(t *testing.T) {
	fileSystem := FileSystemMemoryMake()
	var programs sync.WaitGroup
	var logs [2]bytes.Buffer
	names := [2]string{"first", "second"}
	for program, name := range names {
		programs.Go(func() {
			var table filetable.FileTable
			if err := fileProgramRun(fileSystem, &table, &FileLog{FileLogWriter: &logs[program]}, name); err != nil {
				t.Errorf("program %s: %v", name, err)
			}
		})
	}
	programs.Wait()
	for program, name := range names {
		text := logs[program].String()
		if !strings.Contains(text, "FileCreate: Creating '"+name+"/data' in 'memory'") || strings.Contains(text, names[1-program]) {
			t.Errorf("the log of program %s holds the wrong calls:\n%.300s", name, text)
		}
	}
}

// The end of a program closes the files it left open and no file of another
// program, and a later file starts at index 0 again.
func TestFunctionalFileTableClose(t *testing.T) {
	fileSystem := FileSystemMemoryMake()
	programPath, _ := PathClean(nil, []byte("data"))
	var ending, running filetable.FileTable
	var files [3]filetable.File
	for index := range files {
		file, fileError := FileCreate(fileSystem, programPath)
		if fileError != nil {
			t.Fatal(fileError.FileErrorText)
		}
		files[index] = file
	}
	ending.FileIndexTake(files[0])
	ending.FileIndexTake(files[1])
	fileIndex := running.FileIndexTake(files[2])
	ending.FileTableClose()
	for index, file := range files[:2] {
		if file.Sync() == nil {
			t.Errorf("file %d of the ended program is open", index)
		}
	}
	if ending.FileGet(0) != nil || ending.FileGet(1) != nil {
		t.Error("the table of the ended program holds a file")
	}
	if running.FileGet(fileIndex) == nil || files[2].Sync() != nil {
		t.Error("the end of one program closed the file of another")
	}
}
