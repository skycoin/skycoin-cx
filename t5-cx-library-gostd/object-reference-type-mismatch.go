package gostd

import (
	"fmt"
)

// ObjectReferenceTypeMismatch is the runtime error of a reference passed
// where a function takes an object of another type. MismatchExpected is a
// nil pointer of the type the function takes, such as (*strings.Builder)(nil).
type ObjectReferenceTypeMismatch struct {
	MismatchReference int32
	MismatchExpected  any
}

func (fault ObjectReferenceTypeMismatch) Error() string {
	return fmt.Sprintf("Go object reference %d is not a %T", fault.MismatchReference, fault.MismatchExpected)
}
