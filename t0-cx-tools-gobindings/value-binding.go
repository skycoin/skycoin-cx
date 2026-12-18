package main

// valueBinding is one input or output of a bound function.
type valueBinding struct {
	ValueForm valueForm
	// ValueCXType is the CX type, such as i32, str or []f64.
	ValueCXType string
	// ValueGoType is the Go type as the generated code writes it, such as
	// int, time.Duration or []float64.
	ValueGoType string
	// ValueAccessor names the getter and setter of ast.CXValue for a scalar,
	// such as I32 for I32Get, and the slice helpers for a slice, such as F64
	// for sliceF64Read. Int is a Go int as a CX i32.
	ValueAccessor string
	// ValueAccessorGoType is the Go type the getter returns, such as int32.
	// For a reference it is the type the table holds, always a pointer,
	// such as *time.Time.
	ValueAccessorGoType string
	// ValueReferencePointer is true for a reference whose Go type is the
	// pointer the table holds, such as *strings.Builder, and false for one
	// whose Go type is the value it points to, such as time.Time.
	ValueReferencePointer bool
	// ValueSizeBytes is the size of a scalar in a vm block.
	ValueSizeBytes int
	// ValueSampleKind picks the sample inputs of the test, such as rune for a
	// rune, which samples a letter.
	ValueSampleKind string
}
