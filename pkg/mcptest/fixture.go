package mcptest

import (
	"encoding/json"

	"github.com/JSLEEKR/mcptest/internal/protocol"
)

// Fixtures provides pre-built test data for common MCP testing scenarios.
var Fixtures = struct {
	// ValidInitializeParams returns a valid initialize request params.
	ValidInitializeParams func() protocol.InitializeParams
	// InvalidToolCallParams returns params for calling a non-existent tool.
	InvalidToolCallParams func() protocol.ToolCallParams
	// EmptyToolCallParams returns params with no arguments.
	EmptyToolCallParams func(toolName string) protocol.ToolCallParams
	// LargePayload returns a large string payload for stress testing.
	LargePayload func(sizeBytes int) string
	// UnicodePayload returns a string with various unicode characters.
	UnicodePayload func() string
	// ValidToolSchema returns a valid JSON Schema for a tool's inputSchema.
	ValidToolSchema func() json.RawMessage
}{
	ValidInitializeParams: func() protocol.InitializeParams {
		return protocol.InitializeParams{
			ProtocolVersion: protocol.MCPProtocolVersion,
			Capabilities: protocol.ClientCaps{
				Roots: &protocol.RootsCap{ListChanged: true},
			},
			ClientInfo: protocol.Implementation{
				Name:    "mcptest",
				Version: "1.0.0",
			},
		}
	},
	InvalidToolCallParams: func() protocol.ToolCallParams {
		return protocol.ToolCallParams{
			Name:      "__nonexistent_tool_12345__",
			Arguments: map[string]interface{}{},
		}
	},
	EmptyToolCallParams: func(toolName string) protocol.ToolCallParams {
		return protocol.ToolCallParams{
			Name:      toolName,
			Arguments: map[string]interface{}{},
		}
	},
	LargePayload: func(sizeBytes int) string {
		b := make([]byte, sizeBytes)
		for i := range b {
			b[i] = 'A' + byte(i%26)
		}
		return string(b)
	},
	UnicodePayload: func() string {
		return "Hello \u4e16\u754c \ud55c\uad6d\uc5b4 \U0001f600 \u00e9\u00e8\u00ea \u00fc\u00f6\u00e4 \u043f\u0440\u0438\u0432\u0435\u0442 \u2603\u2764\u2661"
	},
	ValidToolSchema: func() json.RawMessage {
		return json.RawMessage(`{
			"type": "object",
			"properties": {
				"input": {"type": "string", "description": "test input"}
			},
			"required": ["input"]
		}`)
	},
}
