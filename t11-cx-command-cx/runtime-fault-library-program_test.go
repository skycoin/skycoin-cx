package cx

// runtimeFaultLibraryProgram is a program that ends with the runtime error
// of a system library, run by cx with args. A replay record, when given, is
// written beside it and passed with --net-replay.
type runtimeFaultLibraryProgram struct {
	name    string
	source  string
	args    []string
	replay  string
	message string
}
