package suite

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JSLEEKR/mcptest/internal/protocol"
	"github.com/JSLEEKR/mcptest/internal/runner"
	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

// ToolsSuite tests MCP tools functionality.
type ToolsSuite struct {
	client *mcptest.Client
}

// NewToolsSuite creates a new tools test suite.
func NewToolsSuite(client *mcptest.Client) *ToolsSuite {
	return &ToolsSuite{client: client}
}

// Name returns the suite name.
func (s *ToolsSuite) Name() string { return "tools" }

// Run executes all tools tests.
func (s *ToolsSuite) Run(ctx context.Context) runner.SuiteResult {
	start := time.Now()
	result := runner.SuiteResult{Name: s.Name()}

	caps := s.client.Capabilities()
	if caps == nil || caps.Capabilities.Tools == nil {
		result.Results = append(result.Results, runner.TestResult{
			Suite:   "tools",
			Name:    "tools capability",
			Status:  runner.StatusSkip,
			Message: "server does not declare tools capability",
		})
		result.Duration = time.Since(start)
		return result
	}

	// Run tools tests.
	tests := []struct {
		name string
		fn   func(ctx context.Context) runner.TestResult
	}{
		{"tools/list returns valid response", s.testToolsList},
		{"tools have required fields", s.testToolFields},
		{"tools have valid input schemas", s.testToolSchemas},
		{"tools/call with valid tool", s.testToolCall},
		{"tools/call with unknown tool returns error", s.testUnknownTool},
		{"tools/call result has valid content", s.testToolCallContent},
	}

	for _, t := range tests {
		result.Results = append(result.Results, t.fn(ctx))
	}

	result.Duration = time.Since(start)
	return result
}

func (s *ToolsSuite) testToolsList(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools/list returns valid response"}

	tools, err := s.client.ListTools(ctx)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = err.Error()
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("found %d tools", len(tools.Tools))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ToolsSuite) testToolFields(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools have required fields"}

	tools, err := s.client.ListTools(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools registered"
		r.Duration = time.Since(start)
		return r
	}

	var allErrors []string
	for _, tool := range tools.Tools {
		if tool.Name == "" {
			allErrors = append(allErrors, "tool has empty name")
		}
	}

	if len(allErrors) > 0 {
		r.Status = runner.StatusFail
		r.Message = allErrors[0]
		r.Details = allErrors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("all %d tools have required fields", len(tools.Tools))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ToolsSuite) testToolSchemas(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools have valid input schemas"}

	tools, err := s.client.ListTools(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools registered"
		r.Duration = time.Since(start)
		return r
	}

	var allErrors []string
	for _, tool := range tools.Tools {
		errors := protocol.ValidateTool(tool)
		allErrors = append(allErrors, errors...)
	}

	if len(allErrors) > 0 {
		r.Status = runner.StatusFail
		r.Message = allErrors[0]
		r.Details = allErrors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("all %d tools have valid schemas", len(tools.Tools))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ToolsSuite) testToolCall(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools/call with valid tool"}

	tools, err := s.client.ListTools(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools registered"
		r.Duration = time.Since(start)
		return r
	}

	// Try calling the first tool with minimal arguments.
	tool := tools.Tools[0]
	args := buildMinimalArgs(tool.InputSchema)

	result, err := s.client.CallTool(ctx, tool.Name, args)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("calling tool %q: %s", tool.Name, err.Error())
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("tool %q returned %d content items", tool.Name, len(result.Content))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ToolsSuite) testUnknownTool(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools/call with unknown tool returns error"}

	_, err := s.client.CallTool(ctx, "__nonexistent_tool_12345__", nil)
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "correctly returned error for unknown tool"
	} else {
		r.Status = runner.StatusFail
		r.Message = "expected error for unknown tool, got success"
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ToolsSuite) testToolCallContent(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "tools", Name: "tools/call result has valid content"}

	tools, err := s.client.ListTools(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools registered"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	args := buildMinimalArgs(tool.InputSchema)

	result, err := s.client.CallTool(ctx, tool.Name, args)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	errors := protocol.ValidateToolCallResult(result)
	if len(errors) > 0 {
		r.Status = runner.StatusFail
		r.Message = errors[0]
		r.Details = errors
	} else {
		r.Status = runner.StatusPass
		r.Message = "tool call result content is valid"
	}

	r.Duration = time.Since(start)
	return r
}

// buildMinimalArgs attempts to build minimal valid arguments from a JSON Schema.
func buildMinimalArgs(schema json.RawMessage) map[string]interface{} {
	if len(schema) == 0 {
		return map[string]interface{}{}
	}

	var s map[string]interface{}
	if err := json.Unmarshal(schema, &s); err != nil {
		return map[string]interface{}{}
	}

	args := map[string]interface{}{}

	props, ok := s["properties"].(map[string]interface{})
	if !ok {
		return args
	}

	required := map[string]bool{}
	if req, ok := s["required"].([]interface{}); ok {
		for _, r := range req {
			if name, ok := r.(string); ok {
				required[name] = true
			}
		}
	}

	for name, propVal := range props {
		if !required[name] {
			continue
		}
		prop, ok := propVal.(map[string]interface{})
		if !ok {
			continue
		}

		switch prop["type"] {
		case "string":
			args[name] = "test"
		case "number", "integer":
			args[name] = 0
		case "boolean":
			args[name] = false
		case "array":
			args[name] = []interface{}{}
		case "object":
			args[name] = map[string]interface{}{}
		default:
			args[name] = "test"
		}
	}

	return args
}
