package packageloader

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"strconv"

	"github.com/skycoin/skycoin-cx/t0-cx-core-textsections"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-packagestore" // thin: only Add; no depth gain
	"golang.org/x/crypto/blake2b"
)

// Blake2HashHexText is a BLAKE2b-512 digest in hex.
type Blake2HashHexText string

// SourceFileName is the base name of a CX source file.
type SourceFileName string

type File struct {
	FileName         SourceFileName
	ContentSizeBytes uint32
	Content          []byte
	Blake2Hash       Blake2HashHexText
}

// MarshalBinary returns f in the text form, a [file] section with the length,
// hash and name, and a [content] section with the content as a quoted string.
func (f File) MarshalBinary() ([]byte, error) {
	return textFormEncode([]textsections.TextSection{
		{TextSectionName: "file", TextSectionColumns: []textsections.TextSectionColumnName{"length", "blake2-hash", "name"},
			TextSectionEntries: textFormEntries([]string{strconv.FormatUint(uint64(f.ContentSizeBytes), 10), fmt.Sprintf("%q", f.Blake2Hash), fmt.Sprintf("%q", f.FileName)})},
		{TextSectionName: "content", TextSectionColumns: []textsections.TextSectionColumnName{"quoted"},
			TextSectionEntries: textFormEntries([]string{fmt.Sprintf("%q", f.Content)})},
	})
}

// UnmarshalBinary reads f from what MarshalBinary wrote.
func (f *File) UnmarshalBinary(encoded []byte) error {
	sections, err := textFormDecode(encoded)
	if err != nil {
		return err
	}
	header, err := textFormSection(sections, "file")
	if err != nil {
		return err
	}
	content, err := textFormSection(sections, "content")
	if err != nil {
		return err
	}
	if len(header) != 1 || len(content) != 1 {
		return fmt.Errorf("want one file and one content entry, got %d and %d", len(header), len(content))
	}
	contentSizeBytes, err := strconv.ParseUint(header[0][0], 10, 32)
	if err != nil {
		return fmt.Errorf("file length: %w", err)
	}
	var decoded File
	decoded.ContentSizeBytes = uint32(contentSizeBytes)
	hash, err := textFormUnquote(header[0][1])
	if err != nil {
		return err
	}
	fileName, err := textFormUnquote(header[0][2])
	if err != nil {
		return err
	}
	decoded.Blake2Hash, decoded.FileName = Blake2HashHexText(hash), SourceFileName(fileName)
	text, err := textFormUnquote(content[0][0])
	if err != nil {
		return err
	}
	decoded.Content = []byte(text)
	*f = decoded
	return nil
}

func (f *File) getHash() ([64]byte, error) {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err := encoder.Encode(f)
	if err != nil {
		return [64]byte{}, err
	}
	return blake2b.Sum512(buffer.Bytes()), err
}

func (f *File) saveToDatabase(hash [64]byte) error {
	key := fmt.Sprintf("%x", hash[:])
	encoded, err := f.MarshalBinary()
	if err != nil {
		return fmt.Errorf("encode file %s: %w", f.FileName, err)
	}
	if err := packagestore.Add(packagestore.BucketKeyText(key), encoded); err != nil {
		return fmt.Errorf("save file %s: %w", f.FileName, err)
	}
	return nil
}
