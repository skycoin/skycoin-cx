package packageloader_test

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-packagestore"
	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader"
)

func TestFile_Output_GetImportFiles(t *testing.T) {

	tests := []struct {
		scenario    string
		programName packagestore.BucketKeyText
		testDir     string
		files       []packageloader.File
	}{
		{
			scenario:    "Has Imports",
			programName: "tester",
			testDir:     "./test_files/test_valid_program",
			files: []packageloader.File{
				{
					FileName: "testimport.cx",
				},
				{
					FileName: "testfile.cx",
				},
				{
					FileName: "testfile.cx",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {

			_, _, sourceCodes, perr := sourceargs.Parse([]string{tc.testDir}, true, hostpath.SourceFileNew)
			if perr != nil {
				t.Fatal(perr)
			}
			err := packageloader.CXProgramLoad(tc.programName, sourceCodes)
			if err != nil {
				t.Fatal(err)
			}

			files, err := packageloader.ImportFilesGet(tc.programName)
			if err != nil {
				t.Fatal(err)
			}

			for _, wantFile := range tc.files {
				var match bool
				var wantFileName packageloader.SourceFileName = wantFile.FileName
				var gotFileName packageloader.SourceFileName
				for _, gotFile := range files {
					gotFileName = gotFile.FileName
					if gotFileName == wantFileName {
						match = true
						break
					}
				}

				if !match {
					t.Errorf("want file %s, got %s", wantFileName, gotFileName)
				}
			}

		})
	}
}
