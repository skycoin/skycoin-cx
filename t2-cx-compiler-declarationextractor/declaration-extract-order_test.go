package declarationextractor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-compiler-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-compiler-declarationextractor"
)

func TestFunctionalDeclarationsKeepTheOrderOfTheFiles(t *testing.T) {
	var files []*packageloader.File
	for index := range 20 {
		files = append(files, &packageloader.File{
			FileName: packageloader.SourceFileName(fmt.Sprintf("file%d.cx", index)),
			Content:  fmt.Appendf(nil, "package main\n\nvar global%d i32\n", index),
		})
	}
	_, globals, _, _, _, _, err := declarationextractor.AllDeclarationsExtract(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(globals) != len(files) {
		t.Fatalf("%d globals, want %d", len(globals), len(files))
	}
	for index, global := range globals {
		if want := fmt.Sprintf("global%d", index); global.GlobalVariableName != want {
			t.Errorf("global %d is %s, want %s", index, global.GlobalVariableName, want)
		}
	}

	files[3].Content = []byte("package main\n\nvar text str = \"open\n")
	files[7].Content = files[3].Content
	if _, _, _, _, _, _, err := declarationextractor.AllDeclarationsExtract(files); err == nil || !strings.HasPrefix(err.Error(), "file3.cx") {
		t.Errorf("error %v, want the error of file3.cx", err)
	}
}
