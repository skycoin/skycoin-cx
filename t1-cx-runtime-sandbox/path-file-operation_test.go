package sandbox

import "testing"

// Every file operation refuses to run without a sandbox root. cx always
// opens one, so no program reaches this.
func TestProgramSandboxRootMissing(t *testing.T) {
	programPath, fileError := PathFromBytes([]byte("a.txt"))
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf(nil))
	}
	_, openError := FileOpen(nil, programPath)
	_, createError := FileCreate(nil, programPath)
	_, readWriteError := FileOpenReadWrite(nil, programPath)
	_, listError := DirectoryList(nil, nil, programPath)
	fileErrors := map[string]*FileError{
		"open":             openError,
		"create":           createError,
		"open read write":  readWriteError,
		"remove":           FileRemove(nil, programPath),
		"directory create": DirectoryCreate(nil, programPath),
		"directory remove": DirectoryRemove(nil, programPath),
		"directory list":   listError,
	}
	for operation, fileError := range fileErrors {
		if fileError == nil || fileError.FileErrorCode != FileErrorCodeSandboxRootMissing {
			t.Errorf("%s without a root gave %+v", operation, fileError)
		}
	}
}
