package cx

import (
	"strings"
	"testing"
)

// TestFunctionalMemorySizeParse checks the sizes of --heap-initial, --heap-max
// and --stack-size: a number of bytes, or a number with the suffix G, M or K
// in either case.
func TestFunctionalMemorySizeParse(t *testing.T) {
	for memorySizeText, want := range map[string]uint64{
		"0": 0, "4096": 4096, "2K": 2048, "2k": 2048, "3M": 3 << 20, "1.5m": 3 << 19, "1G": 1 << 30, "1g": 1 << 30, "100G": 100 << 30,
	} {
		if got, valid := memorySizeParse(memorySizeText); !valid || got != want {
			t.Errorf("memorySizeParse(%q) = %d, %t, want %d", memorySizeText, got, valid, want)
		}
	}
	for _, memorySizeText := range []string{"", "-1", "-1K", "9e10G", "1e30G", "NaNM", "InfK", "1X", "M", "x1", "many", "18446744073709551616"} {
		if got, valid := memorySizeParse(memorySizeText); valid {
			t.Errorf("memorySizeParse(%q) = %d, want it refused", memorySizeText, got)
		}
	}
}

// A malformed size ends cx before the program runs, with the exit code of a
// wrong flag and the flag, the value and what is allowed on stderr.
func TestFunctionalMemorySizeFlagsMalformed(t *testing.T) {
	source := "package main\n\nfunc main() {\n\ti32.print(7)\n}\n"
	for _, flagName := range []string{"heap-initial", "heap-max", "stack-size", "hi", "hm", "ss"} {
		for _, size := range []string{"-1K", "9e10G", "many", ""} {
			code, stdout, stderr := sourceRunStreams(t, "main.cx", source, "--"+flagName+"="+size)
			want := "invalid value \"" + size + "\" for flag -" + flagName + ": " + memorySizeAllowedText + "\n"
			if code != 2 || stdout != "" || !strings.Contains(stderr, want) {
				t.Errorf("--%s=%s: exit %d, printed %q, %q, want %q", flagName, size, code, stdout, stderr, want)
			}
		}
	}
}

// A size above what a run can use is lowered with one line on stderr, and a
// size a run can use prints nothing.
func TestFunctionalMemorySizeFlagsLimited(t *testing.T) {
	source := "package main\n\nfunc main() {\n\ti32.print(7)\n}\n"
	for argument, want := range map[string]string{
		"--heap-max=100G":     "cx: --heap-max 100G is more than this run can use, it is limited to 1073741824 bytes\n",
		"--heap-initial=100M": "cx: --heap-initial 100M is more than this run can use, it is limited to 67108864 bytes\n",
		"--stack-size=8G":     "cx: --stack-size 8G is more than this run can use, it is limited to 536870912 bytes\n",
		"--heap-max=128M":     "",
	} {
		code, stdout, stderr := sourceRunStreams(t, "main.cx", source, argument)
		if code != 0 || stdout != "7\n" || stderr != want {
			t.Errorf("%s: exit %d, printed %q, %q, want %q", argument, code, stdout, stderr, want)
		}
	}
}
