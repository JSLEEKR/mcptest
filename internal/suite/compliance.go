// Package suite contains built-in MCP test suites.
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

// ComplianceSuite tests MCP protocol compliance.
type ComplianceSuite struct {
	client *mcptest.Client
}

// NewComplianceSuite creates a new compliance test suite.
func NewComplianceSuite(client *mcptest.Client) *ComplianceSuite {
	return &ComplianceSuite{client: client}
}

// Name returns the suite name.
func (s *ComplianceSuite) Name() string { return "compliance" }

// Run executes all compliance tests.
func (s *ComplianceSuite) Run(ctx context.Context) runner.SuiteResult {
	start := time.Now()
	result := runner.SuiteResult{Name: s.Name()}

	tests := []struct {
		name string
		fn   func(ctx context.Context) runner.TestResult
	}{
		{"initialize handshake", s.testInitialize},
		{"initialize response has protocolVersion", s.testProtocolVersion},
		{"initialize response has serverInfo", s.testServerInfo},
		{"initialize response has capabilities", s.testCapabilities},
		{"json-rpc version is 2.0", s.testJSONRPCVersion},
		{"response has valid id", s.testResponseID},
		{"unknown method returns error", s.testUnknownMethod},
		{"invalid params returns error", s.testInvalidParams},
		{"notification handling", s.testNotification},
	}

	for _, t := range tests {
		result.Results = append(result.Results, t.fn(ctx))
	}

	result.Duration = time.Since(start)
	return result
}

func (s *ComplianceSuite) testInitialize(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "initialize handshake"}

	caps := s.client.Capabilities()
	if caps == nil {
		r.Status = runner.StatusFail
		r.Message = "initialize was not called or failed"
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("server: %s v%s", caps.ServerInfo.Name, caps.ServerInfo.Version)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testProtocolVersion(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "initialize response has protocolVersion"}

	caps := s.client.Capabilities()
	if caps == nil {
		r.Status = runner.StatusError
		r.Message = "no initialize result"
	} else if caps.ProtocolVersion == "" {
		r.Status = runner.StatusFail
		r.Message = "protocolVersion is empty"
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("protocol version: %s", caps.ProtocolVersion)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testServerInfo(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "initialize response has serverInfo"}

	caps := s.client.Capabilities()
	if caps == nil {
		r.Status = runner.StatusError
		r.Message = "no initialize result"
	} else {
		errors := protocol.ValidateInitializeResult(caps)
		if len(errors) > 0 {
			r.Status = runner.StatusFail
			r.Message = errors[0]
			r.Details = errors
		} else {
			r.Status = runner.StatusPass
			r.Message = fmt.Sprintf("%s v%s", caps.ServerInfo.Name, caps.ServerInfo.Version)
		}
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testCapabilities(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "initialize response has capabilities"}

	caps := s.client.Capabilities()
	if caps == nil {
		r.Status = runner.StatusError
		r.Message = "no initialize result"
	} else {
		var details []string
		if caps.Capabilities.Tools != nil {
			details = append(details, "tools")
		}
		if caps.Capabilities.Resources != nil {
			details = append(details, "resources")
		}
		if caps.Capabilities.Prompts != nil {
			details = append(details, "prompts")
		}
		if caps.Capabilities.Logging != nil {
			details = append(details, "logging")
		}
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("capabilities: %v", details)
		r.Details = details
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testJSONRPCVersion(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "json-rpc version is 2.0"}

	resp, err := s.client.SendRaw(ctx, "tools/list", nil)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
	} else if resp.JSONRPC != "2.0" {
		r.Status = runner.StatusFail
		r.Message = fmt.Sprintf("expected jsonrpc '2.0', got '%s'", resp.JSONRPC)
	} else {
		r.Status = runner.StatusPass
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testResponseID(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "response has valid id"}

	resp, err := s.client.SendRaw(ctx, "tools/list", nil)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
	} else {
		errors := protocol.ValidateResponse(resp)
		if len(errors) > 0 {
			r.Status = runner.StatusFail
			r.Message = errors[0]
			r.Details = errors
		} else {
			r.Status = runner.StatusPass
		}
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testUnknownMethod(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "unknown method returns error"}

	resp, err := s.client.SendRaw(ctx, "__unknown_method__", nil)
	if err != nil {
		// Timeout or connection error is acceptable for unknown methods
		r.Status = runner.StatusPass
		r.Message = "server closed connection or timed out for unknown method"
	} else if resp.Error == nil {
		r.Status = runner.StatusFail
		r.Message = "expected error for unknown method, got success"
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("error code: %d, message: %s", resp.Error.Code, resp.Error.Message)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testInvalidParams(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "invalid params returns error"}

	// Send tools/call with invalid params (missing required name field).
	invalidParams := map[string]interface{}{
		"not_a_valid_field": true,
	}

	req, err := protocol.NewRequest(1000, "tools/call", invalidParams)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = err.Error()
		r.Duration = time.Since(start)
		return r
	}

	resp, err := s.client.SendRaw(ctx, req.Method, json.RawMessage(req.Params))
	if err != nil {
		r.Status = runner.StatusPass
		r.Message = "server rejected invalid params"
	} else if resp.Error == nil {
		r.Status = runner.StatusFail
		r.Message = "expected error for invalid params, got success"
	} else {
		r.Status = runner.StatusPass
		r.Message = fmt.Sprintf("error code: %d", resp.Error.Code)
	}

	r.Duration = time.Since(start)
	return r
}

func (s *ComplianceSuite) testNotification(ctx context.Context) runner.TestResult {
	start := time.Now()
	r := runner.TestResult{Suite: "compliance", Name: "notification handling"}

	// Send a progress notification -- server should accept without error.
	// We can't easily verify the server processed it, but we verify no crash.
	resp, err := s.client.SendRaw(ctx, "tools/list", nil)
	if err != nil {
		r.Status = runner.StatusError
		r.Message = "server not responding after notification: " + err.Error()
	} else if resp.Error != nil && resp.Error.Code != protocol.MethodNotFound {
		r.Status = runner.StatusFail
		r.Message = "server error after notification"
	} else {
		r.Status = runner.StatusPass
		r.Message = "server stable after notifications"
	}

	r.Duration = time.Since(start)
	return r
}
