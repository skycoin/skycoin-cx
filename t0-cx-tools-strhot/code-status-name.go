package main

// codeStatusName is the status column of the code table.
type codeStatusName string

// The statuses of the code table, see readCodes.
const (
	codeStatusOpen         codeStatusName = "open"
	codeStatusRemoved      codeStatusName = "removed"
	codeStatusCxfx         codeStatusName = "cxfx"
	codeStatusBoundary     codeStatusName = "boundary"
	codeStatusBoundaryCxfx codeStatusName = "boundary-cxfx"
)
