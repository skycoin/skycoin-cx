package cx

import (
	"strings"
	"testing"
)

// The values of main's expressions in a call stack print at main's own lines,
// in whatever order the files are given. They used to print at the line that
// declares the callee's output in another file, and with c.cx first the frame
// of main also listed the i32.div of divide. See #805.
func TestIntegrationStackExpressionLines(t *testing.T) {
	const want = "\n>>> main()\nExpressions\n \tmain.cx:6 : helper() : 42\n\tmain.cx:7 : divide() : 0\n\n"
	for _, names := range [][]string{{"main.cx", "b.cx", "c.cx"}, {"c.cx", "b.cx", "main.cx"}} {
		output, succeeded := sourceFileNamesRun(t, t.TempDir(), names...)
		if succeeded || !strings.HasSuffix(output, want) {
			t.Errorf("cx %s printed\n%s\nwant a failure that ends with\n%s", strings.Join(names, " "), output, want)
		}
	}
}
