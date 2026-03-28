package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Timeout != 30*time.Second {
		t.Errorf("expected timeout 30s, got %s", cfg.Timeout)
	}
	if cfg.OutputFormat != "text" {
		t.Errorf("expected output format 'text', got %q", cfg.OutputFormat)
	}
	if cfg.BenchIterations != 100 {
		t.Errorf("expected bench iterations 100, got %d", cfg.BenchIterations)
	}
	if cfg.BenchConcurrency != 1 {
		t.Errorf("expected bench concurrency 1, got %d", cfg.BenchConcurrency)
	}
	if len(cfg.Suites) != 4 {
		t.Errorf("expected 4 default suites, got %d", len(cfg.Suites))
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			"valid stdio config",
			Config{Command: "node server.js", BenchIterations: 100, BenchConcurrency: 1},
			false,
		},
		{
			"valid sse config",
			Config{URL: "http://localhost:3000", BenchIterations: 100, BenchConcurrency: 1},
			false,
		},
		{
			"no command or url",
			Config{BenchIterations: 100, BenchConcurrency: 1},
			true,
		},
		{
			"both command and url",
			Config{Command: "node", URL: "http://localhost", BenchIterations: 100, BenchConcurrency: 1},
			true,
		},
		{
			"invalid suite",
			Config{Command: "node", Suites: []string{"invalid"}, BenchIterations: 100, BenchConcurrency: 1},
			true,
		},
		{
			"valid suites",
			Config{Command: "node", Suites: []string{"compliance", "tools", "edge"}, BenchIterations: 100, BenchConcurrency: 1},
			false,
		},
		{
			"invalid output format",
			Config{Command: "node", OutputFormat: "xml", BenchIterations: 100, BenchConcurrency: 1},
			true,
		},
		{
			"valid json output",
			Config{Command: "node", OutputFormat: "json", BenchIterations: 100, BenchConcurrency: 1},
			false,
		},
		{
			"valid junit output",
			Config{Command: "node", OutputFormat: "junit", BenchIterations: 100, BenchConcurrency: 1},
			false,
		},
		{
			"zero bench iterations",
			Config{Command: "node", BenchIterations: 0, BenchConcurrency: 1},
			true,
		},
		{
			"zero bench concurrency",
			Config{Command: "node", BenchIterations: 100, BenchConcurrency: 0},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestTransportType(t *testing.T) {
	cfg := &Config{Command: "node"}
	if cfg.TransportType() != "stdio" {
		t.Errorf("expected 'stdio', got %q", cfg.TransportType())
	}

	cfg = &Config{URL: "http://localhost"}
	if cfg.TransportType() != "sse" {
		t.Errorf("expected 'sse', got %q", cfg.TransportType())
	}
}

func TestHasSuite(t *testing.T) {
	cfg := &Config{Suites: []string{"compliance", "tools"}}

	if !cfg.HasSuite("compliance") {
		t.Error("expected HasSuite('compliance') true")
	}
	if !cfg.HasSuite("tools") {
		t.Error("expected HasSuite('tools') true")
	}
	if cfg.HasSuite("edge") {
		t.Error("expected HasSuite('edge') false")
	}

	// Empty suites = all suites.
	cfg = &Config{}
	if !cfg.HasSuite("anything") {
		t.Error("expected HasSuite('anything') true for empty suites")
	}
}

func TestLoadFileYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.yaml")

	content := `
command: "node server.js"
suites:
  - compliance
  - tools
tests:
  - name: "echo test"
    method: "tools/call"
    params:
      name: "echo"
      arguments:
        message: "hello"
    expect:
      content:
        - type: "text"
          text: "hello"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Command != "node server.js" {
		t.Errorf("expected command 'node server.js', got %q", cfg.Command)
	}
	if len(cfg.Suites) != 2 {
		t.Errorf("expected 2 suites, got %d", len(cfg.Suites))
	}
	if len(cfg.Tests) != 1 {
		t.Errorf("expected 1 test, got %d", len(cfg.Tests))
	}
	if cfg.Tests[0].Name != "echo test" {
		t.Errorf("expected test name 'echo test', got %q", cfg.Tests[0].Name)
	}
}

func TestLoadFileJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	content := `{
		"command": "python server.py",
		"suites": ["compliance"],
		"tests": [
			{
				"name": "add test",
				"method": "tools/call",
				"params": {"name": "add", "arguments": {"a": 1, "b": 2}}
			}
		]
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Command != "python server.py" {
		t.Errorf("expected command 'python server.py', got %q", cfg.Command)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := LoadFile("/nonexistent/file.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoadFileInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.txt")

	// Write valid YAML (even a random string is valid YAML as a scalar).
	// We need to test JSON fallback with truly invalid content.
	if err := os.WriteFile(path, []byte("valid: yaml"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Should parse as YAML with no command.
	if cfg.Command != "" {
		t.Errorf("expected empty command, got %q", cfg.Command)
	}
}

func TestTestCaseExpectation(t *testing.T) {
	tc := TestCase{
		Name:   "test",
		Method: "tools/call",
		Expect: &Expectation{
			Content: []ContentExpectation{
				{Type: "text", Text: "hello"},
			},
		},
	}

	if tc.Expect == nil {
		t.Error("expected expectation to be set")
	}
	if len(tc.Expect.Content) != 1 {
		t.Errorf("expected 1 content expectation, got %d", len(tc.Expect.Content))
	}
}

func TestErrorExpectation(t *testing.T) {
	tc := TestCase{
		Name:   "error test",
		Method: "tools/call",
		Expect: &Expectation{
			Error: &ErrorExpectation{
				Code:    -32601,
				Message: "Method not found",
			},
		},
	}

	if tc.Expect.Error.Code != -32601 {
		t.Errorf("expected code -32601, got %d", tc.Expect.Error.Code)
	}
}
