package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

func TestJSONFormatterFormat(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	err := f.Format(&buf, makeTestResult())
	if err != nil {
		t.Fatal(err)
	}

	var parsed jsonOutput
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if parsed.Server != "node server.js" {
		t.Errorf("expected server 'node server.js', got %q", parsed.Server)
	}
	if parsed.Transport != "stdio" {
		t.Errorf("expected transport 'stdio', got %q", parsed.Transport)
	}
	if parsed.Success {
		t.Error("expected success false")
	}
	if parsed.Counts.Total != 5 {
		t.Errorf("expected 5 total tests, got %d", parsed.Counts.Total)
	}
	if parsed.Counts.Passed != 2 {
		t.Errorf("expected 2 passed, got %d", parsed.Counts.Passed)
	}
	if parsed.Counts.Failed != 1 {
		t.Errorf("expected 1 failed, got %d", parsed.Counts.Failed)
	}
	if len(parsed.Suites) != 2 {
		t.Errorf("expected 2 suites, got %d", len(parsed.Suites))
	}
}

func TestJSONFormatterSuccessResult(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		ServerCommand: "test",
		Transport:     "stdio",
		Duration:      1 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name: "compliance",
				Results: []runner.TestResult{
					{Status: runner.StatusPass, Name: "test1"},
				},
			},
		},
	}

	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}

	var parsed jsonOutput
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}

	if !parsed.Success {
		t.Error("expected success true")
	}
}

func TestJSONFormatterSuiteTests(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		Duration: 1 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name: "tools",
				Results: []runner.TestResult{
					{Status: runner.StatusPass, Name: "test1", Message: "msg1", Duration: 10 * time.Millisecond},
					{Status: runner.StatusFail, Name: "test2", Message: "msg2", Details: []string{"d1", "d2"}},
				},
			},
		},
	}

	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}

	var parsed jsonOutput
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}

	if len(parsed.Suites) != 1 {
		t.Fatalf("expected 1 suite, got %d", len(parsed.Suites))
	}

	suite := parsed.Suites[0]
	if len(suite.Tests) != 2 {
		t.Fatalf("expected 2 tests, got %d", len(suite.Tests))
	}

	if suite.Tests[0].Status != "PASS" {
		t.Errorf("expected status PASS, got %q", suite.Tests[0].Status)
	}
	if suite.Tests[1].Message != "msg2" {
		t.Errorf("expected message 'msg2', got %q", suite.Tests[1].Message)
	}
	if len(suite.Tests[1].Details) != 2 {
		t.Errorf("expected 2 details, got %d", len(suite.Tests[1].Details))
	}
}
