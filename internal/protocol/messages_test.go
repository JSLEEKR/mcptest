package protocol

import (
	"encoding/json"
	"testing"
)

func TestInitializeParamsMarshal(t *testing.T) {
	params := InitializeParams{
		ProtocolVersion: MCPProtocolVersion,
		Capabilities: ClientCaps{
			Roots: &RootsCap{ListChanged: true},
		},
		ClientInfo: Implementation{
			Name:    "mcptest",
			Version: "1.0.0",
		},
	}

	data, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["protocolVersion"] != MCPProtocolVersion {
		t.Errorf("expected protocolVersion %q, got %v", MCPProtocolVersion, parsed["protocolVersion"])
	}

	clientInfo := parsed["clientInfo"].(map[string]interface{})
	if clientInfo["name"] != "mcptest" {
		t.Errorf("expected clientInfo.name 'mcptest', got %v", clientInfo["name"])
	}
}

func TestInitializeResultUnmarshal(t *testing.T) {
	input := `{
		"protocolVersion": "2024-11-05",
		"capabilities": {
			"tools": {"listChanged": true},
			"resources": {"subscribe": false},
			"prompts": {}
		},
		"serverInfo": {
			"name": "test-server",
			"version": "0.1.0"
		}
	}`

	var result InitializeResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	if result.ProtocolVersion != "2024-11-05" {
		t.Errorf("expected protocolVersion '2024-11-05', got %q", result.ProtocolVersion)
	}
	if result.ServerInfo.Name != "test-server" {
		t.Errorf("expected serverInfo.name 'test-server', got %q", result.ServerInfo.Name)
	}
	if result.Capabilities.Tools == nil {
		t.Error("expected tools capability")
	}
	if result.Capabilities.Resources == nil {
		t.Error("expected resources capability")
	}
	if result.Capabilities.Prompts == nil {
		t.Error("expected prompts capability")
	}
}

func TestToolUnmarshal(t *testing.T) {
	input := `{
		"name": "calculator",
		"description": "Performs calculations",
		"inputSchema": {
			"type": "object",
			"properties": {
				"expression": {"type": "string"}
			},
			"required": ["expression"]
		}
	}`

	var tool Tool
	if err := json.Unmarshal([]byte(input), &tool); err != nil {
		t.Fatal(err)
	}

	if tool.Name != "calculator" {
		t.Errorf("expected name 'calculator', got %q", tool.Name)
	}
	if tool.Description != "Performs calculations" {
		t.Errorf("expected description, got %q", tool.Description)
	}
	if len(tool.InputSchema) == 0 {
		t.Error("expected inputSchema")
	}
}

func TestToolsListResultUnmarshal(t *testing.T) {
	input := `{
		"tools": [
			{"name": "tool1", "inputSchema": {"type": "object"}},
			{"name": "tool2", "inputSchema": {"type": "object"}}
		]
	}`

	var result ToolsListResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	if len(result.Tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(result.Tools))
	}
}

func TestToolCallParamsMarshal(t *testing.T) {
	params := ToolCallParams{
		Name: "echo",
		Arguments: map[string]interface{}{
			"message": "hello",
		},
	}

	data, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["name"] != "echo" {
		t.Errorf("expected name 'echo', got %v", parsed["name"])
	}
}

func TestToolCallResultUnmarshal(t *testing.T) {
	input := `{
		"content": [
			{"type": "text", "text": "hello world"}
		],
		"isError": false
	}`

	var result ToolCallResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	if len(result.Content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(result.Content))
	}
	if result.Content[0].Type != "text" {
		t.Errorf("expected type 'text', got %q", result.Content[0].Type)
	}
	if result.Content[0].Text != "hello world" {
		t.Errorf("expected text 'hello world', got %q", result.Content[0].Text)
	}
	if result.IsError {
		t.Error("expected isError false")
	}
}

