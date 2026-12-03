package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t0-cx-tools-testrunner"
)

// cxSourceText is CX source that a test program is built from.
type cxSourceText string

// compoundType is a type made of pointers, slices, arrays and structs, a
// body that sets the result r of a function to a value of it, a statement
// that prints the value v, and the line the statement prints.
type compoundType struct {
	compoundTypeName          valuetypes.CXTypeName
	compoundTypeValueBody     cxSourceText
	compoundTypeShowStatement cxSourceText
	compoundTypeWantLine      testrunner.OutputMatchText
}

var compoundTypes = []compoundType{
	{"i32", "r = 7", `printf("%d\n", v)`, "7"},
	{"str", `r = "s"`, `printf("%s\n", v)`, "s"},
	{"*i32", "r = &ti", `printf("%d\n", *v)`, "7"},
	{"*str", "r = &ts", `printf("%s\n", *v)`, "s"},
	{"**i32", "r = &tpi", `printf("%d\n", **v)`, "7"},
	{"[]i32", "r = append(r, 7)", `printf("%d %d\n", len(v), v[0])`, "1 7"},
	{"[]str", `r = append(r, "s")`, `printf("%s\n", v[0])`, "s"},
	{"[]*i32", "r = append(r, &ti)", `printf("%d\n", *v[0])`, "7"},
	{"[2]i32", "r[1] = 7", `printf("%d %d\n", v[0], v[1])`, "0 7"},
	{"[2]*i32", "r[0] = &ti\n\tr[1] = &ti", `printf("%d\n", *v[1])`, "7"},
	{"*[]i32", "r = &tsl", `printf("%d\n", (*v)[0])`, "7"},
	{"*[]str", "r = &tssl", `printf("%s\n", (*v)[0])`, "s"},
	{"*[2]i32", "r = &ta", `printf("%d\n", (*v)[1])`, "7"},
	{"[2][]i32", "r[1] = append(r[1], 7)", `printf("%d\n", v[1][0])`, "7"},
	{"[][2]i32", "var e [2]i32\n\te[1] = 7\n\tr = append(r, e)", `printf("%d\n", v[0][1])`, "7"},
	{"[][]i32", "r = append(r, []i32{7})", `printf("%d\n", v[0][0])`, "7"},
	{"[2][3]i32", "r[1][2] = 7", `printf("%d\n", v[1][2])`, "7"},
	{"[2][]*i32", "r[1] = append(r[1], &ti)", `printf("%d\n", *v[1][0])`, "7"},
	{"Point", "r.x = 7", `printf("%d\n", v.x)`, "7"},
	{"*Point", "r = &tp", `printf("%d\n", v.x)`, "7"},
	{"[]Point", "r = append(r, tp)", `printf("%d\n", v[0].x)`, "7"},
	{"[]*Point", "r = append(r, &tp)", `printf("%d\n", v[0].x)`, "7"},
	{"[2]Point", "r[1].x = 7", `printf("%d\n", v[1].x)`, "7"},
	{"[2]*Point", "r[0] = &tp\n\tr[1] = &tp", `printf("%d\n", v[1].x)`, "7"},
	{"*[]Point", "r = &tps", `printf("%d\n", (*v)[0].x)`, "7"},
	{"*[2]Point", "r = &tpa", `printf("%d\n", (*v)[1].x)`, "7"},
	{"**Point", "r = &tpp", `printf("%d\n", (**v).x)`, "7"},
	{"[2]*[2]i32", "r[1] = &ta", `printf("%d\n", (*v[1])[1])`, "7"},
	{"[]*[2]i32", "r = append(r, &ta)", `printf("%d\n", (*v[0])[1])`, "7"},
	{"[2]*[]i32", "r[1] = &tsl", `printf("%d\n", (*v[1])[0])`, "7"},
	{"[]*[]i32", "r = append(r, &tsl)", `printf("%d\n", (*v[0])[0])`, "7"},
	{"*[]*i32", "if len(tspi) == 0 {\n\t\ttspi = append(tspi, &ti)\n\t}\n\tr = &tspi", `printf("%d\n", *(*v)[0])`, "7"},
	{"[][]Point", "r = append(r, tps)", `printf("%d\n", v[0][0].x)`, "7"},
	{"[2][]Point", "r[1] = tps", `printf("%d\n", v[1][0].x)`, "7"},
	{"*[2][]i32", "tas[1] = tsl\n\tr = &tas", `printf("%d\n", (*v)[1][0])`, "7"},
	{"[]str", `r = append(r, "s")`, `printf("%s\n", v[0])`, "s"},
	{"[][2][]i32", "var e [2][]i32\n\te[1] = append(e[1], 7)\n\tr = append(r, e)", `printf("%d\n", v[0][1][0])`, "7"},
	{"[2][][2]i32", "var e [2]i32\n\te[1] = 7\n\tr[1] = append(r[1], e)", `printf("%d\n", v[1][0][1])`, "7"},
	{"[][][2]i32", "var e [][2]i32\n\tvar f [2]i32\n\tf[1] = 7\n\te = append(e, f)\n\tr = append(r, e)", `printf("%d\n", v[0][0][1])`, "7"},
	{"[2][2][]i32", "r[1][0] = append(r[1][0], 7)", `printf("%d\n", v[1][0][0])`, "7"},
	{"[][2][2]i32", "var e [2][2]i32\n\te[1][0] = 7\n\tr = append(r, e)", `printf("%d\n", v[0][1][0])`, "7"},
	{"[2][][]i32", "r[1] = append(r[1], tsl)", `printf("%d\n", v[1][0][0])`, "7"},
	{"[2][2][2]i32", "r[1][0][1] = 7", `printf("%d\n", v[1][0][1])`, "7"},
	{"[][]*[]i32", "var e []*[]i32\n\te = append(e, &tsl)\n\tr = append(r, e)", `printf("%d\n", (*v[0][0])[0])`, "7"},
}

