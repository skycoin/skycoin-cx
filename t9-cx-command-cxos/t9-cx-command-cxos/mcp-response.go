package cxos

import "encoding/json"

// mcpResponse is the JSON-RPC 2.0 answer to an mcpRequest.
type mcpResponse struct {
	MCPResponseVersionText string          `json:"jsonrpc"`
	MCPResponseIdentifier  json.RawMessage `json:"id"`
	MCPResponseResult      any             `json:"result,omitempty"`
	MCPResponseError       *mcpError       `json:"error,omitempty"`
}