func TestResourceUnmarshal(t *testing.T) {
	input := `{
		"uri": "file:///test.txt",
		"name": "test file",
		"description": "A test file",
		"mimeType": "text/plain"
	}`

	var res Resource
	if err := json.Unmarshal([]byte(input), &res); err != nil {
		t.Fatal(err)
	}

	if res.URI != "file:///test.txt" {
		t.Errorf("expected URI 'file:///test.txt', got %q", res.URI)
	}
	if res.Name != "test file" {
		t.Errorf("expected name 'test file', got %q", res.Name)
	}
	if res.MIMEType != "text/plain" {
		t.Errorf("expected mimeType 'text/plain', got %q", res.MIMEType)
	}
}

func TestResourceReadResultUnmarshal(t *testing.T) {
	input := `{
		"contents": [
			{"uri": "file:///test.txt", "mimeType": "text/plain", "text": "hello"}
		]
	}`

	var result ResourceReadResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	if len(result.Contents) != 1 {
		t.Fatalf("expected 1 content, got %d", len(result.Contents))
	}
	if result.Contents[0].Text != "hello" {
		t.Errorf("expected text 'hello', got %q", result.Contents[0].Text)
	}
}

func TestPromptUnmarshal(t *testing.T) {
	input := `{
		"name": "greet",
		"description": "A greeting prompt",
		"arguments": [
			{"name": "name", "description": "Person's name", "required": true}
		]
	}`

	var prompt Prompt
	if err := json.Unmarshal([]byte(input), &prompt); err != nil {
		t.Fatal(err)
	}

	if prompt.Name != "greet" {
		t.Errorf("expected name 'greet', got %q", prompt.Name)
	}
	if len(prompt.Arguments) != 1 {
		t.Fatalf("expected 1 argument, got %d", len(prompt.Arguments))
	}
	if !prompt.Arguments[0].Required {
		t.Error("expected argument to be required")
	}
}

func TestPromptGetResultUnmarshal(t *testing.T) {
	input := `{
		"description": "A greeting",
		"messages": [
			{"role": "user", "content": {"type": "text", "text": "Hello"}}
		]
	}`

	var result PromptGetResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}

	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(result.Messages))
	}
	if result.Messages[0].Role != "user" {
		t.Errorf("expected role 'user', got %q", result.Messages[0].Role)
	}
}

func TestContentTypes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		cType string
	}{
		{"text content", `{"type":"text","text":"hello"}`, "text"},
		{"image content", `{"type":"image","data":"base64...","mimeType":"image/png"}`, "image"},
		{"resource content", `{"type":"resource","uri":"file:///test"}`, "resource"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Content
			if err := json.Unmarshal([]byte(tt.input), &c); err != nil {
				t.Fatal(err)
			}
			if c.Type != tt.cType {
				t.Errorf("expected type %q, got %q", tt.cType, c.Type)
			}
		})
	}
}

func TestMCPProtocolVersion(t *testing.T) {
	if MCPProtocolVersion != "2024-11-05" {
		t.Errorf("expected MCPProtocolVersion '2024-11-05', got %q", MCPProtocolVersion)
	}
}

func TestServerCapsAllNil(t *testing.T) {
	input := `{}`
	var caps ServerCaps
	if err := json.Unmarshal([]byte(input), &caps); err != nil {
		t.Fatal(err)
	}
	if caps.Tools != nil {
		t.Error("expected tools nil")
	}
	if caps.Resources != nil {
		t.Error("expected resources nil")
	}
	if caps.Prompts != nil {
		t.Error("expected prompts nil")
	}
}

func TestToolsListResultWithCursor(t *testing.T) {
	input := `{"tools": [], "nextCursor": "abc123"}`
	var result ToolsListResult
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}
	if result.Cursor != "abc123" {
		t.Errorf("expected cursor 'abc123', got %q", result.Cursor)
	}
}

func TestPromptMessageMarshal(t *testing.T) {
	msg := PromptMessage{
		Role: "assistant",
		Content: Content{
			Type: "text",
			Text: "Hello!",
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["role"] != "assistant" {
		t.Errorf("expected role 'assistant', got %v", parsed["role"])
	}
}
