package reflecttable

import (
	"testing"
)

// testTable is a struct Node with a field value i32 and a field next *Node,
// a method Visit(Node, i32) bool, and an array [3]i32.
func testTable() []byte {
	var builder Builder
	i32 := builder.BuilderTypeAdd(Type{TypeKind: KindScalar, TypeSizeBytes: 4, TypeAlignment: 4, TypeName: builder.BuilderTypeNames.NamePoolIntern("i32"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	boolean := builder.BuilderTypeAdd(Type{TypeKind: KindScalar, TypeSizeBytes: 1, TypeAlignment: 1, TypeName: builder.BuilderTypeNames.NamePoolIntern("bool"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	node := builder.BuilderTypeAdd(Type{TypeKind: KindStruct, TypeSizeBytes: 8, TypeAlignment: 4, TypeName: builder.BuilderTypeNames.NamePoolIntern("Node"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	pointer := builder.BuilderTypeAdd(Type{TypeKind: KindPointer, TypeSizeBytes: 4, TypeAlignment: 4, TypeName: -1, TypeElement: node, TypeElementCount: -1, TypeFunction: -1})
	builder.BuilderTypeAdd(Type{TypeKind: KindArray, TypeSizeBytes: 12, TypeAlignment: 4, TypeName: -1, TypeElement: i32, TypeElementCount: 3, TypeFunction: -1})
	visit := builder.BuilderFunctionAdd(Function{FunctionName: builder.BuilderMemberNames.NamePoolIntern("Node.Visit"), FunctionInputs: []int32{node, i32}, FunctionOutputs: []int32{boolean}})
	builder.BuilderTypes[node].TypeFields = []Field{
		{FieldName: builder.BuilderMemberNames.NamePoolIntern("value"), FieldType: i32, FieldOffset: 0},
		{FieldName: builder.BuilderMemberNames.NamePoolIntern("next"), FieldType: pointer, FieldOffset: 4},
	}
	builder.BuilderTypes[node].TypeMethods = []Method{{MethodName: builder.BuilderMemberNames.NamePoolIntern("Visit"), MethodFunction: visit}}
	return builder.BuilderEncode()
}

// TestTableTruncatedReadsNothing checks that a table cut short reads as no
// type and no name. Every table a program reads is built whole.
func TestTableTruncatedReadsNothing(t *testing.T) {
	table := testTable()
	node := TypeOfIndex(table, 2)
	if TypeKindGet(table[:20], node) != KindInvalid || NameTextRead(table[:20], TypeNameGet(table, node), make([]byte, 8)) != -1 {
		t.Errorf("a truncated table reads past its end")
	}
}
