package declarationextractor_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: tests use only LoadCXProgram; no depth gain
	"github.com/skycoin/skycoin-cx/t5-cx-tools-packagefiles"  // thin: tests use only GetImportFiles; tests only, could move the test to t5-cx-tools-packagefiles, tier 6 to 2
	"github.com/skycoin/skycoin-cx/t6-cx-compiler-declarationextractor"
)

// Sets the offset for windows or other os
func setOffset(offset int, lineNumber int) int {
	// .gitattributes checks .cx files out with LF on every OS, so the
	// offsets are the same on Windows.
	return offset
}

func TestDeclarationExtractor_ReplaceCommentsWithWhitespaces(t *testing.T) {

	tests := []struct {
		scenario            string
		testDir             string
		wantCommentReplaced string
	}{
		{
			scenario:            "Has comments",
			testDir:             "./test_files/ReplaceCommentsWithWhitespaces/HasComments.cx",
			wantCommentReplaced: "./test_files/ReplaceCommentsWithWhitespaces/HasCommentsResult.cx",
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}
			wantBytes, err := os.ReadFile(tc.wantCommentReplaced)
			if err != nil {
				t.Fatal(err)
			}
			commentReplaced := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)

			if len(srcBytes) != len(commentReplaced) {
				t.Errorf("Length not the same: original %vbytes, replaced %vbytes", len(srcBytes), len(commentReplaced))
			}

			srcLines := bytes.Count(srcBytes, []byte("\n")) + 1
			newLines := bytes.Count(commentReplaced, []byte("\n")) + 1

			if srcLines != newLines {
				t.Errorf("Lines not equal: original %vlines, new %vlines", srcLines, newLines)
			}

			if string(commentReplaced) != string(wantBytes) {
				t.Errorf("want comments replaced\n%v\ngot\n%v", string(wantBytes), string(commentReplaced))
				file, err := os.Create("gotCommentsReplaced.cx")
				if err != nil {
					t.Fatal(err)
				}
				file.Write(commentReplaced)
			}
		})
	}
}

func TestDeclarationExtractor_ReplaceStringContentsWithWhitespaces(t *testing.T) {

	tests := []struct {
		scenario                   string
		testDir                    string
		wantStringContentsReplaced string
		wantErr                    error
	}{
		{
			scenario:                   "Has String",
			testDir:                    "./test_files/ReplaceStringContentsWithWhitespaces/HasString.cx",
			wantStringContentsReplaced: "./test_files/ReplaceStringContentsWithWhitespaces/HasString.cxStringContentsReplaced.cx",
			wantErr:                    nil,
		},
		{
			scenario:                   "Syntax Error",
			testDir:                    "./test_files/ReplaceStringContentsWithWhitespaces/SyntaxError.cx",
			wantStringContentsReplaced: "./test_files/ReplaceStringContentsWithWhitespaces/SyntaxError.cxStringContentsReplaced.cx",
			wantErr:                    errors.New("9: syntax error: quote not terminated"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}
			wantBytes, err := os.ReadFile(tc.wantStringContentsReplaced)
			if err != nil {
				t.Fatal(err)
			}
			stringContentsReplaced, gotErr := declarationextractor.ReplaceStringContentsWithWhitespaces(srcBytes)

			if len(srcBytes) != len(stringContentsReplaced) {
				t.Errorf("Length not the same: original %vbytes, replaced %vbytes", len(srcBytes), len(stringContentsReplaced))
			}

			srcLines := bytes.Count(srcBytes, []byte("\n")) + 1
			newLines := bytes.Count(stringContentsReplaced, []byte("\n")) + 1

			if srcLines != newLines {
				t.Errorf("Lines not equal: original %vlines, new %vlines", srcLines, newLines)
			}

			if string(stringContentsReplaced) != string(wantBytes) {
				t.Errorf("want string contents replaced\n%v\ngot\n%v", string(wantBytes), string(stringContentsReplaced))
				file, err := os.Create(tc.testDir + "gotStringContentsReplaced.cx")
				if err != nil {
					t.Fatal(err)
				}
				file.Write(stringContentsReplaced)
			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}

		})
	}
}

