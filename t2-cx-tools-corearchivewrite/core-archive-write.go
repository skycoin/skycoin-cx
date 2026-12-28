// Command corearchivewrite writes the core archive that a release cx embeds
// with the cxcoresembedded tag, from the cx build cores of one platform in a
// directory (decision D233). make build and make release-archives run it.
//
//	go run ./t2-cx-tools-corearchivewrite -goos linux -goarch amd64 -o out.tar.zst bin
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-corearchive"
)

func main() {
	output := flag.String("o", "", "the archive file to write")
	goos := flag.String("goos", runtime.GOOS, "the GOOS of the cores, which gives windows cores .exe")
	goarch := flag.String("goarch", runtime.GOARCH, "the GOARCH of the cores")
	flag.Parse()
	if *output == "" || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: corearchivewrite -o archive [-goos goos] [-goarch goarch] core-directory")
		os.Exit(2)
	}
	archivePath, err := hostpath.PathNew(*output)
	if err != nil {
		fmt.Fprintln(os.Stderr, "corearchivewrite: -o:", err)
		os.Exit(2)
	}
	coreDirectory, err := hostpath.CoreDirectoryNew(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "corearchivewrite: core directory:", err)
		os.Exit(2)
	}
	var archive bytes.Buffer
	if err := corearchive.Write(&archive, coreDirectory, corearchive.PlatformOperatingSystemName(*goos), corearchive.PlatformArchitectureName(*goarch)); err != nil {
		fmt.Fprintln(os.Stderr, "corearchivewrite:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(archivePath.Text(), archive.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "corearchivewrite:", err)
		os.Exit(1)
	}
}
