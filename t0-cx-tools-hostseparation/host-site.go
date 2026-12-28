package main

// hostSite is one use of the host on one line.
type hostSite struct {
	siteFile     string
	siteLine     int
	siteFunction string
	siteUse      string
	// siteCode and siteCodeClass are what the VIOLATION comment says.
	siteCode      string
	siteCodeClass string
}
