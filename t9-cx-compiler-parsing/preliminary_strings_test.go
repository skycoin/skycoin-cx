package parsing

import "testing"

func TestPreliminarySourceStringsBlank(t *testing.T) {
	cases := []struct {
		source, want string
	}{
		{`var s str = " type Ghost x"`, `var s str = "             "`},
		{`f("a\"b // c") // "d"`, `f("         ") // "d"`},
		{"x := `type T\nvar v` + \"{\"", "x := `      \n     ` + \" \""},
		{"/* \"type\" */ type T struct {", "/* \"type\" */ type T struct {"},
		{"s := \"open\nvar g i32", "s := \"    \nvar g i32"},
		{`import "sys/string"`, `import "          "`},
	}
	for _, c := range cases {
		if got := preliminarySourceStringsBlank(c.source); got != c.want {
			t.Errorf("preliminarySourceStringsBlank(%q) = %q, want %q", c.source, got, c.want)
		}
		if len(preliminarySourceStringsBlank(c.source)) != len(c.source) {
			t.Errorf("preliminarySourceStringsBlank(%q) changed the length", c.source)
		}
	}
}