func TestDeclarationExtractor_ExtractImports(t *testing.T) {

	tests := []struct {
		scenario    string
		testDir     string
		wantImports []declarationextractor.ImportDeclaration
		wantErr     error
	}{
		{
			scenario: "Has Imports",
			testDir:  "./test_files/ExtractImports/HasImports.cx",
			wantImports: []declarationextractor.ImportDeclaration{
				{
					PackageName:     "bar",
					FileName:        "./test_files/ExtractImports/HasImports.cx",
					LineSourceIndex: 34,
					ImportName:      "foo",
				},
				{
					PackageName:     "bar",
					FileName:        "./test_files/ExtractImports/HasImports.cx",
					LineSourceIndex: 35,
					ImportName:      "nosal",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractImports/HasImports.cx",
					LineSourceIndex: 57,
					ImportName:      "foo",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractImports/HasImports.cx",
					LineSourceIndex: 58,
					ImportName:      "bar",
				},
			},
		},
		{
			scenario: "Has Imports",
			testDir:  "./test_files/ExtractImports/PackageError.cx",
			wantImports: []declarationextractor.ImportDeclaration{
				{
					PackageName:     "bar",
					FileName:        "./test_files/ExtractImports/PackageError.cx",
					LineSourceIndex: 34,
					ImportName:      "foo",
				},
				{
					PackageName:     "bar",
					FileName:        "./test_files/ExtractImports/PackageError.cx",
					LineSourceIndex: 35,
					ImportName:      "nosal",
				},
			},
			wantErr: errors.New("PackageError.cx:54: syntax error: package declaration"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotImports, gotErr := declarationextractor.ImportsExtract(ReplaceCommentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantImport := range tc.wantImports {

				var match bool = false
				var gotImportF declarationextractor.ImportDeclaration

				for _, gotImport := range gotImports {
					gotImportF = gotImport
					if gotImport.ImportName == wantImport.ImportName &&
						gotImport.PackageName == wantImport.PackageName {
						if gotImport == wantImport {
							match = true
						}
						break
					}
				}

				if !match {
					t.Errorf("want Import %v, got %v", wantImport, gotImportF)
				}

				if (gotErr != nil && tc.wantErr == nil) ||
					(gotErr == nil && tc.wantErr != nil) {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}

				if gotErr != nil && tc.wantErr != nil {
					if gotErr.Error() != tc.wantErr.Error() {
						t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
					}
				}

			}
		})
	}
}

func TestDeclarationExtractor_ExtractGlobals(t *testing.T) {

	tests := []struct {
		scenario    string
		testDir     string
		wantGlobals []declarationextractor.GlobalDeclaration
		wantErr     error
	}{
		{
			scenario: "Has Globals",
			testDir:  "./test_files/ExtractGlobals/HasGlobals.cx",
			wantGlobals: []declarationextractor.GlobalDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractGlobals/HasGlobals.cx",
					StartOffset:        222,
					SizeBytes:          30,
					LineSourceIndex:    15,
					GlobalVariableName: "fooV",
				},
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractGlobals/HasGlobals.cx",
					StartOffset:        253,
					SizeBytes:          16,
					LineSourceIndex:    16,
					GlobalVariableName: "fooA",
				},
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractGlobals/HasGlobals.cx",
					StartOffset:        270,
					SizeBytes:          12,
					LineSourceIndex:    17,
					GlobalVariableName: "fooR",
				},
			},
			wantErr: nil,
		},
		{
			scenario: "Has Globals 2",
			testDir:  "./test_files/ExtractGlobals/HasGlobals2.cx",
			wantGlobals: []declarationextractor.GlobalDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractGlobals/HasGlobals2.cx",
					StartOffset:        153,
					SizeBytes:          56,
					LineSourceIndex:    12,
					GlobalVariableName: "fooV",
				},
			},
			wantErr: nil,
		},
		{
			scenario:    "Package Error",
			testDir:     "./test_files/ExtractGlobals/PackageError.cx",
			wantGlobals: []declarationextractor.GlobalDeclaration{},
			wantErr:     errors.New("PackageError.cx:10: syntax error: package declaration"),
		},
		{
			scenario: "Syntax Error",
			testDir:  "./test_files/ExtractGlobals/SyntaxError.cx",
			wantGlobals: []declarationextractor.GlobalDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractGlobals/SyntaxError.cx",
					StartOffset:        153,
					SizeBytes:          56,
					LineSourceIndex:    12,
					GlobalVariableName: "fooV",
				},
			},
			wantErr: errors.New("SyntaxError.cx:23: syntax error: global declaration"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotGlobals, gotErr := declarationextractor.GlobalsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantGlobal := range tc.wantGlobals {

				wantGlobal.StartOffset = setOffset(wantGlobal.StartOffset, wantGlobal.LineSourceIndex)

				var match bool = false
				var gotGlobalF declarationextractor.GlobalDeclaration

				for _, gotGlobal := range gotGlobals {

					if gotGlobal.GlobalVariableName == wantGlobal.GlobalVariableName {

						if gotGlobal == wantGlobal {
							match = true
						}
						gotGlobalF = gotGlobal

						break
					}

				}

				if !match {
					t.Errorf("want global %v, got %v", wantGlobal, gotGlobalF)
				}

			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}
		})
	}
}

