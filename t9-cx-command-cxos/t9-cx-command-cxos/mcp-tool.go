package cxos

// mcpTool describes one tool in the answer to tools/list.
type mcpTool struct {
	MCPToolName            string         `json:"name"`
	MCPToolDescriptionText string         `json:"description"`
	MCPToolInputSchema     map[string]any `json:"inputSchema"`
}
