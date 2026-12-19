package main

// functionBinding is one Go function, method of a variable or method of a
// named type bound as a CX function.
type functionBinding struct {
	// FunctionCXName is the name after the package, such as Sqrt or
	// StdEncodingEncodeToString.
	FunctionCXName string
	// FunctionGoCall is the Go expression called, such as math.Sqrt or
	// base64.StdEncoding.EncodeToString. A method of a named type is
	// called on its first input, FunctionGoCall is then the method name.
	FunctionGoCall string
	// FunctionExpression is true when FunctionGoCall is an expression read
	// without a call, such as the variable time.UTC or new(strings.Builder).
	FunctionExpression bool
	FunctionReceiver   bool
	FunctionVariadic   bool
	// FunctionField is true for the getter or setter of the field
	// FunctionGoCall of the object its first input names, such as
	// list.Element.Value. The setter takes the new value second.
	FunctionField     bool
	FunctionFieldSet  bool
	FunctionInputs    []valueBinding
	FunctionOutputs   []valueBinding
	FunctionGoComment string
}
