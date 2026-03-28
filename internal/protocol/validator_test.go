package protocol

import (
	"encoding/json"
	"testing"
)

func TestValidateInitializeResult(t *testing.T) {
	tests := []struct {
		name      string
		result    InitializeResult
		wantCount int
	}{
		{
			"valid result",
			InitializeResult{
				ProtocolVersion: "2024-11-05",
				ServerInfo:      Implementation{Name: "test", Version: "1.0"},
			},
			0,
		},
		{
			"missing protocol version",
			InitializeResult{
				ServerInfo: Implementation{Name: "test", Version: "1.0"},
			},
			1,
		},
		{
			"missing server name",
			InitializeResult{
				ProtocolVersion: "2024-11-05",
				ServerInfo:      Implementation{Version: "1.0"},
			},
			1,
		},
		{
			"missing server version",
			InitializeResult{
				ProtocolVersion: "2024-11-05",
				ServerInfo:      Implementation{Name: "test"},
			},
			1,
		},
		{
			"all missing",
			InitializeResult{},
			3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateInitializeResult(&tt.result)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidateTool(t *testing.T) {
	tests := []struct {
		name      string
		tool      Tool
		wantCount int
	}{
		{
			"valid tool",
			Tool{
				Name:        "echo",
				InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
			},
			0,
		},
		{
			"missing name",
			Tool{
				InputSchema: json.RawMessage(`{"type": "object"}`),
			},
			1,
		},
		{
			"missing schema",
			Tool{Name: "echo"},
			1,
		},
		{
			"invalid schema json",
			Tool{
				Name:        "echo",
				InputSchema: json.RawMessage(`not json`),
			},
			1,
		},
		{
			"schema wrong type",
			Tool{
				Name:        "echo",
				InputSchema: json.RawMessage(`{"type": "string"}`),
			},
			1,
		},
		{
			"schema no type field",
			Tool{
				Name:        "echo",
				InputSchema: json.RawMessage(`{"properties": {}}`),
			},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateTool(tt.tool)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidateResource(t *testing.T) {
	tests := []struct {
		name      string
		res       Resource
		wantCount int
	}{
		{
			"valid resource",
			Resource{URI: "file:///test.txt", Name: "test"},
			0,
		},
		{
			"missing URI",
			Resource{Name: "test"},
			1,
		},
		{
			"missing name",
			Resource{URI: "file:///test.txt"},
			1,
		},
		{
			"all missing",
			Resource{},
			2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateResource(tt.res)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidatePrompt(t *testing.T) {
	tests := []struct {
		name      string
		prompt    Prompt
		wantCount int
	}{
		{
			"valid prompt",
			Prompt{Name: "greet"},
			0,
		},
		{
			"missing name",
			Prompt{},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidatePrompt(tt.prompt)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidateContent(t *testing.T) {
	tests := []struct {
		name      string
		content   Content
		wantCount int
	}{
		{
			"valid text",
			Content{Type: "text", Text: "hello"},
			0,
		},
		{
			"valid text empty",
			Content{Type: "text"},
			0,
		},
		{
			"valid image",
			Content{Type: "image", Data: "base64...", MIMEType: "image/png"},
			0,
		},
		{
			"image missing data",
			Content{Type: "image", MIMEType: "image/png"},
			1,
		},
		{
			"image missing mimetype",
			Content{Type: "image", Data: "base64..."},
			1,
		},
		{
			"valid resource",
			Content{Type: "resource", URI: "file:///test"},
			0,
		},
		{
			"resource missing uri",
			Content{Type: "resource"},
			1,
		},
		{
			"unknown type",
			Content{Type: "video"},
			1,
		},
		{
			"empty type",
			Content{},
			2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateContent(tt.content)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidateToolCallResult(t *testing.T) {
	tests := []struct {
		name      string
		result    ToolCallResult
		wantCount int
	}{
		{
			"valid result with content",
			ToolCallResult{
				Content: []Content{{Type: "text", Text: "ok"}},
			},
			0,
		},
		{
			"valid error result",
			ToolCallResult{
				IsError: true,
				Content: []Content{{Type: "text", Text: "error"}},
			},
			0,
		},
		{
			"empty content no error",
			ToolCallResult{},
			1,
		},
		{
			"empty content with error flag",
			ToolCallResult{IsError: true},
			0,
		},
		{
			"invalid content item",
			ToolCallResult{
				Content: []Content{{Type: "unknown"}},
			},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateToolCallResult(&tt.result)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidatePromptMessage(t *testing.T) {
	tests := []struct {
		name      string
		msg       PromptMessage
		wantCount int
	}{
		{
			"valid user message",
			PromptMessage{Role: "user", Content: Content{Type: "text", Text: "hi"}},
			0,
		},
		{
			"valid assistant message",
			PromptMessage{Role: "assistant", Content: Content{Type: "text", Text: "hi"}},
			0,
		},
		{
			"missing role",
			PromptMessage{Content: Content{Type: "text"}},
			2,
		},
		{
			"invalid role",
			PromptMessage{Role: "system", Content: Content{Type: "text"}},
			1,
		},
		{
			"invalid content",
			PromptMessage{Role: "user", Content: Content{Type: "unknown"}},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidatePromptMessage(tt.msg)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}