func TestDeclarationExtractor_ExtractEnums(t *testing.T) {

	tests := []struct {
		scenario  string
		testDir   string
		wantEnums []declarationextractor.EnumDeclaration
		wantErr   error
	}{
		{
			scenario: "Has Enums",
			testDir:  "./test_files/ExtractEnums/HasEnums.cx",
			wantEnums: []declarationextractor.EnumDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     26,
					SizeBytes:       17,
					LineSourceIndex: 4,
					Type:            "int",
					Value:           0,
					EnumName:        "Summer",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     45,
					SizeBytes:       6,
					LineSourceIndex: 5,
					Type:            "int",
					Value:           1,
					EnumName:        "Autumn",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     53,
					SizeBytes:       6,
					LineSourceIndex: 6,
					Type:            "int",
					Value:           2,
					EnumName:        "Winter",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     61,
					SizeBytes:       6,
					LineSourceIndex: 7,
					Type:            "int",
					Value:           3,
					EnumName:        "Spring",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     83,
					SizeBytes:       11,
					LineSourceIndex: 11,
					Type:            "",
					Value:           0,
					EnumName:        "Apples",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/HasEnums.cx",
					StartOffset:     99,
					SizeBytes:       11,
					LineSourceIndex: 12,
					Type:            "",
					Value:           1,
					EnumName:        "Oranges",
				},
			},
		},
		{
			scenario:  "Package Error",
			testDir:   "./test_files/ExtractEnums/PackageError.cx",
			wantEnums: []declarationextractor.EnumDeclaration{},
			wantErr:   errors.New("PackageError.cx:1: syntax error: package declaration"),
		},
		{
			scenario: "Syntax Error",
			testDir:  "./test_files/ExtractEnums/SyntaxError.cx",
			wantEnums: []declarationextractor.EnumDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     26,
					SizeBytes:       17,
					LineSourceIndex: 4,
					Type:            "int",
					Value:           0,
					EnumName:        "Summer",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     45,
					SizeBytes:       6,
					LineSourceIndex: 5,
					Type:            "int",
					Value:           1,
					EnumName:        "Autumn",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     53,
					SizeBytes:       6,
					LineSourceIndex: 6,
					Type:            "int",
					Value:           2,
					EnumName:        "Winter",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     61,
					SizeBytes:       6,
					LineSourceIndex: 7,
					Type:            "int",
					Value:           3,
					EnumName:        "Spring",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     83,
					SizeBytes:       11,
					LineSourceIndex: 11,
					Type:            "",
					Value:           0,
					EnumName:        "Apples",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractEnums/SyntaxError.cx",
					StartOffset:     99,
					SizeBytes:       11,
					LineSourceIndex: 12,
					Type:            "",
					Value:           1,
					EnumName:        "Oranges",
				},
			},
			wantErr: errors.New("SyntaxError.cx:13: syntax error: enum declaration"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotEnums, gotErr := declarationextractor.EnumsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantEnum := range tc.wantEnums {

				wantEnum.StartOffset = setOffset(wantEnum.StartOffset, wantEnum.LineSourceIndex)

				var match bool
				var gotEnumF declarationextractor.EnumDeclaration

				for _, gotEnum := range gotEnums {
					if gotEnum.EnumName == wantEnum.EnumName {
						if gotEnum == wantEnum {
							match = true
						}
						gotEnumF = gotEnum
						break
					}
				}

				if !match {
					t.Errorf("want enum %v, got %v", wantEnum, gotEnumF)
				}
			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}

		})
	}
}

