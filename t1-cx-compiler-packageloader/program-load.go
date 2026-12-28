// VIOLATION HOST-038: F, the compiler reads source files itself. It moves to cx-host.

package packageloader

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore" // thin: only Add; no depth gain
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"      // thin: only CheckImport, IsBuiltinImport; no depth gain
	"golang.org/x/crypto/blake2b"
)

// packageMain is the package a program starts in.
const packageMain syspackages.PackageImportPathText = "main"

func CXProgramLoad(programKey packagestore.BucketKeyText, sourceCode []*os.File) (err error) {
	if programKey == "" {
		return errors.New("load program: empty program name")
	}
	if len(sourceCode) == 0 {
		return fmt.Errorf("load program %s: no source files", programKey)
	}

	// Gets the source files
	fileMap, err := createFileMap(sourceCode)
	if err != nil {
		return err
	}

	var packageListStruct PackageList
	importMap := make(map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText)

	// Start with the main package
	err = addNewPackage(&packageListStruct, packageMain, fileMap, importMap)
	if err != nil {
		return err
	}

	// load the imported packages
	err = loadImportPackages(&packageListStruct, packageMain, fileMap, importMap)
	if err != nil {
		return err
	}

	err = checkForDependencyLoop(importMap)
	if err != nil {
		return err
	}

	encoded, err := packageListStruct.MarshalBinary()
	if err != nil {
		return err
	}
	return packagestore.Add(programKey, encoded)
}

func createFileMap(files []*os.File) (fileMap map[syspackages.PackageImportPathText][]*os.File, err error) {
	fileMap = make(map[syspackages.PackageImportPathText][]*os.File)
	for _, file := range files {
		if file == nil {
			return fileMap, errors.New("create file map: nil source file")
		}
		absPath, err := filepath.Abs(file.Name())
		if err != nil {
			return fileMap, fmt.Errorf("%s: resolve path: %w", file.Name(), err)
		}
		packageName := syspackages.PackageImportPathText(filepath.Base(filepath.Dir(absPath)))
		filePackageName, err := getPackageName(file)
		if err != nil {
			return fileMap, err
		}
		if packageName == "src" {
			if filePackageName != packageMain {
				return fileMap, fmt.Errorf("%s: package error: package %s found in main", filepath.Base(file.Name()), filePackageName)
			}
			fileMap[packageMain] = append(fileMap[packageMain], file)
			continue
		}
		if filePackageName != packageName {
			return fileMap, fmt.Errorf("%s: package error: package %s found in %v", filepath.Base(file.Name()), filePackageName, packageName)
		}
		fileMap[packageName] = append(fileMap[packageName], file)
	}
	return fileMap, nil
}

func getPackageName(file *os.File) (syspackages.PackageImportPathText, error) {
	if file == nil {
		return "", errors.New("get package name: nil file")
	}
	openFile, err := os.Open(file.Name())
	if err != nil {
		return "", err
	}
	defer openFile.Close()

	scanner := bufio.NewScanner(openFile)

	for scanner.Scan() {
		line := strings.Fields(scanner.Text())
		if len(line) > 0 && line[0] == "package" {
			if len(line) < 2 {
				return "", fmt.Errorf("%s: package clause without a name", file.Name())
			}
			return syspackages.PackageImportPathText(line[1]), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("%s: read: %w", file.Name(), err)
	}
	return "", errors.New("file doesn't contain a package name")
}

//	Adds a new package to the package list and add imports of the new package to the import map
//	1. packageListStruct - package list pointer
//	2. packageName -  name of package to be added
//	3. fileMap - file map that contains the files
//	4. importMap - import map that contains the imports
//
// This function contains steps 4 - 9 of package loader
func addNewPackage(packageListStruct *PackageList, packageName syspackages.PackageImportPathText, fileMap map[syspackages.PackageImportPathText][]*os.File, importMap map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText) error {
	if packageListStruct == nil || fileMap == nil || importMap == nil {
		return errors.New("add package: nil package list, file map or import map")
	}
	if packageName == "" {
		return errors.New("add package: empty package name")
	}

	// Built-in packages are not in the directory
	if syspackages.ImportBuiltin(packageName) {
		return syspackages.ImportCheck(packageName)
	}

	// Checks if package is found in the directory
	files, ok := fileMap[packageName]
	if !ok {
		return fmt.Errorf("package %s not found", packageName)
	}

	// Creates the package struct
	packageStruct, err := createPackageStruct(packageName, files, Package{})
	if err != nil {
		return err
	}

	// Creates the import list
	importList, err := createImportList(files, []syspackages.PackageImportPathText{})
	if err != nil {
		return err
	}

	// Removes duplicates of imports and adds them to the import map
	newImportList := DuplicatesRemove(importList)
	importMap[packageName] = newImportList

	// Append the package to the package struct
	return packageListStruct.appendPackage(&packageStruct)
}

func getImports(file *os.File) ([]syspackages.PackageImportPathText, error) {
	if file == nil {
		return nil, errors.New("get imports: nil file")
	}
	content, err := os.ReadFile(file.Name())
	if err != nil {
		return nil, fmt.Errorf("%s: read: %w", file.Name(), err)
	}
	imports, err := Imports(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file.Name(), err)
	}
	return imports, nil
}

