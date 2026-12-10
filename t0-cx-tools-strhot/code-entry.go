package main

// codeEntry is one line of the code table. A boundary code is an accepted
// site where a Go or OS call takes a string, see docs/StringsHotPath.md.
type codeEntry struct {
	class    siteClassName
	removed  bool
	cxfx     bool
	boundary bool
}
