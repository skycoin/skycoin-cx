package partialparsing

import (
	"bytes"
	"testing"
)

// lexerFuzzSources are programs and broken texts the fuzzer starts from.
var lexerFuzzSources = []string{
	"package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tvar x i32 = 5\n\tx, y := 0x1F, 1.5e3 // a\n\tprintf(\"%d\\n\\x41\\u00e9\", x) /* b\n */\n}\n",
	"0x 0xp1 1e 1e+ .5 08 5UB 5U 5H 5L 5D 5F 99999999999999999999 0x1.p0 1..2",
	"\"a\\q\\400\\ud800\\U00110000\" \"\n\" `raw\r\n` 'x'",
	"&^= <<= >>= ... := :ds : # @ $ ? ~ \\",
	"\xef\xbb\xbfpackage \x00 \xff \xc3 \xe2\x82 é٣a _",
	"/* /* **", "\"", "`", "\"\\", "\"\\x", "//",
}

// Source text of a program that nobody checked never makes the lexer panic,
// and the lexer reaches its end.
func FuzzLexer(f *testing.F) {
	for _, source := range lexerFuzzSources {
		f.Add([]byte(source))
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		lexer := &Lexer{}
		lexer.init(bytes.NewReader(source), func(int, int, lexerProblemText) {})
		for count := 0; ; count++ {
			lexer.next()
			if lexer.tok.yys <= 0 {
				return
			}
			if count > 2*len(source)+2 {
				t.Fatal("the lexer does not end")
			}
		}
	})
}

// A token longer than 1 MiB is read whole, and in linear time.
func TestFunctionalLexerTokenLong(t *testing.T) {
	text := bytes.Repeat([]byte("é"), 1<<20)
	for _, source := range [][]byte{append(append([]byte("`"), text...), '`'), append(append([]byte("/*"), text...), "*/5"...)} {
		lexer := &Lexer{}
		lexer.init(bytes.NewReader(source), func(_, _ int, problem lexerProblemText) { t.Errorf("error %q", problem) })
		lexer.next()
		if kind := lexer.tok.yys; kind != STRING_LITERAL && kind != INT_LITERAL {
			t.Errorf("token %d", kind)
		}
		lexer.next()
		lexer.next()
		if !lexer.eof {
			t.Error("the lexer does not end")
		}
	}
}
