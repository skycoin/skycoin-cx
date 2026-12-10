package main

import (
	"path"
	"strings"
)

// CXOperators lists the multi-byte operators, longest first.
var CXOperators = []CXTokenText{"...", "<<=", ">>=", "&^=", ":=", "==", "!=", "<=", ">=", "&&", "||", "++", "--", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<", ">>", "&^"}

// CXTokenize splits CX source into tokens. It never fails, so test inputs
// with deliberate syntax errors still yield their names.
func CXTokenize(source []byte) []CXToken {
	var tokens []CXToken
	line, column := 1, 1
	position := 0
	semicolonNeeded := func() bool {
		if len(tokens) == 0 {
			return false
		}
		last := tokens[len(tokens)-1]
		switch last.Kind {
		case CXTokenIdent, CXTokenNumber, CXTokenString:
			return true
		case CXTokenPunctuation:
			return last.Text == ")" || last.Text == "]" || last.Text == "}" || last.Text == "++" || last.Text == "--"
		}
		return false
	}
	newline := func() {
		if semicolonNeeded() {
			tokens = append(tokens, CXToken{Kind: CXTokenSemicolon, Text: "\n", Line: line, Column: column})
		}
		line++
		column = 1
	}
	advance := func(count int) {
		position += count
		column += count
	}
	for position < len(source) {
		current := source[position]
		switch {
		case current == '\n':
			newline()
			position++
		case current == ' ' || current == '\t' || current == '\r':
			advance(1)
		case strings.HasPrefix(string(source[position:min(position+2, len(source))]), "//"):
			for position < len(source) && source[position] != '\n' {
				advance(1)
			}
		case strings.HasPrefix(string(source[position:min(position+2, len(source))]), "/*"):
			advance(2)
			for position < len(source) && !strings.HasPrefix(string(source[position:min(position+2, len(source))]), "*/") {
				if source[position] == '\n' {
					newline()
					position++
				} else {
					advance(1)
				}
			}
			advance(min(2, len(source)-position))
		case current == '"' || current == '\'' || current == '`':
			startLine, startColumn, start := line, column, position
			advance(1)
			for position < len(source) && source[position] != current {
				if source[position] == '\\' && current != '`' && position+1 < len(source) {
					advance(1)
				}
				if source[position] == '\n' {
					if current != '`' {
						break
					}
					line++
					column = 1
					position++
					continue
				}
				advance(1)
			}
			if position < len(source) && source[position] == current {
				advance(1)
			}
			tokens = append(tokens, CXToken{Kind: CXTokenString, Text: CXTokenText(source[start:position]), Line: startLine, Column: startColumn})
		case CXIdentByte(current) || current >= 0x80:
			start, startColumn := position, column
			kind := CXTokenIdent
			if current >= '0' && current <= '9' {
				kind = CXTokenNumber
			}
			for position < len(source) && (CXIdentByte(source[position]) || source[position] >= 0x80 || (kind == CXTokenNumber && source[position] == '.')) {
				advance(1)
			}
			tokens = append(tokens, CXToken{Kind: kind, Text: CXTokenText(source[start:position]), Line: line, Column: startColumn})
		default:
			text := CXTokenText(current)
			for _, operator := range CXOperators {
				if strings.HasPrefix(string(source[position:min(position+len(operator), len(source))]), string(operator)) {
					text = operator
					break
				}
			}
			kind := CXTokenPunctuation
			if text == ";" {
				kind = CXTokenSemicolon
			}
			tokens = append(tokens, CXToken{Kind: kind, Text: text, Line: line, Column: column})
			advance(len(text))
		}
	}
	if semicolonNeeded() {
		tokens = append(tokens, CXToken{Kind: CXTokenSemicolon, Text: "\n", Line: line, Column: column})
	}
	return tokens
}

// CXIdentByte reports whether an ASCII byte can be part of an identifier.
func CXIdentByte(current byte) bool {
	return current == '_' || (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') || (current >= '0' && current <= '9')
}

// CXFileNames returns the names declared in one CX file.
func CXFileNames(repository NameRepositoryName, file NameFilePathText, source []byte) []NameRow {
	parser := &CXParser{Tokens: CXTokenize(source), Repository: repository, File: file, TestFile: CXTestFile(file)}
	parser.FileParse()
	return parser.Rows
}

// CXTestFile reports whether a CX file is a test program or a test fixture.
func CXTestFile(file NameFilePathText) bool {
	for _, segment := range strings.Split(path.Dir(string(file)), "/") {
		switch segment {
		case "tests", "test", "test_files", "test_folder", "test_tree", "test-workspace":
			return true
		}
	}
	base := path.Base(string(file))
	return strings.HasPrefix(base, "test-") || strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.cx")
}

// CXControlKeywords open a statement whose header ends at a block brace.
var CXControlKeywords = map[CXTokenText]bool{"if": true, "else": true, "for": true, "switch": true, "select": true}
