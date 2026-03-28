package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JSLEEKR/mcptest/internal/config"
	"github.com/JSLEEKR/mcptest/internal/protocol"
	"github.com/JSLEEKR/mcptest/internal/transport"
)

// Suite is the interface for test suites (defined here to avoid circular imports).
type Suite interface {
	Name() string
	Run(ctx context.Context) SuiteResult
}

// Runner orchestrates test execution.
type Runner struct {
	config    *config.Config
	transport transport.Transport
	suites    []Suite
	verbose   bool
}

// NewRunner creates a new test runner.
func NewRunner(cfg *config.Config) *Runner {
	return &Runner{
		config:  cfg,
		verbose: cfg.Verbose,
	}
}

// AddSuite adds a test suite to the runner.
func (r *Runner) AddSuite(s Suite) {
	r.suites = append(r.suites, s)
}

// SetTransport sets the transport for the runner.
func (r *Runner) SetTransport(t transport.Transport) {
	r.transport = t
}

// Run executes all registered test suites.
func (r *Runner) Run(ctx context.Context) (*RunResult, error) {
	start := time.Now()

	result := &RunResult{
		ServerCommand: r.config.Command,
		Transport:     r.config.TransportType(),
		StartTime:     start,
	}

	for _, suite := range r.suites {
		suiteResult := suite.Run(ctx)
		result.Suites = append(result.Suites, suiteResult)
	}

	result.Duration = time.Since(start)
	return result, nil
}

// RunCustomTests executes custom test cases from config.
func (r *Runner) RunCustomTests(ctx context.Context, t transport.Transport) (*SuiteResult, error) {
	if len(r.config.Tests) == 0 {
		return nil, nil
	}

	start := time.Now()
	result := &SuiteResult{Name: "custom"}

	for _, tc := range r.config.Tests {
		tr := r.runCustomTest(ctx, t, tc)
		result.Results = append(result.Results, tr)
	}

	result.Duration = time.Since(start)
	return result, nil
}

func (r *Runner) runCustomTest(ctx context.Context, t transport.Transport, tc config.TestCase) TestResult {
	start := time.Now()
	tr := TestResult{
		Suite: "custom",
		Name:  tc.Name,
	}

	req, err := protocol.NewRequest(1, tc.Method, tc.Params)
	if err != nil {
		tr.Status = StatusError
		tr.Message = fmt.Sprintf("create request: %s", err)
		tr.Duration = time.Since(start)
		return tr
	}

	resp, err := t.Send(ctx, req)
	if err != nil {
		tr.Status = StatusFail
		tr.Message = fmt.Sprintf("send request: %s", err)
		tr.Duration = time.Since(start)
		return tr
	}

	// Check expectations.
	if tc.Expect != nil {
		if tc.Expect.Error != nil {
			if resp.Error == nil {
				tr.Status = StatusFail
				tr.Message = "expected error but got success"
			} else {
				if tc.Expect.Error.Code != 0 && resp.Error.Code != tc.Expect.Error.Code {
					tr.Status = StatusFail
					tr.Message = fmt.Sprintf("expected error code %d, got %d", tc.Expect.Error.Code, resp.Error.Code)
				} else {
					tr.Status = StatusPass
				}
			}
		} else if len(tc.Expect.Content) > 0 {
			if resp.Error != nil {
				tr.Status = StatusFail
				tr.Message = fmt.Sprintf("expected success but got error: %s", resp.Error.Message)
			} else {
				var toolResult protocol.ToolCallResult
				if err := json.Unmarshal(resp.Result, &toolResult); err != nil {
					tr.Status = StatusError
					tr.Message = fmt.Sprintf("unmarshal result: %s", err)
				} else {
					tr.Status = StatusPass
					for _, exp := range tc.Expect.Content {
						found := false
						for _, c := range toolResult.Content {
							if c.Type == exp.Type && c.Text == exp.Text {
								found = true
								break
							}
						}
						if !found {
							tr.Status = StatusFail
							tr.Message = fmt.Sprintf("expected content {type:%q, text:%q} not found", exp.Type, exp.Text)
							break
						}
					}
				}
			}
		} else {
			if resp.Error != nil {
				tr.Status = StatusFail
				tr.Message = fmt.Sprintf("unexpected error: %s", resp.Error.Message)
			} else {
				tr.Status = StatusPass
			}
		}
	} else {
		if resp.Error != nil {
			tr.Status = StatusFail
			tr.Message = resp.Error.Message
		} else {
			tr.Status = StatusPass
		}
	}

	tr.Duration = time.Since(start)
	return tr
}
