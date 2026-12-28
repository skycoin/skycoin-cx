package cxos

// mcpToolArguments are the arguments a tools/call passes to a cxos tool.
type mcpToolArguments struct {
	MCPToolArgumentsSourceText      string   `json:"source,omitempty"`
	MCPToolArgumentsSourcePathTexts []string `json:"sources,omitempty"`
	MCPToolArgumentsProgram         []string `json:"arguments,omitempty"`
	MCPToolArgumentsEnableText      string   `json:"enable,omitempty"`
	MCPToolArgumentsWaitSeconds     int      `json:"wait_seconds,omitempty"`
	MCPToolArgumentsIdentifier      string   `json:"id,omitempty"`
}