func TestDeclarationExtractor_ExtractTypeDefinitions(t *testing.T) {

	tests := []struct {
		scenario            string
		testDir             string
		wantTypeDefinitions []declarationextractor.TypeDefinitionDeclaration
		wantErr             error
	}{
		{
			scenario: "Has Type Definitions",
			testDir:  "./test_files/ExtractTypeDefinitions/HasTypeDefinitions.cx",
			wantTypeDefinitions: []declarationextractor.TypeDefinitionDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/HasTypeDefinitions.cx",
					StartOffset:        14,
					SizeBytes:          18,
					LineSourceIndex:    3,
					TypeDefinitionName: "Direction",
				},
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/HasTypeDefinitions.cx",
					StartOffset:        100,
					SizeBytes:          15,
					LineSourceIndex:    12,
					TypeDefinitionName: "Season",
				},
			},
		},
		{
			scenario:            "Package Error",
			testDir:             "./test_files/ExtractTypeDefinitions/PackageError.cx",
			wantTypeDefinitions: []declarationextractor.TypeDefinitionDeclaration{},
			wantErr:             errors.New("PackageError.cx:1: syntax error: package declaration"),
		},
		{
			scenario: "Syntax Error",
			testDir:  "./test_files/ExtractTypeDefinitions/SyntaxError.cx",
			wantTypeDefinitions: []declarationextractor.TypeDefinitionDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/SyntaxError.cx",
					StartOffset:        14,
					SizeBytes:          18,
					LineSourceIndex:    3,
					TypeDefinitionName: "Direction",
				},
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/SyntaxError.cx",
					StartOffset:        100,
					SizeBytes:          15,
					LineSourceIndex:    12,
					TypeDefinitionName: "Season",
				},
			},
			wantErr: errors.New("SyntaxError.cx:21: syntax error: type definition declaration"),
		},
		{
			scenario: "Syntax Error 2",
			testDir:  "./test_files/ExtractTypeDefinitions/SyntaxError2.cx",
			wantTypeDefinitions: []declarationextractor.TypeDefinitionDeclaration{
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/SyntaxError2.cx",
					StartOffset:        14,
					SizeBytes:          18,
					LineSourceIndex:    3,
					TypeDefinitionName: "Direction",
				},
				{
					PackageName:        "main",
					FileName:           "./test_files/ExtractTypeDefinitions/SyntaxError2.cx",
					StartOffset:        100,
					SizeBytes:          15,
					LineSourceIndex:    12,
					TypeDefinitionName: "Season",
				},
			},
			wantErr: errors.New("SyntaxError2.cx:21: syntax error: type definition declaration"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotTypeDefinitions, gotErr := declarationextractor.TypeDefinitionsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantTypeDef := range tc.wantTypeDefinitions {

				wantTypeDef.StartOffset = setOffset(wantTypeDef.StartOffset, wantTypeDef.LineSourceIndex)

				var gotTypeDefF declarationextractor.TypeDefinitionDeclaration
				var match bool

				for _, gotTypeDef := range gotTypeDefinitions {

					if gotTypeDef.TypeDefinitionName == wantTypeDef.TypeDefinitionName {

						gotTypeDefF = gotTypeDef
						if gotTypeDef == wantTypeDef {
							match = true
						}

						break
					}
				}

				if !match {
					t.Errorf("want type definition %v, got %v", wantTypeDef, gotTypeDefF)
				}
			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}

		})
	}
}

