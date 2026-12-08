package hostpath

import (
	"path/filepath"
	"strings"
)

// PathElementName is one name of a path, read from stored data and written
// to disk. It is not ".", "..", absolute or a volume, and holds no separator,
// so stored data cannot write outside the directory it is joined to.
type PathElementName struct {
	elementText string
}

// PathElementNameNew validates elementText as one path element.
func PathElementNameNew(elementText string) (PathElementName, error) {
	if elementText == "" {
		return PathElementName{}, &PathRefusal{PathRefusalCode: PathRefusalCodeElementUnsafe, pathText: elementText}
	}
	if refusal := pathTextCheck(elementText); refusal != nil {
		return PathElementName{}, refusal
	}
	if elementText == "." || elementText == ".." || filepath.Base(elementText) != elementText || filepath.IsAbs(elementText) || filepath.VolumeName(elementText) != "" || strings.ContainsAny(elementText, `/\`) {
		return PathElementName{}, &PathRefusal{PathRefusalCode: PathRefusalCodeElementUnsafe, pathText: elementText}
	}
	return PathElementName{elementText: elementText}, nil
}

// Text returns the element as given.
func (element PathElementName) Text() string {
	return element.elementText
}

// OutputDirectory is a directory a tool writes a tree of files into. It is
// joined only with a PathElementName. The zero value is no directory.
type OutputDirectory struct {
	directoryText string
}

// OutputDirectoryNew validates directoryText as a host path.
func OutputDirectoryNew(directoryText string) (OutputDirectory, error) {
	if refusal := pathTextCheck(directoryText); refusal != nil {
		return OutputDirectory{}, refusal
	}
	return OutputDirectory{directoryText: directoryText}, nil
}

// Text returns the directory as given.
func (directory OutputDirectory) Text() string {
	return directory.directoryText
}

// SourceDirectoryJoin returns the src directory below directory.
func (directory OutputDirectory) SourceDirectoryJoin() (OutputDirectory, error) {
	return OutputDirectoryNew(filepath.Join(directory.directoryText, sourceDirectoryElementText))
}

// ChildDirectoryJoin returns the directory element below directory.
func (directory OutputDirectory) ChildDirectoryJoin(element PathElementName) (OutputDirectory, error) {
	return OutputDirectoryNew(filepath.Join(directory.directoryText, element.elementText))
}

// ChildFileJoin returns the file element in directory.
func (directory OutputDirectory) ChildFileJoin(element PathElementName) (Path, error) {
	return PathNew(filepath.Join(directory.directoryText, element.elementText))
}
