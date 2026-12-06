package reflecttable

import (
	"testing"
)

// metaTestTable is a table with the scalars i32 and i64 and the room of a
// program that calls the meta library.
func metaTestTable() ([]byte, int64, int64) {
	var builder Builder
	builder.BuilderMetaRoom = true
	i32 := builder.BuilderTypeAdd(Type{TypeKind: KindScalar, TypeSizeBytes: 4, TypeAlignment: 4, TypeName: builder.BuilderTypeNames.NamePoolIntern("i32"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	i64 := builder.BuilderTypeAdd(Type{TypeKind: KindScalar, TypeSizeBytes: 8, TypeAlignment: 8, TypeName: builder.BuilderTypeNames.NamePoolIntern("i64"), TypeElement: -1, TypeElementCount: -1, TypeFunction: -1})
	table := builder.BuilderEncode()
	return table, TypeOfIndex(table, i32), TypeOfIndex(table, i64)
}

// TestMetaCompiledTableRefuses checks that a table without room takes no
// record, as for a program that does not call meta.
func TestMetaCompiledTableRefuses(t *testing.T) {
	table := testTable()
	i32 := TypeOfIndex(table, 0)
	if StringPoolTextAppend(table, []byte("new")) != 0 || ArrayTypeCreate(table, i32, 7) != 0 || FunctionDefinitionBegin(table, StructFieldNameGet(table, TypeOfIndex(table, 2), 0)) != 0 {
		t.Error("a table without room took a record")
	}
	if ArrayTypeCreate(table, i32, 3) != TypeOfIndex(table, 4) {
		t.Error("an existing array type was not found")
	}
}
