package packagestore

// validatedDatabaseFile is hostpath.DatabaseFile of t0-cx-library-driver/t0-cx-core-hostpath.
// Both packages are tier 0, so this one cannot import it.
type validatedDatabaseFile interface {
	Text() string
}
