package cx

// executionRecordFormOutcome is the run of one form, or why it did not
// apply. A run that applies with a note failed before the program ran.
type executionRecordFormOutcome struct {
	run        executionRecordRun
	applicable bool
	note       string
}
