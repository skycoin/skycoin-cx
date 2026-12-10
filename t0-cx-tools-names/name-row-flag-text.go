package main

// NameRowFlagText is a bool as the CSV spells it.
type NameRowFlagText string

// The spellings of a bool in the CSV.
const (
	NameRowFlagYes NameRowFlagText = "yes"
	NameRowFlagNo  NameRowFlagText = "no"
)
