package mcptest

import (
	"encoding/json"
	"testing"

	"github.com/JSLEEKR/mcptest/internal/protocol"
)

func TestAssertResponseValid(t *testing.T) {
	valid := &protocol.Response{
		JSONRPC: "2.0",
		ID:      float64(1),
		Result:  json.RawMessage(`{}`),
	}
	errors := AssertResponseValid(valid)
	if len(errors) != 0 {
		t.Errorf("expected 0 errors, got %d: %v", len(errors), errors)
	}

	invalid := &protocol.Response{
		JSONRPC: "1.0",
		ID:      nil,
	}
	errors = AssertResponseValid(invalid)
	if len(errors) == 0 {
		t.Error("expected errors for invalid response")
	}
}

func TestAssertNoError(t *testing.T) {
	success := &protocol.Response{
		Result: json.RawMessage(`{}`),
	}
	if err := AssertNoError(success); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	errResp := &protocol.Response{
		Error: &protocol.RPCError{Code: -1, Message: "fail"},
	}
	if err := AssertNoError(errResp); err == nil {
		t.Error("expected error")
	}
}

func TestAssertHasError(t *testing.T) {
	errResp := &protocol.Response{
		Error: &protocol.RPCError{Code: -1, Message: "fail"},
	}
	if err := AssertHasError(errResp); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	success := &protocol.Response{
		Result: json.RawMessage(`{}`),
	}
	if err := AssertHasError(success); err == nil {
		t.Error("expected error")
	}
}

func TestAssertErrorCode(t *testing.T) {
	resp := &protocol.Response{
		Error: &protocol.RPCError{Code: -32601, Message: "not found"},
	}

	if err := AssertErrorCode(resp, -32601); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertErrorCode(resp, -32600); err == nil {
		t.Error("expected error for wrong code")
	}

	success := &protocol.Response{Result: json.RawMessage(`{}`)}
	if err := AssertErrorCode(success, -32601); err == nil {
		t.Error("expected error for success response")
	}
}

func TestAssertToolExists(t *testing.T) {
	tools := []protocol.Tool{
		{Name: "echo"},
		{Name: "add"},
	}

	if err := AssertToolExists(tools, "echo"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertToolExists(tools, "add"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertToolExists(tools, "missing"); err == nil {
		t.Error("expected error for missing tool")
	}
	if err := AssertToolExists(nil, "echo"); err == nil {
		t.Error("expected error for empty tools")
	}
}

func TestAssertToolHasSchema(t *testing.T) {
	valid := protocol.Tool{
		Name:        "echo",
		InputSchema: json.RawMessage(`{"type": "object"}`),
	}
	errors := AssertToolHasSchema(valid)
	if len(errors) != 0 {
		t.Errorf("expected 0 errors, got %d: %v", len(errors), errors)
	}

	invalid := protocol.Tool{Name: "bad"}
	errors = AssertToolHasSchema(invalid)
	if len(errors) == 0 {
		t.Error("expected errors for missing schema")
	}
}

func TestAssertContentContains(t *testing.T) {
	result := &protocol.ToolCallResult{
		Content: []protocol.Content{
			{Type: "text", Text: "hello world"},
		},
	}

	if err := AssertContentContains(result, "hello"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertContentContains(result, "world"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertContentContains(result, "missing"); err == nil {
		t.Error("expected error for missing content")
	}
}

func TestAssertContentEquals(t *testing.T) {
	result := &protocol.ToolCallResult{
		Content: []protocol.Content{
			{Type: "text", Text: "hello"},
		},
	}

	if err := AssertContentEquals(result, "hello"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertContentEquals(result, "hello world"); err == nil {
		t.Error("expected error for partial match")
	}
}

func TestAssertResourceExists(t *testing.T) {
	resources := []protocol.Resource{
		{URI: "file:///a.txt", Name: "a"},
		{URI: "file:///b.txt", Name: "b"},
	}

	if err := AssertResourceExists(resources, "file:///a.txt"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertResourceExists(resources, "file:///missing"); err == nil {
		t.Error("expected error for missing resource")
	}
}

func TestAssertPromptExists(t *testing.T) {
	prompts := []protocol.Prompt{
		{Name: "greet"},
		{Name: "summarize"},
	}

	if err := AssertPromptExists(prompts, "greet"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertPromptExists(prompts, "missing"); err == nil {
		t.Error("expected error for missing prompt")
	}
}

func TestAssertJSONContains(t *testing.T) {
	raw := json.RawMessage(`{"key": "value", "count": 42}`)

	if err := AssertJSONContains(raw, "key", "value"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertJSONContains(raw, "count", 42); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := AssertJSONContains(raw, "missing", "x"); err == nil {
		t.Error("expected error for missing key")
	}
	if err := AssertJSONContains(raw, "key", "wrong"); err == nil {
		t.Error("expected error for wrong value")
	}
}

func TestAssertJSONContainsInvalid(t *testing.T) {
	raw := json.RawMessage(`not json`)
	if err := AssertJSONContains(raw, "key", "value"); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestAssertionError(t *testing.T) {
	e := &AssertionError{
		Field:    "test",
		Expected: "a",
		Actual:   "b",
	}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty error message")
	}
}

func TestAssertContentContainsNonTextContent(t *testing.T) {
	result := &protocol.ToolCallResult{
		Content: []protocol.Content{
			{Type: "image", Data: "base64..."},
		},
	}

	if err := AssertContentContains(result, "anything"); err == nil {
		t.Error("expected error when no text content")
	}
}

func TestAssertContentEqualsMultipleContent(t *testing.T) {
	result := &protocol.ToolCallResult{
		Content: []protocol.Content{
			{Type: "text", Text: "first"},
			{Type: "text", Text: "second"},
		},
	}

	if err := AssertContentEquals(result, "second"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
