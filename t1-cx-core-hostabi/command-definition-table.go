// Package hostabi is the base of the CX host ABI, docs/CxHostAbi.md. A command
// is one struct in the ring of a program, and a CommandHost answers it in place.
package hostabi

//go:generate go run ../t2-cx-tools-hostabigen -root ..

// CommandDefinitionTable is every command in number order. Run make
// generate-hostabi after a change. Read only.
var CommandDefinitionTable = [...]CommandDefinition{
	{0x0001, "test_sum-product", []CommandFieldName{"first_number", "second_number"}, []CommandFieldName{"sum", "product"}, CommandBytesNone},
	{0x8002, "string_create", []CommandFieldName{"byte_count"}, []CommandFieldName{"string_gid"}, CommandBytesInput},
	{0x0003, "string_reference-remove", []CommandFieldName{"string_gid"}, nil, CommandBytesNone},
	{0x0004, "buffer_create", []CommandFieldName{"byte_count"}, []CommandFieldName{"buffer_gid", "buffer_address"}, CommandBytesNone},
	{0x0005, "buffer_reference-add", []CommandFieldName{"buffer_gid"}, nil, CommandBytesNone},
	{0x0006, "buffer_reference-remove", []CommandFieldName{"buffer_gid"}, nil, CommandBytesNone},
	{0x8007, "buffer_bytes-write", []CommandFieldName{"buffer_gid", "buffer_position", "byte_count"}, nil, CommandBytesInput},
	{0x8008, "buffer_bytes-read", []CommandFieldName{"buffer_gid", "buffer_position", "byte_count"}, nil, CommandBytesOutput},
}
