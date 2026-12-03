package packageencoder

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-tools-packagestore"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: only ReadProgram and StoredPackage; no depth gain
)

func PackagesToDiskSave(programKey packagestore.BucketKeyText, outDir string) error {
	if programKey == "" {
		return errors.New("save packages: empty program name")
	}
	if outDir == "" {
		return fmt.Errorf("save packages %s: empty output path", programKey)
	}
	stored, err := packageloader.ProgramRead(programKey)
	if err != nil {
		return err
	}
	err = os.Mkdir(outDir, 0755)
	if err != nil {
		return err
	}

	for _, pkg := range stored {
		dir := filepath.Join(outDir, "src")
		if pkg.Package.PackageName != "main" {
			if err := pathElementCheck(pkg.Package.PackageName); err != nil {
				return fmt.Errorf("package %s: %w", pkg.Package.PackageName, err)
			}
			dir = filepath.Join(dir, string(pkg.Package.PackageName))
		}

		err = FilesToDiskSave(pkg, dir)
		if err != nil {
			return err
		}
	}
	return nil
}

func FilesToDiskSave(pkg packageloader.StoredPackage, dir string) error {
	if dir == "" {
		return fmt.Errorf("save files of package %s: empty output path", pkg.Package.PackageName)
	}
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}
	for _, file := range pkg.Files {
		if err := pathElementCheck(file.FileName); err != nil {
			return fmt.Errorf("file %s of package %s: %w", file.FileName, pkg.Package.PackageName, err)
		}
		err = os.WriteFile(filepath.Join(dir, string(file.FileName)), file.Content, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

// pathElementCheck rejects a package or file name read from the database that
// is not a single path element, so stored data cannot write outside the
// output directory.
func pathElementCheck[PathElement ~string](element PathElement) error {
	text := string(element)
	if text == "" || text == "." || text == ".." || strings.ContainsAny(text, `/\`) || filepath.Base(text) != text || filepath.IsAbs(text) || filepath.VolumeName(text) != "" {
		return fmt.Errorf("unsafe name %q", text)
	}
	return nil
}
