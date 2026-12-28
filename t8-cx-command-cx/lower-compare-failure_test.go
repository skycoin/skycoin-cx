package cx

// lowerCompareFailure is one function of a program that did not lower.
type lowerCompareFailure struct {
	Function string
	Reason   string
	Opcode   string
}
