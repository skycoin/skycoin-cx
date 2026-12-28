package declarationextractor

import (
	"bytes"
	"fmt"
	"regexp"
	"unicode"
)

// Modified ScanLines to include "\r\n" or "\n" in line
func scanLinesWithLineTerminator(buffer []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(buffer) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(buffer, "\r\n"); i >= 0 {
		advance = i + 1 // i + 1 includes the line termninator
		if buffer[i] == '\n' {
			// We have a line terminated by single newline.
			return advance, buffer[0:advance], nil
		}

		if len(buffer) > i+1 && buffer[i+1] == '\n' {
			advance += 1
		}
		return advance, buffer[0:advance], nil
	}
	// If we're at EOF, we have a final, non-terminated line. Return it.
	if atEOF {
		return len(buffer), buffer, nil
	}
	// Request more data.
	return 0, nil, nil
}

func ReplaceCommentsWithWhitespaces(source []byte) []byte {

	reComment := regexp.MustCompile(`//.*|/\*[\s\S]*?\*/|\"//.*\"`)

	comments := reComment.FindAllIndex(source, -1)

	// Loops through each character and replaces with whitespcace
	for i := range comments {
		for loc := comments[i][0]; loc < comments[i][1]; loc++ {
			if unicode.IsSpace(rune(source[loc])) {
				continue
			}
			source[loc] = byte(' ')
		}
	}

	return source
}

func ReplaceStringContentsWithWhitespaces(source []byte) ([]byte, error) {

	var sourceWithoutStringContents []byte
	sourceWithoutStringContents = append(sourceWithoutStringContents, source...)
	var stringStandardOpen bool
	var stringRawOpen bool
	var lineno int

	for i, char := range source {

		if char == '\n' {
			lineno++
		}

		//if end of line and quote not terminated
		if char == '\n' && stringStandardOpen {
			return sourceWithoutStringContents, fmt.Errorf("%v: syntax error: quote not terminated", lineno)
		}

		if char == '"' && !stringStandardOpen && !stringRawOpen {
			stringStandardOpen = true
			continue
		}

		if char == '"' && stringStandardOpen {
			stringStandardOpen = false
			continue
		}

		if char == '`' && !stringRawOpen && !stringStandardOpen {
			stringRawOpen = true
			continue
		}

		if char == '`' && stringRawOpen {
			stringRawOpen = false
			continue
		}

		if (stringStandardOpen || stringRawOpen) && !unicode.IsSpace(rune(char)) {
			sourceWithoutStringContents[i] = byte(' ')
		}
	}

	return sourceWithoutStringContents, nil
}