func TestDeclarationExtractor_ExtractStructs(t *testing.T) {

	tests := []struct {
		scenario    string
		testDir     string
		wantStructs []declarationextractor.StructDeclaration
		wantErr     error
	}{
		{
			scenario: "Has structs",
			testDir:  "./test_files/ExtractStructs/HasStructs.cx",
			wantStructs: []declarationextractor.StructDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/HasStructs.cx",
					StartOffset:     58,
					SizeBytes:       17,
					LineSourceIndex: 5,
					StructName:      "Point",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "x",
							StartOffset:     79,
							SizeBytes:       5,
							LineSourceIndex: 6,
						},
						{
							StructFieldName: "y",
							StartOffset:     86,
							SizeBytes:       5,
							LineSourceIndex: 7,
						},
					},
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/HasStructs.cx",
					StartOffset:     121,
					SizeBytes:       19,
					LineSourceIndex: 11,
					StructName:      "Strings",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "lBound",
							StartOffset:     144,
							SizeBytes:       10,
							LineSourceIndex: 12,
						},
						{
							StructFieldName: "string",
							StartOffset:     156,
							SizeBytes:       10,
							LineSourceIndex: 13,
						},
						{
							StructFieldName: "stringA",
							StartOffset:     168,
							SizeBytes:       13,
							LineSourceIndex: 14,
						},
						{
							StructFieldName: "rBound",
							StartOffset:     183,
							SizeBytes:       10,
							LineSourceIndex: 15,
						},
					},
				},
			},
		},
		{
			scenario: "Has Struct 2",
			testDir:  "./test_files/ExtractStructs/HasStructs2.cx",
			wantStructs: []declarationextractor.StructDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/HasStructs2.cx",
					StartOffset:     14,
					SizeBytes:       17,
					LineSourceIndex: 3,
					StructName:      "Point",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "x",
							StartOffset:     35,
							SizeBytes:       5,
							LineSourceIndex: 4,
						},
						{
							StructFieldName: "y",
							StartOffset:     42,
							SizeBytes:       5,
							LineSourceIndex: 5,
						},
					},
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/HasStructs2.cx",
					StartOffset:     51,
					SizeBytes:       18,
					LineSourceIndex: 8,
					StructName:      "Canvas",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "points",
							StartOffset:     73,
							SizeBytes:       16,
							LineSourceIndex: 9,
						},
					},
				},
			},
		},
		{
			scenario:    "Package Error",
			testDir:     "./test_files/ExtractStructs/PackageError.cx",
			wantStructs: []declarationextractor.StructDeclaration{},
			wantErr:     errors.New("PackageError.cx:2: syntax error: package declaration"),
		},
		{
			scenario: "Syntax Error",
			testDir:  "./test_files/ExtractStructs/SyntaxError.cx",
			wantStructs: []declarationextractor.StructDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/SyntaxError.cx",
					StartOffset:     14,
					SizeBytes:       17,
					LineSourceIndex: 3,
					StructName:      "Point",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "x",
							StartOffset:     35,
							SizeBytes:       5,
							LineSourceIndex: 4,
						},
						{
							StructFieldName: "y",
							StartOffset:     42,
							SizeBytes:       5,
							LineSourceIndex: 5,
						},
					},
				},
			},
			wantErr: errors.New("SyntaxError.cx:8: syntax error: struct declaration"),
		},
		{
			scenario: "Syntax Error 2",
			testDir:  "./test_files/ExtractStructs/SyntaxError2.cx",
			wantStructs: []declarationextractor.StructDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractStructs/SyntaxError2.cx",
					StartOffset:     58,
					SizeBytes:       17,
					LineSourceIndex: 5,
					StructName:      "Point",
					StructFields: []*declarationextractor.StructField{
						{
							StructFieldName: "x",
							StartOffset:     79,
							SizeBytes:       5,
							LineSourceIndex: 6,
						},
						{
							StructFieldName: "y",
							StartOffset:     86,
							SizeBytes:       5,
							LineSourceIndex: 7,
						},
					},
				},
			},
			wantErr: errors.New("SyntaxError2.cx:16: syntax error:struct field"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}
			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotStructs, gotErr := declarationextractor.StructsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantStruct := range tc.wantStructs {

				wantStruct.StartOffset = setOffset(wantStruct.StartOffset, wantStruct.LineSourceIndex)

				var match bool

				var gotStructF declarationextractor.StructDeclaration

				for _, gotStruct := range gotStructs {

					if gotStruct.StructName == wantStruct.StructName {

						gotStructF = gotStruct

						if gotStruct.FileName == wantStruct.FileName &&
							gotStruct.StartOffset == wantStruct.StartOffset &&
							gotStruct.SizeBytes == wantStruct.SizeBytes &&
							gotStruct.LineSourceIndex == wantStruct.LineSourceIndex &&
							gotStruct.PackageName == wantStruct.PackageName {

							var fieldMatch bool = true

							for k, wantField := range wantStruct.StructFields {

								if *gotStruct.StructFields[k] != *wantField {
									fieldMatch = false
									break
								}

							}

							if fieldMatch {
								match = true
							}
							break
						}
						break
					}

				}

				if !match {
					t.Errorf("want struct %v", wantStruct)
					for _, wantField := range wantStruct.StructFields {
						t.Error(wantField)
					}
					t.Errorf("got %v", gotStructF)
					for _, gotField := range gotStructF.StructFields {
						t.Error(gotField)
					}
				}
			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}
		})
	}
}

