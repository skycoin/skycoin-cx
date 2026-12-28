package cx

import "testing"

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
