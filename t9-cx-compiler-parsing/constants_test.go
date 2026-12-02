package parsing

import "testing"

func TestConstDeclarationsExpand(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"untyped single", "const N = 5\n", "const N = 5\n"},
		{"typed single", "const N i64 = 5\n", "const N i64 = 5L\n"},
		{"typed float", "const F f64 = 2\n", "const F f64 = 2.0D\n"},
		{"typed suffixed", "const N i64 = 5L\n", "const N i64 = 5L\n"},
		{"iota group", "const (\n\tA = iota\n\tB\n\tC\n)\n", "const (\n\tA = 0\n\tB = 1\n\tC = 2\n)\n"},
		{"typed iota shift", "const (\n\tA ui64 = 1 << iota\n\tB\n)\n", "const (\n\tA ui64 = 1UL << 0UL\n\tB ui64 = 1UL << 1UL\n)\n"},
		{"iota skip", "const (\n\tA = iota * 10\n\tB = 7\n\tC\n\tD = iota\n)\n", "const (\n\tA = 0 * 10\n\tB = 7\n\tC = 7\n\tD = 3\n)\n"},
		{"semicolons", "const (A = iota; B); var x i32\n", "const (A = 0; B = 1); var x i32\n"},
		{"names", "const A, B = iota, iota + 1\n", "const A, B = 0, 0 + 1\n"},
		{"string", "const S = \"iota 5\"\n", "const S = \"iota 5\"\n"},
		{"comment", "const (\n\tA = iota // iota 5\n\tB /* x */\n)\n", "const (\n\tA = 0 // iota 5\n\tB = 1 /* x */\n)\n"},
		{"inside function", "func f() {\n\tconst x = iota\n}\n", "func f() {\n\tconst x = iota\n}\n"},
		{"iota elsewhere", "var iota i32 = 5\n", "var iota i32 = 5\n"},
		{"no value", "const (\n\tA\n)\n", "const (\n\tA\n)\n"},
		{"multiline", "const N = 1 +\n\t2\nvar y i32\n", "const N = 1 +\n\t2\nvar y i32\n"},
	}
	for _, c := range cases {
		if got := constDeclarationsExpand(c.source); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
