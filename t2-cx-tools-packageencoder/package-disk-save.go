package packageencoder

import (
	"errors"
	"fmt"
	"os"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader" // thin: only ReadProgram and StoredPackage; no depth gain
)

func PackagesToDiskSave(programKey packagestore.BucketKeyText, outputDirectory hostpath.OutputDirectory) error {
	if programKey == "" {
		return errors.New("save packages: empty program name")
	}
	if outputDirectory == (hostpath.OutputDirectory{}) {
		return fmt.Errorf("save packages %s: empty output path", programKey)
	}
	stored, err := packageloader.ProgramRead(programKey)
	if err != nil {
		return err
	}
	err = os.Mkdir(outputDirectory.Text(), 0755)
	if err != nil {
		return err
	}

	for _, pkg := range stored {
		packageDirectory, err := outputDirectory.SourceDirectoryJoin()
		if err != nil {
			return err
		}
		if pkg.Package.PackageName != "main" {
			packageElement, err := hostpath.PathElementNameNew(string(pkg.Package.PackageName))
			if err != nil {
				return fmt.Errorf("package %s: %w", pkg.Package.PackageName, err)
			}
			packageDirectory, err = packageDirectory.ChildDirectoryJoin(packageElement)
			if err != nil {
				return fmt.Errorf("package %s: %w", pkg.Package.PackageName, err)
			}
		}

		err = FilesToDiskSave(pkg, packageDirectory)
		if err != nil {
			return err
		}
	}
	return nil
}

func FilesToDiskSave(pkg packageloader.StoredPackage, packageDirectory hostpath.OutputDirectory) error {
	if packageDirectory == (hostpath.OutputDirectory{}) {
		return fmt.Errorf("save files of package %s: empty output path", pkg.Package.PackageName)
	}
	err := os.MkdirAll(packageDirectory.Text(), 0755)
	if err != nil {
		return err
	}
	for _, file := range pkg.Files {
		fileElement, err := hostpath.PathElementNameNew(string(file.FileName))
		if err != nil {
			return fmt.Errorf("file %s of package %s: %w", file.FileName, pkg.Package.PackageName, err)
		}
		filePath, err := packageDirectory.ChildFileJoin(fileElement)
		if err != nil {
			return fmt.Errorf("file %s of package %s: %w", file.FileName, pkg.Package.PackageName, err)
		}
		err = os.WriteFile(filePath.Text(), file.Content, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}