// compoundProgram is a program that passes, returns, declares, assigns,
// stores and prints values of typ.
// compoundGlobals are the globals of compoundProgram that a value or show
// statement may use, which its function declares (#486).
var compoundGlobals = []cxSourceText{"ti", "ts", "tsl", "tssl", "ta", "tp", "tps", "tpa", "tpi", "tpp", "tspi", "tas"}

// compoundGlobalStatement is the global statement of a function whose body
// is body, empty when the body uses no global.
func compoundGlobalStatement(body cxSourceText) cxSourceText {
	statement := cxSourceText("")
	for _, globalName := range compoundGlobals {
		if !regexp.MustCompile(`\b` + string(globalName) + `\b`).MatchString(string(body)) {
			continue
		}
		if statement == "" {
			statement = "\tglobal " + globalName
		} else {
			statement += ", " + globalName
		}
	}
	if statement == "" {
		return ""
	}
	return statement + "\n"
}

func compoundProgram(typ compoundType, cases []cxSourceText) cxSourceText {
	var body strings.Builder
	for index, statements := range cases {
		if index > 0 {
			body.WriteString("\n")
		}
		body.WriteString(string(statements))
	}
	return cxSourceText(strings.NewReplacer("TYPE", string(typ.compoundTypeName), "VALUE_GLOBALS", string(compoundGlobalStatement(typ.compoundTypeValueBody)), "VALUE", string(typ.compoundTypeValueBody), "SHOW_GLOBALS", string(compoundGlobalStatement(typ.compoundTypeShowStatement)), "SHOW", string(typ.compoundTypeShowStatement)).Replace(`package main

type Point struct {
	x i32
	y i32
}

type Holder struct {
	f TYPE
}

var ti i32 = 7
var ts str = "s"
var tsl []i32 = []i32{7}
var tssl []str = []str{"s"}
var ta [2]i32 = [2]i32{0, 7}
var tp Point = Point{x: 7}
var tps []Point = []Point{Point{x: 7}}
var tpa [2]Point = [2]Point{Point{x: 1}, Point{x: 7}}
var tpi *i32 = &ti
var tpp *Point = &tp
var tspi []*i32
var tas [2][]i32

func value() (r TYPE) {
VALUE_GLOBALS	VALUE
	return r
}

func identity(p TYPE) (r TYPE) {
	r = p
	return r
}

func show(v TYPE) {
SHOW_GLOBALS	SHOW
}

var globalPlain TYPE
var globalTyped TYPE = value()
var globalInferred = value()
var globalCopy = globalTyped

func main() {
	global globalPlain, globalTyped, globalInferred, globalCopy
` + body.String() + `}
`))
}

var compoundCases = []cxSourceText{
	"\tshow(value())\n",
	"\tvar typed TYPE = value()\n\tshow(typed)\n",
	"\tshort := value()\n\tshow(short)\n",
	"\tvar inferred = value()\n\tshow(inferred)\n",
	"\tvar assigned TYPE\n\tassigned = identity(value())\n\tshow(assigned)\n",
	"\tvar declared TYPE = value()\n\tvar fromVar = declared\n\tshow(fromVar)\n",
	"\tvar source TYPE = value()\n\tcopied := source\n\tshow(copied)\n",
	"\tglobalPlain = value()\n\tshow(globalPlain)\n",
	"\tshow(globalTyped)\n",
	"\tshow(globalInferred)\n",
	"\tshow(globalCopy)\n",
	"\tvar h Holder\n\th.f = value()\n\tshow(h.f)\n",
	"\tvar elements [2]TYPE\n\telements[1] = value()\n\tshow(elements[1])\n",
	"\tvar items []TYPE\n\titems = append(items, value())\n\tshow(items[0])\n",
}

// runCompoundTypeTests runs the program of each compound type on the loop
// cx picks and on the old loop.
func runCompoundTypeTests(t *testrunner.TestRunner, workingDir testrunner.DirectoryPathText) {
	dir, err := os.MkdirTemp(string(workingDir), "compound-types-")
	if err != nil {
		fmt.Printf("compound types: %v\n", err)
		t.TestCount++
		return
	}
	defer os.RemoveAll(dir)

	for index, typ := range compoundTypes {
		programFileName := fmt.Sprintf("compound-%02d.cx", index)
		if err := os.WriteFile(filepath.Join(dir, programFileName), []byte(compoundProgram(typ, compoundCases)), 0o644); err != nil {
			fmt.Printf("compound types: %v\n", err)
			t.TestCount++
			continue
		}
		want := testrunner.OutputMatchText(strings.Repeat(string(typ.compoundTypeWantLine)+"\n", len(compoundCases)))
		path := testrunner.CommandLineText(filepath.Base(dir) + "/" + programFileName)
		for _, executor := range []testrunner.CommandLineText{"auto", "old"} {
			t.RunWant("--executor="+executor+" "+path, valuetypes.CXSuccess, testrunner.TestDescriptionText(fmt.Sprintf("values of %s as parameters, results, locals, globals, fields and elements, on %s", typ.compoundTypeName, executor)), want)
		}
	}
}
