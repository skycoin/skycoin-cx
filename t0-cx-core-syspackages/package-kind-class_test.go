package syspackages

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// packageKindHostImports are the Go standard packages that reach host state.
// A utility package imports none of them unless packagekind-allowlist.txt
// names the pair with its reason.
var packageKindHostImports = []string{"crypto/rand", "math/rand", "math/rand/v2", "net", "os", "os/exec", "os/signal", "os/user", "syscall", "syscall/js", "time"}

func TestFunctionalPackageClassTableCoversDefaultPackages(t *testing.T) {
	var names []PackageName
	for _, class := range PackageClassTable {
		names = append(names, class.PackageClassName)
		if class.PackageClassKind == PackageKindNone {
			t.Errorf("%s has no kind", class.PackageClassName)
		}
		if class.PackageClassKind == PackageKindUtility && len(class.PackageClassCommandGroups) > 0 {
			t.Errorf("utility %s maps to host command groups %v", class.PackageClassName, class.PackageClassCommandGroups)
		}
	}
	if !slices.IsSorted(names) {
		t.Errorf("PackageClassTable is not in name order: %v", names)
	}
	want := slices.Sorted(slices.Values(DefaultPackages))
	if !slices.Equal(names, want) {
		t.Errorf("PackageClassTable names %v, DefaultPackages %v", names, want)
	}
	for _, gui := range GuiPackages {
		if PackageKindOf(gui) != PackageKindSystem {
			t.Errorf("GUI package %s is not a system package", gui)
		}
	}
	if PackageKindOf("nosuch") != PackageKindNone {
		t.Error("PackageKindOf(nosuch) is not PackageKindNone")
	}
}

// packageKindOfGoPackages maps each Go package of PackageClassTable to its
// kind, and fails t when one is listed under both kinds.
func packageKindOfGoPackages(t *testing.T) map[PackageModuleDirectoryName]PackageKind {
	kinds := map[PackageModuleDirectoryName]PackageKind{PackageHostCommandLayer: PackageKindSystem}
	for _, class := range PackageClassTable {
		for _, dir := range class.PackageClassGoPackages {
			if kind, found := kinds[dir]; found && kind != class.PackageClassKind {
				t.Errorf("%s implements both a system and a utility package", dir)
			}
			kinds[dir] = class.PackageClassKind
		}
	}
	return kinds
}

// packageKindImports returns the imports of every Go file of the module
// directory dir except tests, under every build tag.
func packageKindImports(t *testing.T, dir string) []string {
	files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: no Go files: %v", dir, err)
	}
	var imports []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			imports = append(imports, path)
		}
	}
	slices.Sort(imports)
	return slices.Compact(imports)
}

// packageKindAllowlist reads the "directory import reason" lines of
// packagekind-allowlist.txt.
func packageKindAllowlist(t *testing.T) map[string]bool {
	allowlist, err := os.ReadFile("../packagekind-allowlist.txt")
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{}
	for _, line := range strings.Split(string(allowlist), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) < 3 {
			t.Errorf("packagekind-allowlist.txt entry without a reason: %q", line)
			continue
		}
		allowed[fields[0]+" "+fields[1]] = true
	}
	return allowed
}

// TestFunctionalPackageKindUtilityImports fails when a Go package of a utility package
// imports a system package, the host command layer or a host standard
// package, directly or through other library packages. Core packages such as
// t3-cx-core-ast hold the program state and are not followed.
func TestFunctionalPackageKindUtilityImports(t *testing.T) {
	module, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	modulePath := strings.Fields(strings.SplitN(string(module), "\n", 2)[0])[1] + "/"
	kinds := packageKindOfGoPackages(t)
	allowed := packageKindAllowlist(t)
	used := map[string]bool{}
	for _, class := range PackageClassTable {
		if class.PackageClassKind != PackageKindUtility {
			continue
		}
		queue := slices.Clone(class.PackageClassGoPackages)
		seen := map[PackageModuleDirectoryName]bool{}
		for len(queue) > 0 {
			dir := queue[0]
			queue = queue[1:]
			if seen[dir] {
				continue
			}
			seen[dir] = true
			for _, path := range packageKindImports(t, string(dir)) {
				if slices.Contains(packageKindHostImports, path) {
					if !allowed[string(dir)+" "+path] {
						t.Errorf("utility package %s: %s imports the host package %s", class.PackageClassName, dir, path)
					}
					used[string(dir)+" "+path] = true
					continue
				}
				imported, found := strings.CutPrefix(path, modulePath)
				if !found {
					continue
				}
				switch kinds[PackageModuleDirectoryName(imported)] {
				case PackageKindSystem:
					t.Errorf("utility package %s: %s imports %s of a system package", class.PackageClassName, dir, imported)
				case PackageKindUtility:
					queue = append(queue, PackageModuleDirectoryName(imported))
				}
			}
		}
	}
	for entry := range allowed {
		if !used[entry] {
			t.Errorf("packagekind-allowlist.txt entry no longer needed, remove it: %s", entry)
		}
	}
}
