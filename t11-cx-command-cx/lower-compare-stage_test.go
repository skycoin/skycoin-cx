package cx

// lowerCompareStage is how far a child got with its program.
type lowerCompareStage string

const (
	lowerCompareStageCompiled lowerCompareStage = "compiled"
	lowerCompareStageOutside  lowerCompareStage = "outside"
	lowerCompareStageLowered  lowerCompareStage = "lowered"
	lowerCompareStageMatch    lowerCompareStage = "match"
	lowerCompareStageMismatch lowerCompareStage = "mismatch"
)
