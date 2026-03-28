package suite

import (
	"context"
	"fmt"
	"time"

	"github.com/JSLEEKR/mcptest/internal/protocol"
	"github.com/JSLEEKR/mcptest/internal/runner"
	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

// PromptsSuite tests MCP prompts functionality.
type PromptsSuite struct {
	client *mcptest.Client
}

// NewPromptsSuite creates a new prompts test suite.
func NewPromptsSuite(client *mcptest.Client) *PromptsSuite {
	return &PromptsSuite{client: client}
}

// Name returns the suite name.
func (s *PromptsSuite) Name() string { return "prompts" }

// Run executes all prompts tests.
func (s *PromptsSuite) Run(ctx context.Context) runner.SuiteResult {
	start := time.Now()
	result := runner.SuiteResult{Name: s.Name()}

	caps := s.client.Capabilities()
	if caps == nil || caps.Capabilities.Prompts == nil {
		result.Results = append(result.Results, runner.TestResult{
			Suite:   "prompts",
			Name:    "prompts capability",
			Status:  runner.StatusSkip,
			Message: "server does not declare prompts capability",
		})
		result.Duration = time.Since(start)
		return result
	}

	tests := []struct {
		name string
		fn   func(ctx context.Context) runner.TestResult
	}{
		{"prompts/list returns valid response", s.testPromptsList},
		{"prompts have required fields", s.testPromptFields},
		{"prompts/get returns messages", s.testPromptGet},
		{"prompts/get with unknown prompt returns error", s.testUnknownPrompt},
		{"prompt messages have valid roles", s.testPromptMessageRoles},
	}

	for _, t := range tests {
		result.Results = append(result.Results, t.fn(ctx))
	}

	result.Duration = time.Since(start)
	return result
}

func (s *PromptsSuite) testPromptsList(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "prompts", Name: "prompts/list returns valid response"}

	prompts, err := s.client.ListPrompts(ctx)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = err.Error()
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("found %d prompts", len(prompts.Prompts))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *PromptsSuite) testPromptFields(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "prompts", Name: "prompts have required fields"}

	prompts, err := s.client.ListPrompts(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(prompts.Prompts) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no prompts registered"
		r.Duration = time.Since(start)
		return r
	}

	var allErrors []string
	for _, p := range prompts.Prompts {
		errors := protocol.ValidatePrompt(p)
		allErrors = append(allErrors, errors...)
	}

	if len(allErrors) > 0 {
		r.Status = runner.StatusFail
		r.Message = allErrors[0]
		r.Details = allErrors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("all %d prompts have required fields", len(prompts.Prompts))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *PromptsSuite) testPromptGet(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "prompts", Name: "prompts/get returns messages"}

	prompts, err := s.client.ListPrompts(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(prompts.Prompts) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no prompts registered"
		r.Duration = time.Since(start)
		return r
	}

	// Get the first prompt.
	prompt := prompts.Prompts[0]
	args := buildMinimalPromptArgs(prompt)

	result, err := s.client.GetPrompt(ctx, prompt.Name, args)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("getting prompt %q: %s", prompt.Name, err.Error())
	} else if len(result.Messages) == 0 {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("prompt %q returned no messages", prompt.Name)
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("prompt %q returned %d messages", prompt.Name, len(result.Messages))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *PromptsSuite) testUnknownPrompt(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "prompts", Name: "prompts/get with unknown prompt returns error"}

	_, err := s.client.GetPrompt(ctx, "__nonexistent_prompt_12345__", nil)
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "correctly returned error for unknown prompt"
	} else {
		r.Status = runner.StatusFail
		r.Message = "expected error for unknown prompt, got success"
	}

	r.Duration = time.Since(start)
	return r
}

func (s *PromptsSuite) testPromptMessageRoles(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "prompts", Name: "prompt messages have valid roles"}

	prompts, err := s.client.ListPrompts(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(prompts.Prompts) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no prompts registered"
		r.Duration = time.Since(start)
		return r
	}

	prompt := prompts.Prompts[0]
	args := buildMinimalPromptArgs(prompt)

	result, err := s.client.GetPrompt(ctx, prompt.Name, args)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	var allErrors []string
	for i, msg := range result.Messages {
		errors := protocol.ValidatePromptMessage(msg)
		for _, e := range errors {
			allErrors = append(allErrors, fmt.Sprintf("message[%d]: %s", i, e))
		}
	}

	if len(allErrors) > 0 {
		r.Status = runner.StatusFail
		r.Message = allErrors[0]
		r.Details = allErrors
	} else {
		r.Status = runner.StatusPass
		r.Message = "all prompt messages have valid roles"
	}

	r.Duration = time.Since(start)
	return r
}

func buildMinimalPromptArgs(prompt protocol.Prompt) map[string]string {
	args := map[string]string{}
	for _, arg := range prompt.Arguments {
		if arg.Required {
			args[arg.Name] = "test"
		}
	}
	return args
}
