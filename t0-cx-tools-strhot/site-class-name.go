package main

// siteClassName is the class of a site, docs/StringsHotPath.md section
// Codes, one letter.
type siteClassName string

// The classes of docs/StringsHotPath.md section Codes.
const (
	siteClassInstruction siteClassName = "I"
	siteClassOpcode      siteClassName = "O"
	siteClassPrint       siteClassName = "P"
	siteClassFailure     siteClassName = "E"
	siteClassBoundary    siteClassName = "B"
)
