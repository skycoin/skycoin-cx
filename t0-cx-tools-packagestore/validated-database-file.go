package packagestore

// validatedDatabaseFile is hostpath.DatabaseFile of t0-cx-runtime-hostpath.
// Both packages are tier 0, so this one cannot import it.
type validatedDatabaseFile interface {
	Text() string
}
