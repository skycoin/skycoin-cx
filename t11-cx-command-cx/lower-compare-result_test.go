package cx

// lowerCompareResult is one result line of a child.
type lowerCompareResult struct {
	Stage    lowerCompareStage
	Failures []lowerCompareFailure
	VmCode   int32
	Mismatch string
}
