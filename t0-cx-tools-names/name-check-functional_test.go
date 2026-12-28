package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureRepositoryWrite writes files, keyed by slash separated relative
// path, into a new repository directory and returns its path.
func fixtureRepositoryWrite(test *testing.T, files map[string]string) string {
	test.Helper()
	repositoryPath := filepath.Join(test.TempDir(), "fixture")
	for relativePath, content := range files {
		fullPath := filepath.Join(repositoryPath, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			test.Fatal(err)
		}
	}
	return repositoryPath
}

// namesCommandOutput runs the command as a user does and returns its exit
// code and its standard output with the repository path replaced by REPO.
func namesCommandOutput(test *testing.T, repositoryPath string, arguments ...string) (int, string) {
	test.Helper()
	var output, errorOutput bytes.Buffer
	exitCode := NamesCommandRun(append(arguments, repositoryPath), &output, &errorOutput)
	if errorOutput.Len() > 0 {
		test.Logf("standard error:\n%s", errorOutput.String())
	}
	return exitCode, strings.ReplaceAll(output.String(), filepath.ToSlash(repositoryPath), "REPO")
}

const fixtureCheckGo = `package demo

// Widget holds the names of rule R6 and the generic name of AGENTS.md.
type Widget struct {
	LabelString         string
	LabelText           string
	OwnerId             string
	OwnerIdentifier     string
	Timeout             int
	TimeoutMilliseconds int
	Size                int
	SizeBytes           int
	ElementNumber       int
	ElementCount        int
}

// Get says nothing about what it gets.
func Get() {}

// WidgetLabelStringFormat ends with its verb, so R6 does not apply to it.
func WidgetLabelStringFormat() {}
`

func TestFunctionalNamesCheckRepresentationAndGenericName(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{"t0-cx-tools-demo/demo.go": fixtureCheckGo})
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	if err := os.WriteFile(allowlistPath, []byte("# empty\n"), 0o600); err != nil {
		test.Fatal(err)
	}
	exitCode, output := namesCommandOutput(test, repositoryPath, "-check", allowlistPath)
	want := `name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|ElementNumber  (representation number, R6 takes Count or Index)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|LabelString  (representation string, R6 takes Text)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|OwnerId  (representation id, R6 takes Identifier)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|Size  (representation size, R6 takes Count or Bytes)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|field|Widget|Timeout  (representation timeout, R6 takes a unit, Seconds or Milliseconds)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-tools-demo/demo.go|function||Get  (generic name Get)
0 allowlisted names
`
	if exitCode != 1 || output != want {
		test.Errorf("exit code %d, output\n%s\nwant exit code 1, output\n%s", exitCode, output, want)
	}
}

const fixtureReferencesGo = `package demo

// Widget is counted.
type Widget struct{ Count int }

// WidgetCount returns the Count of a widget.
func WidgetCount(widget Widget) int {
	label := "Count"
	_ = label
	return widget.Count
}

var widgetDefault = Widget{Count: 1}
`

const fixtureReferencesCX = `package demo

type Gauge struct {
	Count i32
}

func (gauge Gauge) GaugeRead() (reading i32) {
	reading = gauge.Count
}
`

func TestFunctionalNamesReferences(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{
		"t0-cx-tools-demo/demo.go": fixtureReferencesGo,
		"t0-demo-cx/demo.cx":       fixtureReferencesCX,
	})
	exitCode, output := namesCommandOutput(test, repositoryPath, "-references", "Count,WidgetCount")
	want := `Count: 2 definitions, 3 uses
REPO/t0-cx-tools-demo/demo.go:4:21 definition field of Widget
REPO/t0-cx-tools-demo/demo.go:10:16 use in WidgetCount
REPO/t0-cx-tools-demo/demo.go:13:28 use at package level
REPO/t0-demo-cx/demo.cx:4:2 definition field of Gauge
REPO/t0-demo-cx/demo.cx:8:18 use in Gauge.GaugeRead

WidgetCount: 1 definitions, 0 uses
REPO/t0-cx-tools-demo/demo.go:7:6 definition function
`
	if exitCode != 0 || output != want {
		test.Errorf("exit code %d, output\n%s\nwant exit code 0, output\n%s", exitCode, output, want)
	}

	findingsPath := filepath.Join(test.TempDir(), "findings.txt")
	findings := "name breaks the Naming section of AGENTS.md, rename it: t0-demo-cx/demo.cx|method|Gauge|GaugeRead  (example)\n1 allowlisted names\n"
	if err := os.WriteFile(findingsPath, []byte(findings), 0o600); err != nil {
		test.Fatal(err)
	}
	exitCode, output = namesCommandOutput(test, repositoryPath, "-references-file", findingsPath, "-format", "csv")
	want = "repository,language,file,line,column,name,role,kind,parent,enclosing,test_file\r\n" +
		"fixture,cx,t0-demo-cx/demo.cx,7,20,GaugeRead,definition,method,Gauge,,no\r\n"
	if exitCode != 0 || output != want {
		test.Errorf("exit code %d, output\n%q\nwant exit code 0, output\n%q", exitCode, output, want)
	}
}

