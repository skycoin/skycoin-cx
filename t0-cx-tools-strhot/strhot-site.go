package main

// site is one string operation on one line.
type site struct {
	file     sourceFilePathText
	line     int
	function functionShortName
	category siteCategoryName
	class    siteClassName
	code     codeIdentifier
	owner    functionQualifiedName
	// commentClass is the class the VIOLATION comment names.
	commentClass siteClassName
}
