package cx

import (
	"strings"
)

// executionRecordRun is one run of a process.
type executionRecordRun struct {
	stdout   []byte
	stderr   []byte
	exitCode int
	timedOut bool
}

// executionRecordRunFlag returns the first cx flag of name that only changes
// how cx runs a program, or "". A built program runs with their defaults.
func executionRecordRunFlag(name string) string {
	for _, arg := range strings.Fields(name) {
		flag, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if strings.HasPrefix(arg, "-") && buildTestRunFlags[flag] {
			return arg
		}
	}
	return ""
}
