package packageloader

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore" // thin: only Add; no depth gain
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t0-cx-core-textsections"
	"golang.org/x/crypto/blake2b"
)

// Package is a stored package. Its gob encoding is hashed into its key, so
// Files stays []string: a named element type would change the type name
// gob writes and every key.
type Package struct {
	PackageName syspackages.PackageImportPathText
	Blake2Hash  Blake2HashHexText
	Files       []string
}

// MarshalBinary returns p in the text form, a [package] section with the hash
// and name, and a [files] section with the key of each file.
func (p Package) MarshalBinary() ([]byte, error) {
	files := make([][]string, len(p.Files))
	for index, key := range p.Files {
		files[index] = []string{key}
	}
	return textFormEncode([]textsections.TextSection{
		{TextSectionName: "package", TextSectionColumns: []textsections.TextSectionColumnName{"blake2-hash", "name"},
			TextSectionEntries: textFormEntries([]string{fmt.Sprintf("%q", p.Blake2Hash), fmt.Sprintf("%q", p.PackageName)})},
		{TextSectionName: "files", TextSectionColumns: []textsections.TextSectionColumnName{"key"}, TextSectionEntries: textFormEntries(files...)},
	})
}

// UnmarshalBinary reads p from what MarshalBinary wrote.
func (p *Package) UnmarshalBinary(encoded []byte) error {
	sections, err := textFormDecode(encoded)
	if err != nil {
		return err
	}
	header, err := textFormSection(sections, "package")
	if err != nil {
		return err
	}
	files, err := textFormSection(sections, "files")
	if err != nil {
		return err
	}
	if len(header) != 1 {
		return fmt.Errorf("want one package entry, got %d", len(header))
	}
	var decoded Package
	hash, err := textFormUnquote(header[0][0])
	if err != nil {
		return err
	}
	packageName, err := textFormUnquote(header[0][1])
	if err != nil {
		return err
	}
	decoded.Blake2Hash, decoded.PackageName = Blake2HashHexText(hash), syspackages.PackageImportPathText(packageName)
	for _, row := range files {
		decoded.Files = append(decoded.Files, row[0])
	}
	*p = decoded
	return nil
}

// Encode a file and put it in the specified package
func (p *Package) appendFile(newFile *File) error {
	if newFile == nil {
		return errors.New("append file: nil file")
	}
	hash, err := newFile.getHash()
	if err != nil {
		return err
	}
	p.Files = append(p.Files, fmt.Sprintf("%x", hash[:]))
	err = newFile.saveToDatabase(hash)
	if err != nil {
		return err
	}
	return nil
}

func (p *Package) getHash() ([64]byte, error) {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err := encoder.Encode(p)
	if err != nil {
		return [64]byte{}, err
	}
	return blake2b.Sum512(buffer.Bytes()), err
}

func (p *Package) saveToDatabase(hash [64]byte) error {
	key := fmt.Sprintf("%x", hash[:])
	encoded, err := p.MarshalBinary()
	if err != nil {
		return fmt.Errorf("encode package %s: %w", p.PackageName, err)
	}
	if err := packagestore.Add(packagestore.BucketKeyText(key), encoded); err != nil {
		return fmt.Errorf("save package %s: %w", p.PackageName, err)
	}
	return nil
}
