package ir

import "testing"

// ImageFileEncode sizes the file from the image, so no caller passes a file
// too short for it.
func TestUnreachableAssertImageFileEncodeIntoShortFile(t *testing.T) {
	image := Image{ImageStackSizeBytes: 64, ImageDataStart: 64, ImageData: make([]byte, 16), ImageEntryInit: ImageFuncNone}
	file := make([]byte, ImageFileEncodedSize(&image)-1)
	if size := ImageFileEncodeInto(file, &image); size != -1 {
		t.Errorf("a short file gives %d, want -1", size)
	}
}