func TestDeclarationExtractor_ExtractFuncs(t *testing.T) {

	tests := []struct {
		scenario  string
		testDir   string
		wantFuncs []declarationextractor.FuncDeclaration
		wantErr   error
	}{
		{
			scenario: "Has funcs",
			testDir:  "./test_files/ExtractFuncs/HasFuncs.cx",
			wantFuncs: []declarationextractor.FuncDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/HasFuncs.cx",
					StartOffset:     322,
					SizeBytes:       12,
					LineSourceIndex: 20,
					FuncName:        "main",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/HasFuncs.cx",
					StartOffset:     14,
					SizeBytes:       53,
					LineSourceIndex: 3,
					FuncName:        "addition",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/HasFuncs.cx",
					StartOffset:     104,
					SizeBytes:       50,
					LineSourceIndex: 7,
					FuncName:        "minus",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/HasFuncs.cx",
					StartOffset:     226,
					SizeBytes:       29,
					LineSourceIndex: 15,
					FuncName:        "printName",
				},
			},
		},
		{
			scenario:  "Package Error",
			testDir:   "./test_files/ExtractFuncs/PackageError.cx",
			wantFuncs: []declarationextractor.FuncDeclaration{},
			wantErr:   errors.New("PackageError.cx:1: syntax error: package declaration"),
		},
		{
			scenario: "Syntax Error",
			testDir:  "./test_files/ExtractFuncs/SyntaxError.cx",
			wantFuncs: []declarationextractor.FuncDeclaration{
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/SyntaxError.cx",
					StartOffset:     322,
					SizeBytes:       12,
					LineSourceIndex: 20,
					FuncName:        "main",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/SyntaxError.cx",
					StartOffset:     14,
					SizeBytes:       53,
					LineSourceIndex: 3,
					FuncName:        "addition",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/SyntaxError.cx",
					StartOffset:     104,
					SizeBytes:       50,
					LineSourceIndex: 7,
					FuncName:        "minus",
				},
				{
					PackageName:     "main",
					FileName:        "./test_files/ExtractFuncs/SyntaxError.cx",
					StartOffset:     226,
					SizeBytes:       29,
					LineSourceIndex: 15,
					FuncName:        "printName",
				},
			},
			wantErr: errors.New("SyntaxError.cx:31: syntax error: func declaration"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			gotFuncs, gotErr := declarationextractor.FuncsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))

			for _, wantFunc := range tc.wantFuncs {

				wantFunc.StartOffset = setOffset(wantFunc.StartOffset, wantFunc.LineSourceIndex)

				var match bool
				var gotFuncF declarationextractor.FuncDeclaration

				for _, gotFunc := range gotFuncs {
					if gotFunc.FuncName == wantFunc.FuncName {
						if gotFunc == wantFunc {
							match = true
						}
						gotFuncF = gotFunc
						break
					}
				}
				if !match {
					t.Errorf("want func %v, got %v", wantFunc, gotFuncF)
				}
			}

			if (gotErr != nil && tc.wantErr == nil) ||
				(gotErr == nil && tc.wantErr != nil) {
				t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
			}

			if gotErr != nil && tc.wantErr != nil {
				if gotErr.Error() != tc.wantErr.Error() {
					t.Errorf("want error %v, got %v", tc.wantErr, gotErr)
				}
			}
		})
	}
}

