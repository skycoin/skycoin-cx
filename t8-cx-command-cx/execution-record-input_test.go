package cx

import (
	"bytes"
	"strconv"
)

// executionRecordInput is the input of one program, its os.Args, stdin and
// the replay record of the net library beside its first .cx file, if any.
type executionRecordInput struct {
	stdin      string
	arguments  []string
	replayPath string
	replay     []byte
}

// executionRecordInputHash hashes the input: the decimal argument count and
// a zero byte, each argument and a zero byte, then stdin, and for a program
// with a replay record a zero byte, its decimal length, a zero byte and the
// record (decision D53).
func executionRecordInputHash(input executionRecordInput) string {
	var data bytes.Buffer
	data.WriteString(strconv.Itoa(len(input.arguments)))
	data.WriteByte(0)
	for _, argument := range input.arguments {
		data.WriteString(argument)
		data.WriteByte(0)
	}
	data.WriteString(input.stdin)
	if input.replayPath != "" {
		data.WriteByte(0)
		data.WriteString(strconv.Itoa(len(input.replay)))
		data.WriteByte(0)
		data.Write(input.replay)
	}
	return executionRecordHash(data.Bytes())
}
