package main

// siteCategoryName is what kind of string operation a site is.
type siteCategoryName string

// The kinds of string operation, and the fmt, strings, log and errors
// packages whose calls count as one.
const (
	siteCategoryConcatenation  siteCategoryName = "concat"
	siteCategoryComparison     siteCategoryName = "compare"
	siteCategoryMapLookup      siteCategoryName = "maplookup"
	siteCategoryIndex          siteCategoryName = "index"
	siteCategorySlice          siteCategoryName = "slice"
	siteCategoryRange          siteCategoryName = "range"
	siteCategoryConversion     siteCategoryName = "conv"
	siteCategoryStringResult   siteCategoryName = "strresult"
	siteCategoryStringArgument siteCategoryName = "strarg"
)
