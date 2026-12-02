//go:build cxcoresembedded

package cx

import _ "embed"

// buildCoresArchive is the core archive of this platform, which make build
// and make release-archives write before they build cx (decision D233). It
// is not committed, see .gitignore.
//
//go:embed build_cores.tar.zst
var buildCoresArchive []byte
