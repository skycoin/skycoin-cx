package cx

// lowerCompareRun is one run of cx on a program.
type lowerCompareRun struct {
	stdout   []byte
	exitCode int
	timedOut bool
}
