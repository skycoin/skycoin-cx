// t12-cx-command-main/cx.go
/*
cx compiles and runs CX programs. The repository root holds a copy of this
file, so go install github.com/skycoin/skycoin-cx@latest installs cx.
*/
package main

import cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"

// VERSION is set at release with -ldflags "-X main.VERSION=...".
var VERSION string

func main() {
	if VERSION != "" {
		cx.VERSION = VERSION
	}
	cx.Main()
}
