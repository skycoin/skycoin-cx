package main

// NameReferenceFormatName is the output format of -references.
type NameReferenceFormatName string

// The output formats of -references.
const (
	NameReferenceFormatText NameReferenceFormatName = "text"
	NameReferenceFormatCSV  NameReferenceFormatName = "csv"
)