// fixtureFindingFiles hold a name for each finding of the -check mode and
// names it accepts, keyed by relative path.
var fixtureFindingFiles = map[string]string{
	"t0-demo-cx/demo.cx": `package demo

func main() {
	var data i32
	data = 1
}
`,
	"t11-cx-command-cx/program-run.go": `package main

func main() {}
`,
	"t1-cx-runtime-gc/gc.go": `package gc

// GCState repeats the package name.
type GCState struct{}
`,
	"t2-cx-core-stringpool/pool.go": `package pool

// Pool holds strings.
type Pool struct{}
`,
	"t3-ast/node.go": `package ast

// Node is a node.
type Node struct{}
`,
	"t3-cx-core-ast/ast.go": `package ast

// CXProgram holds a program.
type CXProgram struct{ b int }

// Lexer reads tokens.
type Lexer struct{}

// Error is the method of the error interface.
func (lexer Lexer) Error() string { return "" }

// WriteString is the method of io.StringWriter.
func (lexer Lexer) WriteString(text string) (int, error) { return len(text), nil }

// AstToken is a method, so it may start with the package name.
func (lexer Lexer) AstToken() {}

var _leading = 1

// GetCXAtomicOp leads with its verb.
func (program *CXProgram) GetCXAtomicOp() {}

// CXAtomicOpGet ends with its verb.
func (program *CXProgram) CXAtomicOpGet() {}

// OBJECT_HEADER_SIZE has underscores.
const OBJECT_HEADER_SIZE = 8

// CONST_GL_INFO_LOG has underscores.
const CONST_GL_INFO_LOG = 1

func exprLine() {}

// IsTypeStruct has an is prefix.
func IsTypeStruct() {}

// IsOpen is allowlisted.
func IsOpen() {}

// SymbolTable is a whole name.
func SymbolTable() {}

// HTTPServerID splits acronyms.
func HTTPServerID() {}

// Set_i8 has an underscore.
func Set_i8() {}

// Run declares locals.
func Run(prgrm int) {
	outputSliceData := 1
	b := 2
	replyMessage := 3
	value := 4
	valueStr := 5
	ConstantValue := 6
	FunctionResult := 7
	ObjectDef := 8
	fieldName := 9
	index := 10
	nameText := 11
	tool := 12
	Result := 13
	hasSlash := 14
	isThereDeclPointer := 15
	island := 16
	Hash := 17
	metadata := 18
	netUDPOpen := 19
	ImageDataStart := 20
	utf8Data := 21
	has := 22
	_, _ = utf8Data, has
	_, _, _, _, _, _, _, _, _, _ = outputSliceData, b, replyMessage, value, valueStr, ConstantValue, FunctionResult, ObjectDef, fieldName, index
	_, _, _, _, _, _, _, _, _, _ = nameText, tool, Result, hasSlash, isThereDeclPointer, island, Hash, metadata, netUDPOpen, ImageDataStart
}
`,
	"t3-cx-core-ast/ast_test.go": `package ast

import "testing"

func TestFunctionalRun(t *testing.T) {
	tmp := 1
	_ = tmp
}
`,
	"t4-cx-misc-thing/thing.go": `package thing

// Thing is vague.
type Thing struct{}
`,
	"t9-cx-compiler-astapi/argument-add_test.go": `package astapi_test

import "testing"

func TestFunctionalArguments(t *testing.T) {}
`,
}

