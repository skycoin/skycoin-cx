package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

const shortDeclarationFieldFrameSource = `package main
type Big struct {
	n i32
	items [40000]i32
}
type Outer struct {
	big Big
}
var big Big
var outer Outer
func flat() (r i32) {
	global big
	a := big.n
	var b = big.n
	r = a + b
}
func nested() (r i32) {
	global outer
	a := outer.big.n
	b := outer.big.items[3]
	r = a + b
}
func main() {
	i32.print(flat() + nested())
}
`

// x := s.f declares a local the size of f. A local the size of s made each
// read copy all of s, 160 KB here, which made a loop of such reads 250 times
// slower than var x i32 = s.f.
func TestFunctionalShortDeclarationFieldFrame(t *testing.T) {
	compileRunProgram(t, runBenchProgram{name: "short-declaration-field", source: shortDeclarationFieldFrameSource})
	for _, name := range []string{"flat", "nested"} {
		if frame := runCallbackFunction(t, astbuild.AST, name).FrameSizeBytes; frame > 64 {
			t.Errorf("%s has a frame of %d bytes, want at most 64", name, frame)
		}
	}
}
