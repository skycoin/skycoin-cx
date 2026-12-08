package reflecttable

import (
	"testing"
)

// compilerSourceTable is the table the compiler builds for the declarations
// of another program: struct Point {X i32, Next *Point} and func move(p
// Point) (q Point).
func compilerSourceTable() []byte {
	var builder Builder
	i32 := builder.BuilderTypeAdd(Type{TypeKind: KindScalar, TypeSizeBytes: 4, TypeAlignment: 4, TypeName: builder.BuilderTypeNames.NamePoolIntern("i32"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	point := builder.BuilderTypeAdd(Type{TypeKind: KindStruct, TypeSizeBytes: 12, TypeAlignment: 8, TypeName: builder.BuilderTypeNames.NamePoolIntern("Point"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	pointer := builder.BuilderTypeAdd(Type{TypeKind: KindPointer, TypeSizeBytes: 8, TypeAlignment: 8, TypeName: -1, TypeElement: point, TypeElementCount: -1, TypeFunction: -1})
	builder.BuilderTypes[point].TypeFields = []Field{
		{FieldName: builder.BuilderMemberNames.NamePoolIntern("X"), FieldType: i32, FieldOffset: 0},
		{FieldName: builder.BuilderMemberNames.NamePoolIntern("Next"), FieldType: pointer, FieldOffset: 4},
	}
	builder.BuilderFunctionAdd(Function{FunctionName: builder.BuilderMemberNames.NamePoolIntern("move"), FunctionInputs: []int32{point}, FunctionOutputs: []int32{point}})
	return builder.BuilderEncode()
}

// TestTableAppendShortMapRefused refuses maps shorter than the source, which
// no caller passes, as the compiler library sizes them from the source.
func TestTableAppendShortMapRefused(t *testing.T) {
	table, _, _ := metaTestTable()
	if TableAppend(table, compilerSourceTable(), make([]int32, 2), make([]int32, 1)) {
		t.Errorf("a short type map was accepted")
	}
}
