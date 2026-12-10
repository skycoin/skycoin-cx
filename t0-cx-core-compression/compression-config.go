package compression

// Config sets the size limits of a Codec. Init allocates every buffer the
// codec uses from these limits, and no method allocates afterwards.
type Config struct {
	// MaxInput is the largest input Compress accepts, in bytes.
	MaxInput int
	// MaxOutput is the largest output Decompress produces, in bytes.
	MaxOutput int
}