// checkForDependencyLoop walks the imports depth first in name order and
// reports the first loop it finds.
func checkForDependencyLoop(importMap map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText) error {
	packageNames := make([]syspackages.PackageImportPathText, 0, len(importMap))
	for packageName := range importMap {
		packageNames = append(packageNames, packageName)
	}
	sort.Slice(packageNames, func(left, right int) bool { return packageNames[left] < packageNames[right] })

	done := make(map[syspackages.PackageImportPathText]bool)
	var importChain []syspackages.PackageImportPathText
	var visit func(packageName syspackages.PackageImportPathText) error
	visit = func(packageName syspackages.PackageImportPathText) error {
		for i, onChain := range importChain {
			if onChain != packageName {
				continue
			}
			if i == len(importChain)-1 {
				return errors.New("Module " + string(packageName) + " imports itself")
			}
			var loop strings.Builder
			for _, chainPackage := range importChain[i:] {
				loop.WriteString(string(chainPackage) + " -> ")
			}
			return errors.New("Dependency loop between modules " + loop.String() + string(packageName))
		}
		if done[packageName] {
			return nil
		}
		importChain = append(importChain, packageName)
		for _, importName := range importMap[packageName] {
			if err := visit(importName); err != nil {
				return err
			}
		}
		importChain = importChain[:len(importChain)-1]
		done[packageName] = true
		return nil
	}
	for _, packageName := range packageNames {
		if err := visit(packageName); err != nil {
			return err
		}
	}
	return nil
}

func fileStructFromFile(file *os.File) (File, error) {
	if file == nil {
		return File{}, errors.New("file struct: nil file")
	}
	fileName := SourceFileName(filepath.Base(file.Name()))
	fileBytes, err := os.ReadFile(file.Name())
	if err != nil {
		return File{}, fmt.Errorf("%s: read: %w", file.Name(), err)
	}
	if uint64(len(fileBytes)) > math.MaxUint32 {
		return File{}, fmt.Errorf("%s: %d bytes does not fit the uint32 Length field", file.Name(), len(fileBytes))
	}
	fileHash := blake2b.Sum512(fileBytes)

	fileStruct := File{
		FileName:         fileName,
		ContentSizeBytes: uint32(len(fileBytes)),
		Content:          fileBytes,
		Blake2Hash:       Blake2HashHexText(fmt.Sprintf("%x", fileHash[:])),
	}

	return fileStruct, nil
}

// Creates Blake2Hash from file UUIDs
func blake2HashFromFileUUID(fileUUID []string) ([64]byte, error) {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err := encoder.Encode(fileUUID)
	if err != nil {
		return [64]byte{}, err
	}
	return blake2b.Sum512(buffer.Bytes()), nil
}

//	Creates Package Struct
//	1. packageName - name of the package
//	2. files - file list that are part of the package
//	3. packageStruct - pass an empty package struct "Package{}"
//
// This function works recursively
// NOTE: recursion with an accumulator the caller must pass, a loop would do. See #103.
func createPackageStruct(packageName syspackages.PackageImportPathText, files []*os.File, packageStruct Package) (Package, error) {

	// Base case
	if len(files) == 0 {
		return packageStruct, nil
	}

	packageStruct.PackageName = packageName

	// Create file struct
	currentIndex := len(files) - 1
	currentFile := files[currentIndex]
	fileStruct, err := fileStructFromFile(currentFile)
	if err != nil {
		return packageStruct, err
	}

	// Append file struct
	err = packageStruct.appendFile(&fileStruct)
	if err != nil {
		return packageStruct, err
	}

	// Remove file from slice
	newFiles := files[:currentIndex]

	// Generate Blake2Hash and add to package struct
	if len(newFiles) == 0 {
		hash, err := blake2HashFromFileUUID(packageStruct.Files)
		if err != nil {
			return packageStruct, err
		}

		packageStruct.Blake2Hash = Blake2HashHexText(fmt.Sprintf("%x", hash[:]))
	}

	return createPackageStruct(packageName, newFiles, packageStruct)
}

//	 Create an import list from the list of files
//		1. files - files list
//		2. importList - an empty slice
//
// This function works recursively
// NOTE: recursion with an accumulator the caller must pass, a loop would do. See #103.
func createImportList(files []*os.File, importList []syspackages.PackageImportPathText) ([]syspackages.PackageImportPathText, error) {
	// Base case
	if len(files) == 0 {
		return importList, nil
	}

	// Gets imports
	currentIndex := len(files) - 1
	currentFile := files[currentIndex]
	imports, err := getImports(currentFile)
	if err != nil {
		return importList, err
	}

	// Removes file from list
	importList = append(importList, imports...)
	newFiles := files[:currentIndex]

	return createImportList(newFiles, importList)
}

//	 Loads Import Packages
//		1. packageListStruct - package list pointer
//		2. parentName - package with imports
//		3. fileMap - file map that contains the files
//		4. importMap - import map that contains the imports
//
// This function works recursively, loading the import packages and then loading import packages of imports
func loadImportPackages(packageListStruct *PackageList, parentName syspackages.PackageImportPathText, fileMap map[syspackages.PackageImportPathText][]*os.File, importMap map[syspackages.PackageImportPathText][]syspackages.PackageImportPathText) error {
	for _, importName := range importMap[parentName] {
		// A package already in importMap is loaded. Skipping it stops an import
		// loop from recursing forever, checkForDependencyLoop reports it later.
		if _, loaded := importMap[importName]; loaded {
			continue
		}
		err := addNewPackage(packageListStruct, importName, fileMap, importMap)
		if err != nil {
			return err
		}

		// Load the imports of the import
		err = loadImportPackages(packageListStruct, importName, fileMap, importMap)
		if err != nil {
			return err
		}
	}

	return nil
}
