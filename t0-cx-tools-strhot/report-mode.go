package main

// report prints the sites without a code and the code table mismatches, and
// returns the exit status.
// reportMode is what report prints.
type reportMode int

const (
	reportCheck reportMode = iota
	reportList
	reportInventory
	reportInventoryWhy
	reportFunctions
)
