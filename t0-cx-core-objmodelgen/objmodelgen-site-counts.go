package main

// objmodelgenSiteCounts counts the rows of the sites CSV by object and
// category, and by object and phase. A row with no phase needs no change.
type objmodelgenSiteCounts struct {
	category map[objmodelgenObjectTypeName]map[objmodelgenSiteCategoryName]int
	phase4   map[objmodelgenObjectTypeName]int
	phase5   map[objmodelgenObjectTypeName]int
	total    int
}
