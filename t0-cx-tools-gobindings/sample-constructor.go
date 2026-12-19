package main

import "strings"

// sampleConstructor is a function a test sample calls to make a value that takes
// more than one expression, such as a gzip.Reader of NewReader, which also
// returns an error.
type sampleConstructor struct {
	constructorName, constructorCXSource, constructorGoSource string
}

var sampleConstructors = []sampleConstructor{
	{"sampleGzipReader",
		"func sampleGzipReader() (reader i32) {\n\tvar failure str\n\treader, failure = gogzip.NewReader(gobytes.NewBuffer([]ui8{31UB, 139UB, 8UB, 0UB, 0UB, 0UB, 0UB, 0UB, 0UB, 255UB, 0UB, 16UB, 0UB, 239UB, 255UB, 72UB, 101UB, 108UB, 108UB, 111UB, 44UB, 32UB, 71UB, 111UB, 112UB, 104UB, 101UB, 114UB, 32UB, 52UB, 50UB, 3UB, 0UB, 232UB, 188UB, 176UB, 11UB, 16UB, 0UB, 0UB, 0UB}))\n}\n",
		"func sampleGzipReader() *gzip.Reader {\n\treader, _ := gzip.NewReader(bytes.NewBuffer([]byte{31, 139, 8, 0, 0, 0, 0, 0, 0, 255, 0, 16, 0, 239, 255, 72, 101, 108, 108, 111, 44, 32, 71, 111, 112, 104, 101, 114, 32, 52, 50, 3, 0, 232, 188, 176, 11, 16, 0, 0, 0}))\n\treturn reader\n}\n"},
	{"sampleFlateWriter",
		"func sampleFlateWriter() (writer i32) {\n\tvar failure str\n\twriter, failure = goflate.NewWriter(gobytes.NewBufferString(\"\"), 6)\n}\n",
		"func sampleFlateWriter() *flate.Writer {\n\twriter, _ := flate.NewWriter(bytes.NewBufferString(\"\"), 6)\n\treturn writer\n}\n"},
}

// sampleConstructorsAdd appends to source, the CX test when cx and else the Go
// oracle, each constructor it calls.
func sampleConstructorsAdd(source string, cx bool) string {
	var constructors strings.Builder
	for _, constructor := range sampleConstructors {
		if !strings.Contains(source, constructor.constructorName+"()") {
			continue
		}
		constructors.WriteString("\n")
		if cx {
			constructors.WriteString(constructor.constructorCXSource)
		} else {
			constructors.WriteString(constructor.constructorGoSource)
		}
	}
	return source + constructors.String()
}
