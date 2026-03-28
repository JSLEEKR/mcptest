package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

func makeTestResult() *runner.RunResult {
	return &runner.RunResult{
		ServerCommand: "node server.js",
		Transport:     "stdio",
		Duration:      2 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name:     "compliance",
				Duration: 1 * time.Second,
				Results: []runner.TestResult{
					{Suite: "compliance", Name: "test1", Status: runner.StatusPass, Duration: 100 * time.Millisecond, Message: "ok"},
					{Suite: "compliance", Name: "test2", Status: runner.StatusFail, Duration: 200 * time.Millisecond, Message: "failed", Details: []string{"detail1"}},
					{Suite: "compliance", Name: "test3", Status: runner.StatusSkip, Duration: 10 * time.Millisecond, Message: "skipped"},
				},
			},
			{
				Name:     "tools",
				Duration: 500 * time.Millisecond,
				Results: []runner.TestResult{
					{Suite: "tools", Name: "tool test", Status: runner.StatusPass, Duration: 50 * time.Millisecond},
					{Suite: "tools", Name: "error test", Status: runner.StatusError, Duration: 50 * time.Millisecond, Message: "error"},
				},
			},
		},
	}
}

func TestTextFormatterFormat(t *testing.T) {
	f := &TextFormatter{}
	var buf bytes.Buffer

	err := f.Format(&buf, makeTestResult())
	if err != nil {
		t.Fatal(err)
	}

	out := buf.String()

	checks := []string{
		"mcptest",
		"Server: node server.js",
		"Transport: stdio",
		"compliance",
		"tools",
		"[PASS]",
		"[FAIL]",
		"[SKIP]",
		"[ERR ]",
		"RESULT: FAIL",
		"detail1",
	}

	for _, check := range checks {
		if !strings.Contains(out, check) {
			t.Errorf("expected output to contain %q", check)
		}
	}
}

func TestTextFormatterPass(t *testing.T) {
	f := &TextFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		ServerCommand: "node server.js",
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

	err := f.Format(&buf, result)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(buf.String(), "RESULT: PASS") {
		t.Error("expected RESULT: PASS")
	}
}

func TestStatusIcon(t *testing.T) {
	tests := []struct {
		status runner.TestStatus
		want   string
	}{
		{runner.StatusPass, "[PASS]"},
		{runner.StatusFail, "[FAIL]"},
		{runner.StatusSkip, "[SKIP]"},
		{runner.StatusError, "[ERR ]"},
		{runner.TestStatus("UNKNOWN"), "[????]"},
	}

	for _, tt := range tests {
		got := statusIcon(tt.status)
		if got != tt.want {
			t.Errorf("statusIcon(%q) = %q, want %q", tt.status, got, tt.want)
		}
	}
}
