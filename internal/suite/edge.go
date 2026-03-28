package suite

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/JSLEEKR/mcptest/internal/runner"
	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

// EdgeSuite tests edge cases and error handling.
type EdgeSuite struct {
	client *mcptest.Client
}

// NewEdgeSuite creates a new edge case test suite.
func NewEdgeSuite(client *mcptest.Client) *EdgeSuite {
	return &EdgeSuite{client: client}
}

// Name returns the suite name.
func (s *EdgeSuite) Name() string { return "edge" }

// Run executes all edge case tests.
func (s *EdgeSuite) Run(ctx context.Context) runner.SuiteResult {
	start := time.Now()
	result := runner.SuiteResult{Name: s.Name()}

	tests := []struct {
		name string
		fn   func(ctx context.Context) runner.TestResult
	}{
		{"concurrent tool calls", s.testConcurrent},
		{"large payload handling", s.testLargePayload},
		{"unicode handling", s.testUnicode},
		{"empty arguments", s.testEmptyArgs},
		{"rapid sequential calls", s.testRapidCalls},
		{"special characters in tool name", s.testSpecialChars},
	}

	for _, t := range tests {
		result.Results = append(result.Results, t.fn(ctx))
	}

	result.Duration = time.Since(start)
	return result
}

func (s *EdgeSuite) testConcurrent(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "concurrent tool calls"}

	tools, err := s.client.ListTools(ctx)
	if err != nil || len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools available for concurrent testing"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	args := buildMinimalArgs(tool.InputSchema)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var errors []string
	concurrency := 5

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := s.client.CallTool(ctx, tool.Name, args)
			if err != nil {
				mu.Lock()
				errors = append(errors, fmt.Sprintf("call %d: %s", idx, err.Error()))
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if len(errors) > 0 {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("%d/%d concurrent calls failed", len(errors), concurrency)
		r.Details = errors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("%d concurrent calls succeeded", concurrency)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *EdgeSuite) testLargePayload(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "large payload handling"}

	tools, err := s.client.ListTools(ctx)
	if err != nil || len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools available for large payload testing"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	largeValue := mcptest.Fixtures.LargePayload(100 * 1024) // 100KB
	args := map[string]interface{}{
		"input": largeValue,
	}

	_, err = s.client.CallTool(ctx, tool.Name, args)
	if err != nil {
		// Errors are acceptable -- server might reject large payloads.
		r.Status = runner.StatusPass
		r.Message = "server handled large payload (returned error, which is acceptable)"
	} else {
		r.Status = runner.StatusPass
		r.Message = "server processed 100KB payload successfully"
	}

	r.Duration = time.Since(start)
	return r
}

func (s *EdgeSuite) testUnicode(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "unicode handling"}

	tools, err := s.client.ListTools(ctx)
	if err != nil || len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools available for unicode testing"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	unicodeValue := mcptest.Fixtures.UnicodePayload()
	args := map[string]interface{}{
		"input": unicodeValue,
	}

	_, err = s.client.CallTool(ctx, tool.Name, args)
	if err != nil {
		// Check if it's a known error type vs crash.
		if strings.Contains(err.Error(), "timeout") {
			r.Status = runner.StatusFail
			r.Message = "server timed out on unicode input"
		} else {
			r.Status = runner.StatusPass
			r.Message = "server handled unicode payload (returned error, which is acceptable)"
		}
	} else {
		r.Status = runner.StatusPass
		r.Message = "server processed unicode payload successfully"
	}

	r.Duration = time.Since(start)
	return r
}

func (s *EdgeSuite) testEmptyArgs(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "empty arguments"}

	tools, err := s.client.ListTools(ctx)
	if err != nil || len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools available for empty args testing"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	_, err = s.client.CallTool(ctx, tool.Name, map[string]interface{}{})
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "server handled empty arguments (returned error for missing required params)"
	} else {
		r.Status = runner.StatusPass
		r.Message = "server accepted empty arguments"
	}

	r.Duration = time.Since(start)
	return r
}

func (s *EdgeSuite) testRapidCalls(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "rapid sequential calls"}

	tools, err := s.client.ListTools(ctx)
	if err != nil || len(tools.Tools) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no tools available for rapid call testing"
		r.Duration = time.Since(start)
		return r
	}

	tool := tools.Tools[0]
	args := buildMinimalArgs(tool.InputSchema)

	callCount := 20
	var errors []string
	for i := 0; i < callCount; i++ {
		_, err := s.client.CallTool(ctx, tool.Name, args)
		if err != nil {
			errors = append(errors, fmt.Sprintf("call %d: %s", i, err.Error()))
		}
	}

	if len(errors) > 0 {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("%d/%d rapid calls failed", len(errors), callCount)
		r.Details = errors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("%d rapid sequential calls succeeded", callCount)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *EdgeSuite) testSpecialChars(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "edge", Name: "special characters in tool name"}

	_, err := s.client.CallTool(ctx, "tool/with/slashes", nil)
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "server correctly rejected tool name with special characters"
	} else {
		r.Status = runner.StatusPass
		r.Message = "server accepted tool name with special characters"
	}

	r.Duration = time.Since(start)
	return r
}
