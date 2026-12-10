package main

// NameReferenceRoleName says whether a reference declares a name or uses it.
type NameReferenceRoleName string

// The roles of a reference.
const (
	NameReferenceRoleDefinition NameReferenceRoleName = "definition"
	NameReferenceRoleUse        NameReferenceRoleName = "use"
)
