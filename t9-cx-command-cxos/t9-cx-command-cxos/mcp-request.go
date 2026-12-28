package cxos

import "encoding/json"

// mcpRequest is one JSON-RPC 2.0 request of the Model Context Protocol.
type mcpRequest struct {
	MCPRequestVersionText string          `json:"jsonrpc"`
	MCPRequestIdentifier  json.RawMessage `json:"id,omitempty"`
	MCPRequestMethodText  string          `json:"method"`
	MCPRequestParameters  json.RawMessage `json:"params,omitempty"`
}
