// Package hostpath holds the paths of the host file system that cx and the
// tools read and write, each in a type whose constructor validates it, see
// #414. Program paths are sandbox.Path in t1-cx-runtime-sandbox.
package hostpath

import (
	"path/filepath"
	"strings"
)

// PathLengthMaximum is the longest host path accepted, in bytes, PATH_MAX
// of Linux include/uapi/linux/limits.h.
const PathLengthMaximum = 4096

// Path is a host path that is not empty, holds no NUL byte and is at most
// PathLengthMaximum bytes. The zero value is no path.
type Path struct {
	pathText string
}

// PathNew validates pathText as a host path.
func PathNew(pathText string) (Path, error) {
	if refusal := pathTextCheck(pathText); refusal != nil {
		return Path{}, refusal
	}
	return Path{pathText: pathText}, nil
}

// Text returns the path as given, for the os and filepath calls.
func (path Path) Text() string {
	return path.pathText
}

func pathTextCheck(pathText string) *PathRefusal {
	switch {
	case pathText == "":
		return &PathRefusal{PathRefusalCode: PathRefusalCodeEmpty}
	case len(pathText) > PathLengthMaximum:
		return &PathRefusal{PathRefusalCode: PathRefusalCodeTooLong, pathText: pathText}
	case strings.IndexByte(pathText, 0) >= 0:
		return &PathRefusal{PathRefusalCode: PathRefusalCodeNul, pathText: pathText}
	}
	return nil
}

// filePathTextCheck is pathTextCheck for a path that names a file, which
// does not end in a separator or in a . or .. element.
func filePathTextCheck(pathText string) *PathRefusal {
	if refusal := pathTextCheck(pathText); refusal != nil {
		return refusal
	}
	lastElement := pathText[strings.LastIndexAny(pathText, pathSeparators)+1:]
	if lastElement == "" || lastElement == "." || lastElement == ".." {
		return &PathRefusal{PathRefusalCode: PathRefusalCodeDirectory, pathText: pathText}
	}
	return nil
}

// pathSeparators are the separators filepath accepts on this system.
const pathSeparators = "/" + string(filepath.Separator)
