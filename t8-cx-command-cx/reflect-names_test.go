package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A name the meta library adds twice is one name, and a type handle of
// another generation reads as no type.
func TestIntegrationReflectNameOnceAndStaleHandle(t *testing.T) {
	program := filepath.Join(t.TempDir(), "names.cx")
	source := `package main
import "sys/reflect"
import "sys/meta"
func main() {
	var text [4]ui8 = [4]ui8{108UB, 101UB, 102UB, 116UB}
	var first i64 = meta.CxStringPoolTextAppend(text, 4)
	var second i64 = meta.CxStringPoolTextAppend(text, 4)
	printf("same %v\n", first == second)
	var count i32 = 3
	var t i64 = reflect.CxTypeOfValueGet(count)
	printf("kind %d stale %d\n", reflect.CxTypeKindGet(t), reflect.CxTypeKindGet(t + 1099511627776L))
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=reflect,meta", program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if err != nil || string(output) != "same true\nkind 1 stale 0\n" {
		t.Fatalf("cx: %v\n%s", err, output)
	}
}

// Reflect refuses a handle of another kind, past the table or of a name, and
// a buffer shorter than the field, and reads the input and output types of a
// method and a field ordinal by name. Meta gives a struct the alignment of
// its widest field, refuses a new type once the room is full and still
// finds a type it holds.
func TestIntegrationReflectHandleRefusalsAndFullRoom(t *testing.T) {
	program := filepath.Join(t.TempDir(), "refusals.cx")
	source := `package main
import "sys/reflect"
import "sys/meta"
type Account struct {
	id      i32
	balance i64
}
func (a Account) Flagged(n i32) (ok bool) {
	ok = n > 0
}
func main() {
	var account Account
	var t i64 = reflect.CxTypeOfValueGet(account)
	var count i32 = 3
	var scalar i64 = reflect.CxTypeOfValueGet(count)
	var wrongKind i64 = t + 4294967296L
	var pastEnd i64 = t - (t & 4294967295L) + 100000L
	var name i64 = reflect.CxStructFieldNameGet(t, 0)
	printf("kinds %d %d %d %d\n", reflect.CxTypeKindGet(t), reflect.CxTypeKindGet(wrongKind), reflect.CxTypeKindGet(pastEnd), reflect.CxTypeKindGet(name))
	printf("fields %d %d %d %d\n", reflect.CxStructFieldCountGet(t), reflect.CxStructFieldCountGet(wrongKind), reflect.CxStructFieldCountGet(pastEnd), reflect.CxStructFieldCountGet(scalar))
	printf("sizes %d %d, array %d, inputs %d\n", reflect.CxTypeSizeInBytesGet(pastEnd), reflect.CxTypeSizeInBytesGet(name), reflect.CxArrayLengthGet(t), reflect.CxFunctionInputCountGet(t))
	var small [2]ui8
	var large [8]ui8
	printf("short buffer %d, long buffer %d\n", reflect.CxStructFieldValueRead(account, t, 1, small), reflect.CxStructFieldValueRead(account, t, 1, large))
	var big i64 = 5L
	var pairName [4]ui8 = [4]ui8{80UB, 97UB, 105UB, 114UB}
	var leftName [1]ui8 = [1]ui8{108UB}
	var rightName [1]ui8 = [1]ui8{114UB}
	var pair i64 = meta.CxStructDefinitionBegin(meta.CxStringPoolTextAppend(pairName, 4))
	var appended i32 = meta.CxStructDefinitionFieldAppend(pair, meta.CxStringPoolTextAppend(leftName, 1), scalar)
	appended = meta.CxStructDefinitionFieldAppend(pair, meta.CxStringPoolTextAppend(rightName, 1), reflect.CxTypeOfValueGet(big))
	printf("pair finish %d size %d alignment %d\n", meta.CxStructDefinitionFinish(pair), reflect.CxTypeSizeInBytesGet(pair), reflect.CxTypeAlignmentInBytesGet(pair))
	var method i64 = reflect.CxStructMethodFunctionGet(t, 0)
	printf("method input %d output %d, ordinal %d %d, short write %d\n", reflect.CxTypeSizeInBytesGet(reflect.CxFunctionInputTypeGet(method, 1)), reflect.CxTypeSizeInBytesGet(reflect.CxFunctionOutputTypeGet(method, 0)), reflect.CxStructFieldOrdinalByNameGet(t, reflect.CxStructFieldNameGet(t, 1)), reflect.CxStructFieldOrdinalByNameGet(t, reflect.CxTypeNameGet(t)), reflect.CxStructFieldValueWrite(account, t, 1, small))
	var created i32
	var length i32 = 1
	for meta.CxArrayTypeCreate(scalar, length) != 0L {
		created++
		length++
	}
	var late [4]ui8 = [4]ui8{76UB, 97UB, 116UB, 101UB}
	printf("created %d, struct %d, existing %v\n", created, meta.CxStructDefinitionBegin(meta.CxStringPoolTextAppend(late, 4)), meta.CxArrayTypeCreate(scalar, 1) != 0L)
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=reflect,meta", program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	want := "kinds 2 0 0 0\nfields 2 -1 -1 -1\nsizes -1 -1, array -1, inputs -1\nshort buffer -1, long buffer 8\npair finish 0 size 12 alignment 8\nmethod input 4 output 1, ordinal 1 -1, short write -1\ncreated 255, struct 0, existing true\n"
	if err != nil || string(output) != want {
		t.Fatalf("cx: %v\n%s\nwant\n%s", err, output, want)
	}
}
