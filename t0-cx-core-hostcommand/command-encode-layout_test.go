package hostcommand

import (
	"encoding/hex"
	"fmt"
	"testing"
)

// ExampleCommandAppend shows the layout of docs/Sandbox.md section 2: the
// kind, the resource, the integer count, the zigzag integers and the
// length prefixed bytes of a command, and the zigzag code first in a
// result.
func ExampleCommandAppend() {
	command := Command{CommandKind: CommandKindFileOpen, CommandResource: -2, CommandIntegers: [CommandIntegerCount]int64{1, -65}, CommandBytes: []byte("a\r\n")}
	fmt.Println(hex.EncodeToString(CommandAppend(nil, &command)))
	result := CommandResult{CommandResultCode: -1, CommandResultResource: 3}
	fmt.Println(hex.EncodeToString(CommandResultAppend(nil, &result)))
	// Output:
	// 6500feffffffffffffff0202810103610d0a
	// 0103000000000000000000
}

// BenchmarkCommandEncodeDecode encodes and decodes a command and a result
// into a buffer that has room, which allocates nothing.
func BenchmarkCommandEncodeDecode(b *testing.B) {
	command, result := commandFixture(5)
	buffer := make([]byte, 0, 256)
	encoded := CommandAppend(nil, &command)
	encodedResult := CommandResultAppend(nil, &result)
	var decoded Command
	var decodedResult CommandResult
	b.ReportAllocs()
	for b.Loop() {
		buffer = CommandAppend(buffer[:0], &command)
		buffer = CommandResultAppend(buffer, &result)
		CommandDecode(encoded, &decoded)
		CommandResultDecode(encodedResult, &decodedResult)
	}
}
