package main

// objmodelgenRunObject is one managed type of a run, see docs/RunState.md.
// Capacity is the most objects a run holds at once.
type objmodelgenRunObject struct {
	ObjectTypeName  objmodelgenObjectTypeName
	ObjectDirectory string
	ObjectPackage   string
	ObjectCapacity  int
}
