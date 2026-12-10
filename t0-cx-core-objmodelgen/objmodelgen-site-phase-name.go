package main

// objmodelgenSitePhaseName is the phase column of the sites CSV.
type objmodelgenSitePhaseName string

// The phases of the sites CSV that a site is counted under.
const (
	objmodelgenSitePhaseAllocation objmodelgenSitePhaseName = "4-alloc"
	objmodelgenSitePhaseGid        objmodelgenSitePhaseName = "5-gid"
)
