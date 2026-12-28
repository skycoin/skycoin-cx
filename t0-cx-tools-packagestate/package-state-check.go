// Command packagestate lists the package variables of the core, the runtime and the
// libraries that hold state, which belongs in the state struct of a run, see
// docs/RunState.md. It compares them with package-state-allowlist.txt, which
// must only shrink.
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

const allowlistFileName = "package-state-allowlist.txt"

func main() {
	variables, err := StateVariablesFind(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "packagestate:", err)
		os.Exit(2)
	}
	allowlist, err := os.ReadFile(allowlistFileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "packagestate:", err)
		os.Exit(2)
	}
	allowed := strings.Fields(string(allowlist))
	failed := false
	for _, variable := range variables {
		if !slices.Contains(allowed, variable) {
			fmt.Println("package variable with state, put it in the state struct of a run, see docs/RunState.md:", variable)
			failed = true
		}
	}
	for _, variable := range allowed {
		if !slices.Contains(variables, variable) {
			fmt.Println("removed or no longer state, take it out of "+allowlistFileName+":", variable)
			failed = true
		}
	}
	fmt.Println(len(variables), "package variables of the core, the runtime and the libraries hold state")
	if failed {
		os.Exit(1)
	}
}
