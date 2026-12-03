package main

import (
	"strings"
	"testing"
)

// textJoin joins texts of a defined string type with separator.
func textJoin[Text ~string](texts []Text, separator string) string {
	parts := make([]string, len(texts))
	for index, text := range texts {
		parts[index] = string(text)
	}
	return strings.Join(parts, separator)
}

func TestNameWords(test *testing.T) {
	cases := map[NameDeclaredIdentifier]string{
		"CXFunctionMng":      "cx function mng",
		"outputSliceData":    "output slice data",
		"Set_i8":             "set i8",
		"HTTPServerID":       "http server id",
		"isThereDeclPointer": "is there decl pointer",
		"CONST_GL_INFO_LOG":  "const gl info log",
		"CxHashOfBytes":      "cx hash of bytes",
		"netUDPOpen":         "net udp open",
		"ImageDataStart":     "image data start",
		"Is":                 "is",
	}
	for name, want := range cases {
		if got := textJoin(NameWords(name), " "); got != want {
			test.Errorf("NameWords(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNameFinding(test *testing.T) {
	cases := map[NameDeclaredIdentifier]NameFindingText{
		"outputSliceData": "vague word data",
		"IsTypeStruct":    "is/has prefix",
		"hasSlash":        "is/has prefix",
		"Is":              "",
		"island":          "",
		"Hash":            "",
		"metadata":        "",
		"SymbolTable":     "",
	}
	for name, want := range cases {
		if got := NameFinding(NameRow{DeclaredName: name}); got != want {
			test.Errorf("NameFinding(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNameCheckCompare(test *testing.T) {
	rows := []NameRow{
		{Language: "go", File: "a/a.go", Kind: "local_variable", Parent: "Run", DeclaredName: "data"},
		{Language: "go", File: "a/a.go", Kind: "function", DeclaredName: "IsOpen"},
		{Language: "go", File: "a/a_test.go", Kind: "local_variable", Parent: "TestRun", DeclaredName: "tmp", TestFile: true},
		{Language: "cx", File: "a/a.cx", Kind: "local_variable", Parent: "main", DeclaredName: "data"},
	}
	allowed := map[NameCheckKeyText]bool{"a/a.go|function||IsOpen": true, "a/a.go|function||isGone": true}
	added, fixed := NameCheckCompare(NameCheckFindings(rows), allowed)
	if textJoin(added, ";") != "a/a.go|local_variable|Run|data  (vague word data)" {
		test.Errorf("added = %q", added)
	}
	if textJoin(fixed, ";") != "a/a.go|function||isGone" {
		test.Errorf("fixed = %q", fixed)
	}
}

func TestNameFindingPackageLevel(test *testing.T) {
	cases := []struct {
		row  NameRow
		want NameFindingText
	}{
		{NameRow{Package: "gc", Kind: "struct", DeclaredName: "GCState", Exported: true}, "repeats the package name"},
		{NameRow{Package: "ast", Kind: "method", Parent: "CXProgram", DeclaredName: "GetCXAtomicOp", Exported: true}, "verb first, the subject leads"},
		{NameRow{Package: "ast", Kind: "method", Parent: "CXProgram", DeclaredName: "CXAtomicOpGet", Exported: true}, ""},
		{NameRow{Package: "ast", Kind: "method", Parent: "Lexer", DeclaredName: "Error", Exported: true}, ""},
		{NameRow{Package: "types", Kind: "constant", DeclaredName: "OBJECT_HEADER_SIZE", Exported: true}, "underscore, not Java type name style"},
		{NameRow{Package: "ast", Kind: "field", Parent: "Lexer", DeclaredName: "b"}, "single letter"},
		{NameRow{Package: "ast", Kind: "local_variable", Parent: "Run", DeclaredName: "b"}, ""},
		{NameRow{Package: "ast", Kind: "function", DeclaredName: "exprLine"}, "abbreviation expr"},
		{NameRow{Package: "ast", Kind: "parameter", Parent: "Run", DeclaredName: "prgrm"}, ""},
	}
	for _, c := range cases {
		if got := NameFinding(c.row); got != c.want {
			test.Errorf("NameFinding(%+v) = %q, want %q", c.row, got, c.want)
		}
	}
}

func TestNameCheckDirectoryFinding(test *testing.T) {
	cases := []struct {
		directory   NameDirectoryName
		packageName NamePackageName
		want        NameFindingText
	}{
		{"t3-cx-runtime-vm", "vm", ""},
		{"t11-cx-command-cx", "main", ""},
		{"t3-ast", "ast", "directory not t<N>-cx-<layer>-<subject>"},
		{"t2-cx-core-stringpool", "pool", "package clause is not the directory subject stringpool"},
		{"t4-cx-misc-thing", "thing", "directory not t<N>-cx-<layer>-<subject>"},
	}
	for _, c := range cases {
		if got := NameCheckDirectoryFinding(c.directory, c.packageName); got != c.want {
			test.Errorf("NameCheckDirectoryFinding(%q, %q) = %q, want %q", c.directory, c.packageName, got, c.want)
		}
	}
}

// A directory whose first file is an external test, package x_test, is
// checked by the package x.
func TestNameCheckFindingsExternalTest(test *testing.T) {
	rows := []NameRow{{Language: "go", File: "t9-cx-core-astapi/arguments_test.go", Kind: "package", DeclaredName: "astapi_test", TestFile: true}}
	if findings := NameCheckFindings(rows); len(findings) != 0 {
		test.Errorf("findings = %v, want none", findings)
	}
}

func TestNameCheckUnqualifiedWord(test *testing.T) {
	cases := map[NameDeclaredIdentifier]NameWordText{
		"value":          "value",
		"valueStr":       "value",
		"Result":         "result",
		"nameText":       "name",
		"tool":           "tool",
		"ConstantValue":  "",
		"FunctionResult": "",
		"ObjectDef":      "",
		"fieldName":      "",
		"index":          "",
	}
	for name, want := range cases {
		if got := NameCheckUnqualifiedWord(NameWords(name)); got != want {
			test.Errorf("NameCheckUnqualifiedWord(%q) = %q, want %q", name, got, want)
		}
	}
	if got := NameFinding(NameRow{DeclaredName: "replyMessage", Kind: "local_variable"}); got != "vague word message" {
		test.Errorf("replyMessage: %q", got)
	}
}
