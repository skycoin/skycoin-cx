//go:build !cxcoresembedded

package cx

// buildCoresArchive is empty without the cxcoresembedded tag, so cx build
// finds its cores next to cx or in the cache of cx cores.
var buildCoresArchive []byte
