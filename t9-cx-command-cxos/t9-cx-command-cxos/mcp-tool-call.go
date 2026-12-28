package cxos

import "encoding/json"

// mcpToolCall is the params of a tools/call request.
type mcpToolCall struct {
	MCPToolCallName      string          `json:"name"`
	MCPToolCallArguments json.RawMessage `json:"arguments,omitempty"`
}
