package packageloader

import (
	"errors"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
)

// ImportFilesGet returns every file of the program stored under programName.
func ImportFilesGet(programName packagestore.BucketKeyText) (files []*File, err error) {
	if programName == "" {
		return files, errors.New("GetImportFiles: empty program name")
	}
	stored, err := ProgramRead(programName)
	if err != nil {
		return files, err
	}
	for _, pkg := range stored {
		for i := range pkg.Files {
			files = append(files, &pkg.Files[i])
		}
	}
	return files, nil
}
