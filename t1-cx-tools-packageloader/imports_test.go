package packageloader_test

import (
	"reflect"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader"
)

func TestImports(t *testing.T) {
	tests := []struct {
		Scenario string
		Source   string
		Want     []syspackages.PackageImportPathText
		WantErr  bool
	}{
		{"one per line", "package main\nimport \"os\"\nimport \"b\"\n", []syspackages.PackageImportPathText{"os", "b"}, false},
		{"duplicates once", "import \"os\"\nimport \"os\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"block comment", "/*\nimport \"fromcomment\"\n*/\nimport \"os\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"line comments", "// import \"a\"\n//import \"b\"\nimport \"os\" // import \"c\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"string literal", "func main() { string.PrintLine(\"import \\\"s\\\"\") }\n", nil, false},
		{"string over two lines", "var s str = \"a\nimport \\\"s\\\"\"\nimport \"os\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"raw string", "var s str = `import\n\"r\"`\n", nil, false},
		{"several on a line", "import \"a\"; import \"b\";\n", []syspackages.PackageImportPathText{"a", "b"}, false},
		{"no path", "import os\n", nil, true},
		{"unterminated comment", "import \"os\"\n/* import \"a\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"unterminated string", "import \"os\"\nvar s str = \"import \\\"a\\\"\n", []syspackages.PackageImportPathText{"os"}, false},
		{"unterminated path", "import \"os\n", nil, true},
		{"into module scope", "import . \"a\"\n", []syspackages.PackageImportPathText{"a"}, false},
		{"into file scope", "import file . \"a\"\n", []syspackages.PackageImportPathText{"a"}, false},
		{"names into module scope", "import (Point, Distance) \"geometry\"\n", []syspackages.PackageImportPathText{"geometry"}, false},
		{"names into file scope", "import file (Point) \"geometry\"\nimport \"os\"\n", []syspackages.PackageImportPathText{"geometry", "os"}, false},
		{"scope word and no path", "import file os\n", nil, true},
		{"path in the names", "import (\"a\") \"b\"\n", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.Scenario, func(t *testing.T) {
			got, err := packageloader.Imports([]byte(tc.Source))
			if (err != nil) != tc.WantErr {
				t.Fatalf("err = %v, want error %v", err, tc.WantErr)
			}
			if !tc.WantErr && !reflect.DeepEqual(got, tc.Want) {
				t.Errorf("got %q, want %q", got, tc.Want)
			}
		})
	}
}
