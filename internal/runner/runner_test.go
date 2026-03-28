package runner

import (
	"context"
	"testing"
	"time"

	"github.com/JSLEEKR/mcptest/internal/config"
)

// mockSuite implements the Suite interface for testing.
type mockSuite struct {
	name    string
	results []TestResult
}

func (m *mockSuite) Name() string { return m.name }
func (m *mockSuite) Run(ctx context.Context) SuiteResult {
	return SuiteResult{
		Name:    m.name,
		Results: m.results,
	}
}

func TestNewRunner(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)
	if r == nil {
		t.Fatal("expected non-nil runner")
	}
}

func TestRunnerAddSuite(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)

	suite := &mockSuite{name: "test"}
	r.AddSuite(suite)

	if len(r.suites) != 1 {
		t.Errorf("expected 1 suite, got %d", len(r.suites))
	}
}

func TestRunnerRun(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)

	r.AddSuite(&mockSuite{
		name: "suite1",
		results: []TestResult{
			{Status: StatusPass, Name: "test1", Duration: 10 * time.Millisecond},
			{Status: StatusFail, Name: "test2", Duration: 20 * time.Millisecond},
		},
	})

	r.AddSuite(&mockSuite{
		name: "suite2",
		results: []TestResult{
			{Status: StatusPass, Name: "test3"},
		},
	})

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Suites) != 2 {
		t.Errorf("expected 2 suites, got %d", len(result.Suites))
	}

	if result.TotalTests() != 3 {
		t.Errorf("expected 3 total tests, got %d", result.TotalTests())
	}

	if result.Success() {
		t.Error("expected failure due to failing test")
	}
}

func TestRunnerRunAllPass(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)

	r.AddSuite(&mockSuite{
		name: "suite1",
		results: []TestResult{
			{Status: StatusPass, Name: "test1"},
		},
	})

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if !result.Success() {
		t.Error("expected success")
	}
}

func TestRunnerRunEmpty(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.TotalTests() != 0 {
		t.Errorf("expected 0 tests, got %d", result.TotalTests())
	}
	if !result.Success() {
		t.Error("expected empty run to succeed")
	}
}

func TestRunnerRunCustomTestsEmpty(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "echo"
	r := NewRunner(cfg)

	result, err := r.RunCustomTests(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Error("expected nil result for no custom tests")
	}
}

func TestRunResultServerCommand(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "node server.js"
	r := NewRunner(cfg)

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.ServerCommand != "node server.js" {
		t.Errorf("expected server command 'node server.js', got %q", result.ServerCommand)
	}
}

func TestRunResultTransport(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Command = "node"
	r := NewRunner(cfg)

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.Transport != "stdio" {
		t.Errorf("expected transport 'stdio', got %q", result.Transport)
	}
}

func TestRunResultTransportSSE(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.URL = "http://localhost:3000"
	r := NewRunner(cfg)

	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if result.Transport != "sse" {
		t.Errorf("expected transport 'sse', got %q", result.Transport)
	}
}
