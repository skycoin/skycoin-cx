package main

// NameReferencePosition is where a declaration starts in its repository.
type NameReferencePosition struct {
	Repository NameRepositoryName
	File       NameFilePathText
	Line       int
	Column     int
}
