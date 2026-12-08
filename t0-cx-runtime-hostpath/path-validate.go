// Package hostpath holds the paths of the host file system that cx and the
// tools read and write, each in a type whose constructor validates it, see
// #414. Program paths are sandbox.Path in t1-cx-runtime-sandbox.
package hostpath

import (
	"path/filepath"
	"strings"
)

// PathLengthMaximum is the longest host path accepted, in bytes. Synth set
// "Path lengths max of 255 characters" for the whole path on 2026-12-08, #414.
const PathLengthMaximum = 255

// A path holds only printable ASCII, the bytes from space to tilde, as Synth
// set "Unicode banned in path names" on 2026-12-08, #414.
const (
	pathByteAsciiPrintableFirstCode = 0x20
	pathByteAsciiPrintableLastCode  = 0x7e
)

// Path is a host path that is not empty, holds only printable ASCII and is
// at most PathLengthMaximum bytes. The zero value is no path.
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
	case pathByteOutsidePrintableAsciiIndexFind(pathText) >= 0:
		return &PathRefusal{PathRefusalCode: PathRefusalCodeByteOutsidePrintableAscii, pathText: pathText}
	}
	return nil
}

// pathByteOutsidePrintableAsciiIndexFind returns the offset of the first
// byte of pathText that is not printable ASCII, or -1.
func pathByteOutsidePrintableAsciiIndexFind(pathText string) int {
	for index := 0; index < len(pathText); index++ {
		if pathText[index] < pathByteAsciiPrintableFirstCode || pathText[index] > pathByteAsciiPrintableLastCode {
			return index
		}
	}
	return -1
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