func TestFunctionalNamesCheckFindings(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, fixtureFindingFiles)
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	allowlist := "t3-cx-core-ast/ast.go|function||IsOpen\nt3-cx-core-ast/ast.go|function||isGone\n"
	if err := os.WriteFile(allowlistPath, []byte(allowlist), 0o600); err != nil {
		test.Fatal(err)
	}
	exitCode, output := namesCommandOutput(test, repositoryPath, "-check", allowlistPath)
	output = strings.ReplaceAll(output, allowlistPath, "ALLOWLIST")
	want := `name breaks the Naming section of AGENTS.md, rename it: t1-cx-runtime-gc/gc.go|struct||GCState  (repeats the package name)
name breaks the Naming section of AGENTS.md, rename it: t2-cx-core-stringpool|directory||t2-cx-core-stringpool  (package clause is not the directory subject stringpool)
name breaks the Naming section of AGENTS.md, rename it: t3-ast|directory||t3-ast  (directory not t<N>-cx-<layer>-<subject>)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|constant||CONST_GL_INFO_LOG  (vague word info)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|constant||OBJECT_HEADER_SIZE  (underscore, not Java type name style)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|field|CXProgram|b  (single letter)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|function||IsTypeStruct  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|function||Set_i8  (underscore, not Java type name style)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|function||exprLine  (abbreviation expr)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|ImageDataStart  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|Result  (unqualified result)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|hasSlash  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|isThereDeclPointer  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|nameText  (unqualified name)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|outputSliceData  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|replyMessage  (vague word message)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|tool  (unqualified tool)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|utf8Data  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|value  (unqualified value)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|local_variable|Run|valueStr  (unqualified value)
name breaks the Naming section of AGENTS.md, rename it: t3-cx-core-ast/ast.go|method|CXProgram|GetCXAtomicOp  (verb first, the subject leads)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing/thing.go|struct||Thing  (vague word thing)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing|directory||t4-cx-misc-thing  (directory not t<N>-cx-<layer>-<subject>)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing|package||thing  (vague word thing)
fixed, remove from ALLOWLIST: t3-cx-core-ast/ast.go|function||isGone
2 allowlisted names
`
	if exitCode != 1 || output != want {
		test.Errorf("exit code %d, output\n%s\nwant exit code 1, output\n%s", exitCode, output, want)
	}
}

// fixtureRowFiles declare a name of each kind the CSV rows list, in Go and in
// CX, and a file name the CSV quotes.
var fixtureRowFiles = map[string]string{
	"t0-cx-tools-demo/demo,shape.go": `package demo

import alias "strings"

type Color int

const (
	ColorRed Color = iota
	ColorBlue
)

type Shape interface{ Area() float64 }

type Box struct {
	Shape
	Width  float64
	render func()
}

var handler = func(input int) { doubled := input * 2; _ = doubled }

func (b Box) Area() (area float64) {
outer:
	for index, value := range []int{1} {
		if index > 0 {
			break outer
		}
		_, _ = index, value
	}
	return b.Width
}
`,
	"t0-demo-cx/demo.cx": `package demo

import "os"

type Point struct {
	x, y i32
	label str
}

var origin Point
const Limit i32 = 3

func (p *Point) Move(dx i32, dy i32) (moved Point) {
	total := 0
	for i := 0; i < 3; i++ {
		total = total + i
	}
	q := Point{x: 1,
		y: 2}
	again:
	var callback func(i32)
	run := func(step i32) { }
}

func Sum(a, b i32) i32 { var s i32; return a + b }
`,
}

func TestFunctionalNamesRowsCSV(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, fixtureRowFiles)
	exitCode, output := namesCommandOutput(test, repositoryPath)
	want := strings.ReplaceAll(`repository,language,module_or_package,file,line,column,name,kind,parent,exported,test_file
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",1,9,demo,package,,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",3,8,alias,import_alias,,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",3,14,strings,import,,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",5,6,Color,enum,,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",8,2,ColorRed,enum_value,,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",9,2,ColorBlue,enum_value,,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",12,6,Shape,interface,,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",12,23,Area,interface_method,Shape,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",14,6,Box,struct,,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",15,2,Shape,embedded_field,Box,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",16,2,Width,field,Box,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",17,2,render,function_field,Box,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",20,5,handler,function_variable,,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",20,20,input,parameter,handler,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",20,33,doubled,local_variable,handler,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",22,7,b,receiver,Box.Area,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",22,14,Area,method,Box,yes,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",22,22,area,result,Box.Area,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",23,1,outer,label,Box.Area,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",24,6,index,loop_variable,Box.Area,no,no
fixture,go,demo,"t0-cx-tools-demo/demo,shape.go",24,13,value,loop_variable,Box.Area,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,1,9,demo,package,,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,3,8,os,import,,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,5,6,Point,struct,,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,6,2,x,field,Point,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,6,5,y,field,Point,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,7,2,label,field,Point,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,10,5,origin,global_variable,,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,11,7,Limit,constant,,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,13,7,p,receiver,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,13,17,Move,method,Point,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,13,22,dx,parameter,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,13,30,dy,parameter,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,13,39,moved,result,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,14,2,total,local_variable,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,15,6,i,loop_variable,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,18,2,q,local_variable,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,20,2,again,label,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,21,6,callback,function_variable,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,22,2,run,function_variable,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,22,14,step,parameter,Point.Move,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,25,6,Sum,function,,yes,no
fixture,cx,demo,t0-demo-cx/demo.cx,25,10,a,parameter,Sum,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,25,13,b,parameter,Sum,no,no
fixture,cx,demo,t0-demo-cx/demo.cx,25,30,s,local_variable,Sum,no,no
`, "\n", "\r\n")
	if exitCode != 0 || output != want {
		test.Errorf("exit code %d, output\n%q\nwant exit code 0, output\n%q", exitCode, output, want)
	}
}
