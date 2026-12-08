package hostpath

// SandboxRoot is the host directory that the file opcodes of a running
// program are confined to, from cx --sandbox. The zero value is the working
// directory of the process.
type SandboxRoot struct {
	rootText string
}

// SandboxRootNew validates rootText as a host path. An empty rootText is the
// working directory.
func SandboxRootNew(rootText string) (SandboxRoot, error) {
	if rootText == "" {
		return SandboxRoot{}, nil
	}
	if refusal := pathTextCheck(rootText); refusal != nil {
		return SandboxRoot{}, refusal
	}
	return SandboxRoot{rootText: rootText}, nil
}

// Text returns the directory as given, or "." for the working directory.
func (sandboxRoot SandboxRoot) Text() string {
	if sandboxRoot.rootText == "" {
		return "."
	}
	return sandboxRoot.rootText
}
