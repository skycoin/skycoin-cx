package main

// libraryDispatch is the switch file of one system library, in the package
// of its handlers and under that package's build tag.
type libraryDispatch struct {
	library  int
	path     generatedFilePathText
	pkg      goPackageName
	function goFunctionName
	tag      goBuildTagText
}
