package mcptest

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/JSLEEKR/mcptest/internal/protocol"
)

// AssertionError represents a failed assertion.
type AssertionError struct {
	Field    string
	Expected string
	Actual   string
}

func (e *AssertionError) Error() string {
	return fmt.Sprintf("assertion failed: %s: expected %s, got %s", e.Field, e.Expected, e.Actual)
}

// AssertResponseValid checks that a response is a valid JSON-RPC 2.0 response.
func AssertResponseValid(resp *protocol.Response) []string {
	return protocol.ValidateResponse(resp)
}

// AssertNoError checks that a response has no error.
func AssertNoError(resp *protocol.Response) error {
	if resp.Error != nil {
		return fmt.Errorf("unexpected error: code=%d, message=%s", resp.Error.Code, resp.Error.Message)
	}
	return nil
}

// AssertHasError checks that a response has an error.
func AssertHasError(resp *protocol.Response) error {
	if resp.Error == nil {
		return fmt.Errorf("expected error response, got success")
	}
	return nil
}

// AssertErrorCode checks that a response has a specific error code.
func AssertErrorCode(resp *protocol.Response, code int) error {
	if resp.Error == nil {
		return fmt.Errorf("expected error with code %d, got success", code)
	}
	if resp.Error.Code != code {
		return &AssertionError{
			Field:    "error.code",
			Expected: fmt.Sprintf("%d", code),
			Actual:   fmt.Sprintf("%d", resp.Error.Code),
		}
	}
	return nil
}

// AssertToolExists checks that a tool with the given name exists in the tools list.
func AssertToolExists(tools []protocol.Tool, name string) error {
	for _, t := range tools {
		if t.Name == name {
			return nil
		}
	}
	names := make([]string, len(tools))
	for i, t := range tools {
		names[i] = t.Name
	}
	return fmt.Errorf("tool %q not found in: [%s]", name, strings.Join(names, ", "))
}

// AssertToolHasSchema checks that a tool has a valid input schema.
func AssertToolHasSchema(tool protocol.Tool) []string {
	return protocol.ValidateTool(tool)
}

// AssertContentContains checks that a tool call result contains text matching the expected value.
func AssertContentContains(result *protocol.ToolCallResult, expected string) error {
	for _, c := range result.Content {
		if c.Type == "text" && strings.Contains(c.Text, expected) {
			return nil
		}
	}
	texts := make([]string, 0)
	for _, c := range result.Content {
		if c.Type == "text" {
			texts = append(texts, c.Text)
		}
	}
	return fmt.Errorf("content does not contain %q, got: %v", expected, texts)
}

// AssertContentEquals checks that a tool call result contains text exactly matching expected.
func AssertContentEquals(result *protocol.ToolCallResult, expected string) error {
	for _, c := range result.Content {
		if c.Type == "text" && c.Text == expected {
			return nil
		}
	}
	texts := make([]string, 0)
	for _, c := range result.Content {
		if c.Type == "text" {
			texts = append(texts, c.Text)
		}
	}
	return fmt.Errorf("content does not equal %q, got: %v", expected, texts)
}

// AssertResourceExists checks that a resource with the given URI exists.
func AssertResourceExists(resources []protocol.Resource, uri string) error {
	for _, r := range resources {
		if r.URI == uri {
			return nil
		}
	}
	uris := make([]string, len(resources))
	for i, r := range resources {
		uris[i] = r.URI
	}
	return fmt.Errorf("resource %q not found in: [%s]", uri, strings.Join(uris, ", "))
}

// AssertPromptExists checks that a prompt with the given name exists.
func AssertPromptExists(prompts []protocol.Prompt, name string) error {
	for _, p := range prompts {
		if p.Name == name {
			return nil
		}
	}
	names := make([]string, len(prompts))
	for i, p := range prompts {
		names[i] = p.Name
	}
	return fmt.Errorf("prompt %q not found in: [%s]", name, strings.Join(names, ", "))
}

// AssertJSONContains checks that JSON result contains expected key-value pairs.
func AssertJSONContains(raw json.RawMessage, key string, expected interface{}) error {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("unmarshal result: %w", err)
	}

	actual, ok := m[key]
	if !ok {
		return fmt.Errorf("key %q not found in result", key)
	}

	expectedStr := fmt.Sprintf("%v", expected)
	actualStr := fmt.Sprintf("%v", actual)
	if expectedStr != actualStr {
		return &AssertionError{
			Field:    key,
			Expected: expectedStr,
			Actual:   actualStr,
		}
	}

	return nil
}
