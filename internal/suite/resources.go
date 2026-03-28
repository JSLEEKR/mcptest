package suite

import (
	"context"
	"fmt"
	"time"

	"github.com/JSLEEKR/mcptest/internal/protocol"
	"github.com/JSLEEKR/mcptest/internal/runner"
	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

// ResourcesSuite tests MCP resources functionality.
type ResourcesSuite struct {
	client *mcptest.Client
}

// NewResourcesSuite creates a new resources test suite.
func NewResourcesSuite(client *mcptest.Client) *ResourcesSuite {
	return &ResourcesSuite{client: client}
}

// Name returns the suite name.
func (s *ResourcesSuite) Name() string { return "resources" }

// Run executes all resources tests.
func (s *ResourcesSuite) Run(ctx context.Context) runner.SuiteResult {
	start := time.Now()
	result := runner.SuiteResult{Name: s.Name()}

	caps := s.client.Capabilities()
	if caps == nil || caps.Capabilities.Resources == nil {
		result.Results = append(result.Results, runner.TestResult{
			Suite:   "resources",
			Name:    "resources capability",
			Status:  runner.StatusSkip,
			Message: "server does not declare resources capability",
		})
		result.Duration = time.Since(start)
		return result
	}

	tests := []struct {
		name string
		fn   func(ctx context.Context) runner.TestResult
	}{
		{"resources/list returns valid response", s.testResourcesList},
		{"resources have required fields", s.testResourceFields},
		{"resources/read returns content", s.testResourceRead},
		{"resources/read with invalid URI returns error", s.testInvalidURI},
	}

	for _, t := range tests {
		result.Results = append(result.Results, t.fn(ctx))
	}

	result.Duration = time.Since(start)
	return result
}

func (s *ResourcesSuite) testResourcesList(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "resources", Name: "resources/list returns valid response"}

	resources, err := s.client.ListResources(ctx)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = err.Error()
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("found %d resources", len(resources.Resources))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ResourcesSuite) testResourceFields(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "resources", Name: "resources have required fields"}

	resources, err := s.client.ListResources(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(resources.Resources) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no resources registered"
		r.Duration = time.Since(start)
		return r
	}

	var allErrors []string
	for _, res := range resources.Resources {
		errors := protocol.ValidateResource(res)
		allErrors = append(allErrors, errors...)
	}

	if len(allErrors) > 0 {
		r.Status = runner.StatusFail
		r.Message = allErrors[0]
		r.Details = allErrors
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("all %d resources have required fields", len(resources.Resources))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ResourcesSuite) testResourceRead(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "resources", Name: "resources/read returns content"}

	resources, err := s.client.ListResources(ctx)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	if len(resources.Resources) == 0 {
		r.Status = runner.StatusSkip
		r.Message = "no resources registered"
		r.Duration = time.Since(start)
		return r
	}

	// Read the first resource.
	res := resources.Resources[0]
	result, err := s.client.ReadResource(ctx, res.URI)
	if err != nil {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("reading resource %q: %s", res.URI, err.Error())
	} else if len(result.Contents) == 0 {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("resource %q returned empty contents", res.URI)
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("resource %q returned %d content items", res.URI, len(result.Contents))
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ResourcesSuite) testInvalidURI(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "resources", Name: "resources/read with invalid URI returns error"}

	_, err := s.client.ReadResource(ctx, "mcptest://nonexistent/resource/12345")
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "correctly returned error for invalid URI"
	} else {
		r.Status = runner.StatusFail
		r.Message = "expected error for invalid URI, got success"
	}

	r.Duration = time.Since(start)
	return r
}
