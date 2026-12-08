// Package filelog opens, creates and stats files, and prints each call and
// its failure while logging is enabled, by cx --log-file or os.LogFile.
package filelog

import (
	"fmt"
	"os"

	"github.com/skycoin/skycoin-cx/t0-cx-runtime-hostpath"
)

// VIOLATION: state outside State. Owner: t0-cx-runtime-filelog; moves to ConfigMng in phase 2.
var enabled bool

// Enable turns the logging of file calls on or off.
func Enable(enable bool) {
	enabled = enable
}

// Enabled reports whether file calls are logged.
func Enabled() bool {
	return enabled
}

// Open opens path for reading.
func Open(path hostpath.Path) (*os.File, error) {
	if enabled {
		fmt.Printf("CXOpenFile: Opening '%s'\n", path.Text())
	}
	file, err := os.Open(path.Text())
	if enabled && err != nil {
		fmt.Printf("CXOpenFile: Failed to open '%s': %v\n", path.Text(), err)
	}
	return file, err
}

// Create creates or truncates path.
func Create(path hostpath.Path) (*os.File, error) {
	if enabled {
		fmt.Printf("Creating file : '', '%s'\n", path.Text())
	}
	file, err := os.Create(path.Text())
	if enabled && err != nil {
		fmt.Printf("Failed to create file : '', '%s', err '%v'\n", path.Text(), err)
	}
	return file, err
}

// Stat returns the file information of path.
func Stat(path hostpath.Path) (os.FileInfo, error) {
	if enabled {
		fmt.Printf("Stating file : '', '%s'\n", path.Text())
	}
	fileStat, err := os.Stat(path.Text())
	if enabled && err != nil {
		fmt.Printf("Failed to stat file : '', '%s', err '%v'\n", path.Text(), err)
	}
	return fileStat, err
}
