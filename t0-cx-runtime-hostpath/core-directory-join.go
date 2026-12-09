package hostpath

import "path/filepath"

// CoreDirectory is a directory that holds cx build cores by their file name,
// such as the directory corearchivewrite packs. The zero value is no
// directory.
type CoreDirectory struct {
	directoryText string
}

// CoreDirectoryNew validates directoryText as a host path.
func CoreDirectoryNew(directoryText string) (CoreDirectory, error) {
	if refusal := pathTextCheck(directoryText); refusal != nil {
		return CoreDirectory{}, refusal
	}
	return CoreDirectory{directoryText: directoryText}, nil
}

// Text returns the directory as given.
func (directory CoreDirectory) Text() string {
	return directory.directoryText
}

// CoreFileJoin returns the core coreFileNameText in directory.
func (directory CoreDirectory) CoreFileJoin(coreFileNameText string) (Path, error) {
	return PathNew(filepath.Join(directory.directoryText, coreFileNameText))
}

// CoreDirectory returns the path as a core directory, which has the same
// rules, for a --core that names a directory.
func (path Path) CoreDirectory() CoreDirectory {
	return CoreDirectory{directoryText: path.pathText}
}
