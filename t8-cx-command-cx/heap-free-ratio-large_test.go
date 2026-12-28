package cx

import (
	"strings"
	"testing"
)

// A free part of the heap close to all of it asks for more memory than a
// pointer reaches, which grows the heap to its cap and does not panic.
func TestFunctionalHeapFreeRatioLarge(t *testing.T) {
	source := "package main\n\nfunc main() {\n\tvar numbers []i32\n\tfor i := 0; i < 300000; i++ {\n\t\tnumbers = append(numbers, i)\n\t}\n\ti32.print(len(numbers))\n}\n"
	for _, executor := range []string{"vm", "old"} {
		for _, ratio := range []string{"0.99999", "1"} {
			code, stdout, stderr := sourceRunStreams(t, "main.cx", source, "--executor="+executor, "--heap-initial=64K", "--heap-max=64M", "--min-heap-free="+ratio)
			if code != 0 || stdout != "300000\n" {
				t.Errorf("%s with %s: exit %d, printed %q, %s", executor, ratio, code, stdout, stderr)
			}
		}
	}
}

// A free part outside 0 to 1 ends cx before the program runs, with the exit code
// of a wrong flag. The edges 0 and 1 are allowed.
func TestFunctionalHeapFreeRatioRange(t *testing.T) {
	source := "package main\n\nfunc main() {\n\ti32.print(7)\n}\n"
	for _, flagName := range []string{"min-heap-free", "max-heap-free"} {
		for _, ratio := range []string{"-0.1", "1.5", "NaN", "+Inf"} {
			code, stdout, stderr := sourceRunStreams(t, "main.cx", source, "--"+flagName+"="+ratio)
			want := "invalid value \"" + ratio + "\" for flag -" + flagName + ": " + heapFreeRatioAllowedText + "\n"
			if code != 2 || stdout != "" || !strings.Contains(stderr, want) {
				t.Errorf("--%s=%s: exit %d, printed %q, %q, want %q", flagName, ratio, code, stdout, stderr, want)
			}
		}
		for _, ratio := range []string{"0", "0.5", "1"} {
			if code, stdout, stderr := sourceRunStreams(t, "main.cx", source, "--"+flagName+"="+ratio); code != 0 || stdout != "7\n" || stderr != "" {
				t.Errorf("--%s=%s: exit %d, printed %q, %q", flagName, ratio, code, stdout, stderr)
			}
		}
	}
}
