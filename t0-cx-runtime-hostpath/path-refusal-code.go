package hostpath

import "fmt"

// PathRefusalCode is the rule a host path broke.
type PathRefusalCode int

// The rules of the constructors of this package.
const (
	PathRefusalCodeEmpty PathRefusalCode = iota + 1
	PathRefusalCodeTooLong
	PathRefusalCodeNul
	PathRefusalCodeDirectory
	PathRefusalCodeElementUnsafe
	PathRefusalCodeByteOutsidePrintableAscii
)

// PathRefusal is the error of a constructor of this package.
type PathRefusal struct {
	PathRefusalCode PathRefusalCode
	pathText        string
}

func (refusal *PathRefusal) Error() string {
	switch refusal.PathRefusalCode {
	case PathRefusalCodeEmpty:
		return "empty path"
	case PathRefusalCodeTooLong:
		return fmt.Sprintf("path of %d bytes is longer than %d", len(refusal.pathText), PathLengthMaximum)
	case PathRefusalCodeNul:
		return fmt.Sprintf("path %q holds a NUL byte", refusal.pathText)
	case PathRefusalCodeDirectory:
		return fmt.Sprintf("path %q names a directory, not a file", refusal.pathText)
	case PathRefusalCodeByteOutsidePrintableAscii:
		index := pathByteOutsidePrintableAsciiIndexFind(refusal.pathText)
		return fmt.Sprintf("path %q holds byte 0x%02x at offset %d, a path holds only printable ASCII, 0x%02x to 0x%02x", refusal.pathText, refusal.pathText[index], index, pathByteAsciiPrintableFirstCode, pathByteAsciiPrintableLastCode)
	case PathRefusalCodeElementUnsafe:
		return fmt.Sprintf("unsafe name %q", refusal.pathText)
	}
	return fmt.Sprintf("path %q refused with code %d", refusal.pathText, refusal.PathRefusalCode)
}
