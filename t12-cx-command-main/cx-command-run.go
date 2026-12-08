// t12-cx-command-main/cx-command-run.go
/*
cx compiles and runs CX programs. The repository root holds a copy of this
file, so go install github.com/skycoin/skycoin-cx@latest installs cx.
*/
package main

import cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"

func main() {
	cx.Main()
}