func TestDeclarationExtractor_ReDeclarationCheck(t *testing.T) {

	tests := []struct {
		scenario               string
		testDir                string
		wantReDeclarationError error
	}{
		{
			scenario:               "No Redeclaration",
			testDir:                "./test_files/ReDeclarationCheck/NoRedeclaration.cx",
			wantReDeclarationError: nil,
		},
		{
			scenario:               "Redeclared import",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredImport.cx",
			wantReDeclarationError: errors.New("RedeclaredImport.cx:4: redeclaration error: import: testimport"),
		},
		{
			scenario:               "Redeclared global",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredGlobal.cx",
			wantReDeclarationError: errors.New("RedeclaredGlobal.cx:5: redeclaration error: global: banana"),
		},
		{
			scenario:               "Redeclared enum",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredEnum.cx",
			wantReDeclarationError: errors.New("RedeclaredEnum.cx:8: redeclaration error: enum: myEnum"),
		},
		{
			scenario:               "Redeclared type definition",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredTypeDefinition.cx",
			wantReDeclarationError: errors.New("RedeclaredTypeDefinition.cx:21: redeclaration error: type definition: Season"),
		},
		{
			scenario:               "Redeclared struct",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredStruct.cx",
			wantReDeclarationError: errors.New("RedeclaredStruct.cx:15: redeclaration error: struct: Animal"),
		},
		{
			scenario:               "Redeclared struct field",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredStructField.cx",
			wantReDeclarationError: errors.New("RedeclaredStructField.cx:13: redeclaration error: struct field: name"),
		},
		{
			scenario:               "Redeclared func",
			testDir:                "./test_files/ReDeclarationCheck/RedeclaredFunc.cx",
			wantReDeclarationError: errors.New("RedeclaredFunc.cx:23: redeclaration error: func: add"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			imports, err := declarationextractor.ImportsExtract(ReplaceCommentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			globals, err := declarationextractor.GlobalsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			enums, err := declarationextractor.EnumsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			typeDefinitions, err := declarationextractor.TypeDefinitionsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			structs, err := declarationextractor.StructsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			funcs, err := declarationextractor.FuncsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			gotReDeclarationError := declarationextractor.ReDeclarationCheck(imports, globals, enums, typeDefinitions, structs, funcs)

			if (gotReDeclarationError != nil && tc.wantReDeclarationError == nil) ||
				(gotReDeclarationError == nil && tc.wantReDeclarationError != nil) {
				t.Errorf("want error %v, got %v", tc.wantReDeclarationError, gotReDeclarationError)
			}

			if gotReDeclarationError != nil && tc.wantReDeclarationError != nil {
				if gotReDeclarationError.Error() != tc.wantReDeclarationError.Error() {
					t.Errorf("want error %v, got %v", tc.wantReDeclarationError, gotReDeclarationError)
				}
			}
		})
	}
}

func TestDeclarationExtractor_GetDeclarations(t *testing.T) {

	tests := []struct {
		scenario         string
		testDir          string
		wantDeclarations []string
	}{
		{
			scenario: "Has declarations",
			testDir:  "./test_files/GetDeclarations/HasDeclarations.cx",
			wantDeclarations: []string{
				"var number i32",
				`var string str = "Hello World"`,
				"Apple fruit = iota",
				"Orange",
				"Banana",
				"type fruit i64",
				"type Blender struct",
				"func (b *Blender) blend ()",
				"func main ()",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			srcBytes, err := os.ReadFile(tc.testDir)
			if err != nil {
				t.Fatal(err)
			}

			ReplaceCommentsWithWhitespaces := declarationextractor.ReplaceCommentsWithWhitespaces(srcBytes)
			ReplaceStringContentsWithWhitespaces, err := declarationextractor.ReplaceStringContentsWithWhitespaces(ReplaceCommentsWithWhitespaces)
			if err != nil {
				t.Fatal(filepath.Base(tc.testDir), err)
			}

			imports, err := declarationextractor.ImportsExtract(ReplaceCommentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			globals, err := declarationextractor.GlobalsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			enums, err := declarationextractor.EnumsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			typeDefinitions, err := declarationextractor.TypeDefinitionsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			structs, err := declarationextractor.StructsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			funcs, err := declarationextractor.FuncsExtract(ReplaceStringContentsWithWhitespaces, packageloader.SourceFileName(tc.testDir))
			if err != nil {
				t.Fatal(err)
			}

			if declarationextractor.ReDeclarationCheck(imports, globals, enums, typeDefinitions, structs, funcs) != nil {
				t.Fatal(err)
			}

			declarations := declarationextractor.DeclarationsGet(ReplaceCommentsWithWhitespaces, globals, enums, typeDefinitions, structs, funcs)

			for i := range declarations {
				if declarations[i] != tc.wantDeclarations[i] {
					t.Errorf("want declaration %v, got %v", tc.wantDeclarations[i], declarations[i])
				}
			}

		})
	}
}

func TestDeclarationExtractor_ExtractAllDeclarations(t *testing.T) {

	tests := []struct {
		scenario            string
		testDir             string
		wantImports         int
		wantGlobals         int
		wantEnums           int
		wantTypeDefinitions int
		wantStructs         int
		wantFuncs           int
		wantError           error
	}{
		{
			scenario:            "Single file",
			testDir:             "./test_files/ExtractAllDeclarations/SingleFile",
			wantGlobals:         2,
			wantEnums:           3,
			wantTypeDefinitions: 1,
			wantStructs:         1,
			wantFuncs:           2,
			wantError:           nil,
		},
		{
			scenario:            "Multiple files",
			testDir:             "./test_files/ExtractAllDeclarations/MultipleFiles",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           12,
			wantTypeDefinitions: 3,
			wantStructs:         3,
			wantFuncs:           5,
			wantError:           nil,
		},
		{
			scenario:            "Global Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/GlobalSyntaxError",
			wantImports:         2,
			wantGlobals:         0,
			wantEnums:           12,
			wantTypeDefinitions: 3,
			wantStructs:         3,
			wantFuncs:           5,
			wantError:           errors.New("main.cx:9: syntax error: global declaration"),
		},
		{
			scenario:            "Enum Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/EnumSyntaxError",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           0,
			wantTypeDefinitions: 3,
			wantStructs:         3,
			wantFuncs:           5,
			wantError:           errors.New("program.cx:27: syntax error: enum declaration"),
		},
		{
			scenario:            "Type Definition Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/TypeDefinitionSyntaxError",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           12,
			wantTypeDefinitions: 0,
			wantStructs:         3,
			wantFuncs:           5,
			wantError:           errors.New("program.cx:21: syntax error: type definition declaration"),
		},
		{
			scenario:            "Struct Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/StructSyntaxError",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           12,
			wantTypeDefinitions: 3,
			wantStructs:         0,
			wantFuncs:           5,
			wantError:           errors.New("helper.cx:20: syntax error: struct declaration"),
		},
		{
			scenario:            "Func Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/FuncSyntaxError",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           12,
			wantTypeDefinitions: 3,
			wantStructs:         3,
			wantFuncs:           2,
			wantError:           errors.New("helper.cx:34: syntax error: func declaration"),
		},
		{
			scenario:            "Redeclaration Error",
			testDir:             "./test_files/ExtractAllDeclarations/RedeclarationError",
			wantImports:         2,
			wantGlobals:         4,
			wantEnums:           12,
			wantTypeDefinitions: 3,
			wantStructs:         3,
			wantFuncs:           5,
			wantError:           errors.New("main.cx:13: redeclaration error: global: number"),
		},
		{
			scenario:            "String Syntax Error",
			testDir:             "./test_files/ExtractAllDeclarations/StringSyntaxError",
			wantImports:         2,
			wantGlobals:         3,
			wantEnums:           0,
			wantTypeDefinitions: 0,
			wantStructs:         3,
			wantFuncs:           4,
			wantError:           errors.New("program.cx:41: syntax error: quote not terminated"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {

			_, _, sourceCodes, perr := sourceargs.Parse([]string{tc.testDir}, true, hostpath.SourceFileNew)
			if perr != nil {
				t.Fatal(perr)
			}
			err := packageloader.CXProgramLoad("mypkg1", sourceCodes)
			if err != nil {
				t.Fatal(err)
			}

			files, err := packagefiles.ImportFilesGet("mypkg1")
			if err != nil {
				t.Fatal(err)
			}

			Imports, Globals, Enums, TypeDefinitions, Structs, Funcs, gotErr := declarationextractor.AllDeclarationsExtract(files)

			if len(Imports) == 0 && len(Globals) == 0 && len(Enums) == 0 && len(Structs) == 0 && len(Funcs) == 0 {
				t.Error("No Declarations found")
			}

			if len(Imports) != tc.wantImports {
				t.Errorf("want import %v, got %v", tc.wantImports, len(Imports))
			}

			if len(Globals) != tc.wantGlobals {
				t.Errorf("want global %v, got %v", tc.wantGlobals, len(Globals))
			}

			if len(Enums) != tc.wantEnums {
				t.Errorf("want enum %v, got %v", tc.wantEnums, len(Enums))
			}

			if len(TypeDefinitions) != tc.wantTypeDefinitions {
				t.Errorf("want type definition %v, got %v", tc.wantTypeDefinitions, len(TypeDefinitions))
			}

			if len(Structs) != tc.wantStructs {
				t.Errorf("want struct %v, got %v", tc.wantStructs, len(Structs))
			}

			if len(Funcs) != tc.wantFuncs {
				t.Errorf("want func %v, got %v", tc.wantFuncs, len(Funcs))
			}

			if (gotErr != nil && tc.wantError == nil) ||
				(gotErr == nil && tc.wantError != nil) {
				t.Errorf("want error %v, got %v", tc.wantError, gotErr)
			}

			if gotErr != nil && tc.wantError != nil {
				if gotErr.Error() != tc.wantError.Error() {
					t.Errorf("want error %v, got %v", tc.wantError, gotErr)
				}
			}
		})
	}
}

// Regex is slower because there’s a lot of conditionals and it’s a long pattern to match.
// Tokenizing is faster but isn’t as accurate.
func BenchmarkDeclarationExtractor_ExtractFuncs(b *testing.B) {
	benchmarks := []struct {
		scenario string
		testDir  string
	}{
		{scenario: "regular funcs", testDir: "./test_files/ExtractFuncs/HasFuncs.cx"},
	}

	for _, bm := range benchmarks {
		b.Run(bm.scenario, func(b *testing.B) {
			srcBytes, err := os.ReadFile(bm.testDir)
			if err != nil {
				b.Fatal(err)
			}
			for n := 0; n < b.N; n++ {
				declarationextractor.FuncsExtract(srcBytes, packageloader.SourceFileName(bm.testDir))
			}
		})
	}
}
