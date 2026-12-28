package cxos

// mcpError is the error object of a JSON-RPC 2.0 answer.
type mcpError struct {
	MCPErrorCode            int    `json:"code"`
	MCPErrorDescriptionText string `json:"message"`
}
