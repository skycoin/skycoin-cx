package cx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// workspaceSourcesWrite writes sources, by path, to a new workspace.
func workspaceSourcesWrite(t *testing.T, sources map[string]string) string {
	t.Helper()
	workspace := t.TempDir()
	for path, source := range sources {
		file := filepath.Join(workspace, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return workspace
}

// workspaceRunOutput runs cx in workspace on argument, a file or folder, and
// returns its exit code and output with spaces for line ends.
func workspaceRunOutput(t *testing.T, workspace string, argument string) (int, string) {
	t.Helper()
	executable, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	run := executionRecordProcess(t, executable, []string{"CX_TEST_RUN_MAIN=1"}, workspace, "", "--cxpath="+workspace, argument)
	return run.exitCode, strings.Join(strings.Fields(string(run.stdout)+string(run.stderr)), " ")
}

// The globals of a package see the consts and globals of the packages it
// imports, whatever the names of the packages, and whether cx is given the
// main file or the folder that holds every package (skycoin-cx#921).
func TestFunctionalGlobalPackageOrder(t *testing.T) {
	const top = `package TOP

import "MIDDLE"
import "BASE"

type Pair struct {
	Left i32
	Right BASE.Square
}

const Total = MIDDLE.Half + 1
var Sum i32 = MIDDLE.Half + BASE.Size
var Table []i32 = []i32{BASE.Size, MIDDLE.Half, Total}
var Grid [2]i32 = [2]i32{1, MIDDLE.Half}
var Both Pair = Pair{Left: MIDDLE.Half, Right: BASE.Default}
var Shape = BASE.Default
var Default = BASE.Moving
var Called i32 = MIDDLE.Read()
`
	const middle = `package MIDDLE

import "BASE"

const Half = BASE.Size * 2
var hidden i32 = BASE.Size + 100

func Read() (out i32) {
	global hidden, BASE.Moving
	out = hidden + BASE.Moving
}
`
	const base = `package BASE

type Square struct {
	Side i32
}

const Size = 21
var Moving = Size + 9
var Default Square = Square{Side: Size}
`
	const main = `package main

import "TOP"

func main() {
	global TOP.Sum, TOP.Table, TOP.Grid, TOP.Both, TOP.Shape, TOP.Default, TOP.Called
	i32.print(TOP.Total)
	i32.print(TOP.Sum)
	i32.print(TOP.Table[0])
	i32.print(TOP.Table[1])
	i32.print(TOP.Table[2])
	i32.print(TOP.Grid[1])
	i32.print(TOP.Both.Left)
	i32.print(TOP.Both.Right.Side)
	i32.print(TOP.Shape.Side)
	i32.print(TOP.Default)
	i32.print(TOP.Called)
}
`
	const want = "43 63 21 42 43 42 42 21 21 30 151"
	for _, names := range [][3]string{
		{"alpha", "later", "zebra"}, {"alpha", "zebra", "later"}, {"later", "alpha", "zebra"},
		{"later", "zebra", "alpha"}, {"zebra", "alpha", "later"}, {"zebra", "later", "alpha"},
	} {
		named := strings.NewReplacer("TOP", names[0], "MIDDLE", names[1], "BASE", names[2])
		workspace := workspaceSourcesWrite(t, map[string]string{
			"main.cx":                        named.Replace(main),
			"src/" + names[0] + "/source.cx": named.Replace(top),
			"src/" + names[1] + "/source.cx": named.Replace(middle),
			"src/" + names[2] + "/source.cx": named.Replace(base),
		})
		for _, argument := range []string{"main.cx", "."} {
			if exitCode, output := workspaceRunOutput(t, workspace, argument); exitCode != 0 || output != want {
				t.Errorf("%v cx %s: exit code %d output %q, want 0 %q", names, argument, exitCode, output, want)
			}
		}
	}
}

// The files of a package need not follow each other, packages of a folder
// may import each other, and a value that needs itself is an error, not 0.
func TestFunctionalGlobalPackageOrderFolder(t *testing.T) {
	const main = "package main\n\nimport \"alpha\"\n\nfunc main() {\n\tglobal alpha.First\n\ti32.print(alpha.First)\n}\n"
	cases := []struct {
		name     string
		sources  map[string]string
		exitCode int
		output   string
	}{
		{"split package", map[string]string{
			"main.cx":            "package main\n\nvar early i32 = late + 1\n\nfunc main() {\n\tglobal early\n\ti32.print(early)\n}\n",
			"src/alpha/alpha.cx": "package alpha\n\nconst Three = 3\n",
			"zebra.cx":           "package main\n\nimport \"alpha\"\n\nvar late i32 = alpha.Three\n",
		}, 0, "4"},
		{"import into scope", map[string]string{
			"main.cx":            main,
			"src/alpha/alpha.cx": "package alpha\n\nimport . \"zebra\"\n\nvar First = Second + Read()\n",
			"src/zebra/zebra.cx": "package zebra\n\nconst Size = 5 + 0\nvar Second = Size + 1\n\nfunc Read() (out i32) {\n\tglobal Second\n\tout = Second\n}\n",
		}, 0, "12"},
		{"packages that import each other", map[string]string{
			"main.cx":            main,
			"src/alpha/alpha.cx": "package alpha\n\nimport \"zebra\"\n\nvar First = zebra.Second\nvar Third i32 = 7\n",
			"src/zebra/zebra.cx": "package zebra\n\nimport \"alpha\"\n\nvar Second = Read() + 1\n\nfunc Read() (out i32) {\n\tglobal alpha.Third\n\tout = alpha.Third\n}\n",
		}, 0, "8"},
		{"cycle of typed globals", map[string]string{
			"main.cx":            main,
			"src/alpha/alpha.cx": "package alpha\n\nimport \"zebra\"\n\nvar First i32 = zebra.Second\n",
			"src/zebra/zebra.cx": "package zebra\n\nimport \"alpha\"\n\nvar Second i32 = alpha.First\n",
		}, 1, "error: src/alpha/alpha.cx:5:5 initialization cycle for 'First': First refers to zebra.Second, zebra.Second refers to First"},
		{"cycle of consts", map[string]string{
			"main.cx":            main,
			"src/alpha/alpha.cx": "package alpha\n\nimport \"zebra\"\n\nconst Limit = zebra.Limit + 1\nvar First i32 = Limit\n",
			"src/zebra/zebra.cx": "package zebra\n\nimport \"alpha\"\n\nconst Limit = alpha.Limit + 1\n",
		}, 1, "error: src/alpha/alpha.cx:5:7 initialization cycle for 'Limit': Limit refers to zebra.Limit, zebra.Limit refers to Limit"},
	}
	for _, c := range cases {
		workspace := workspaceSourcesWrite(t, c.sources)
		if exitCode, output := workspaceRunOutput(t, workspace, "."); exitCode != c.exitCode || !strings.HasSuffix(filepath.ToSlash(output), c.output) {
			t.Errorf("%s: exit code %d output %q, want %d %q", c.name, exitCode, output, c.exitCode, c.output)
		}
	}
}
