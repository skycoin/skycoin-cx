package main

// NameRow is one declared name and where it is declared.
type NameRow struct {
	Repository   NameRepositoryName
	Language     NameLanguageName
	Package      NamePackageName
	File         NameFilePathText
	Line         int
	Column       int
	DeclaredName NameDeclaredIdentifier
	Kind         NameKindName
	Parent       NameParentText
	Exported     bool
	TestFile     bool
}
