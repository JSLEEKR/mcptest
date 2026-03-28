package output

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

func TestJUnitFormatterFormat(t *testing.T) {
	f := &JUnitFormatter{}
	var buf bytes.Buffer

	err := f.Format(&buf, makeTestResult())
	if err != nil {
		t.Fatal(err)
	}

	out := buf.String()

	// Check XML header.
	if !strings.HasPrefix(out, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>") {
		t.Error("expected XML header")
	}

	// Parse XML.
	var suites junitTestSuites
	// Skip the XML header for parsing.
	xmlContent := out[strings.Index(out, "<testsuites"):]
	if err := xml.Unmarshal([]byte(xmlContent), &suites); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, out)
	}

	if suites.Name != "mcptest" {
		t.Errorf("expected name 'mcptest', got %q", suites.Name)
	}
	if suites.Tests != 5 {
		t.Errorf("expected 5 tests, got %d", suites.Tests)
	}
	if suites.Failures != 1 {
		t.Errorf("expected 1 failure, got %d", suites.Failures)
	}
	if len(suites.Suites) != 2 {
		t.Errorf("expected 2 suites, got %d", len(suites.Suites))
	}
}

func TestJUnitFormatterFailureCase(t *testing.T) {
	f := &JUnitFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		Duration: 1 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name: "test",
				Results: []runner.TestResult{
					{
						Status:  runner.StatusFail,
						Name:    "failing test",
						Message: "assertion failed",
						Details: []string{"expected 1 got 2"},
					},
				},
			},
		},
	}

	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "assertion failed") {
		t.Error("expected failure message in output")
	}
}

func TestJUnitFormatterSkippedCase(t *testing.T) {
	f := &JUnitFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		Duration: 1 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name: "test",
				Results: []runner.TestResult{
					{
						Status:  runner.StatusSkip,
						Name:    "skipped test",
						Message: "not applicable",
					},
				},
			},
		},
	}

	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "skipped") {
		t.Error("expected skipped element in output")
	}
}

func TestJUnitFormatterErrorCase(t *testing.T) {
	f := &JUnitFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		Duration: 1 * time.Second,
		Suites: []runner.SuiteResult{
			{
				Name: "test",
				Results: []runner.TestResult{
					{
						Status:  runner.StatusError,
						Name:    "error test",
						Message: "connection failed",
					},
				},
			},
		},
	}

	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "connection failed") {
		t.Error("expected error message in output")
	}
}

func TestJUnitFormatterClassname(t *testing.T) {
	f := &JUnitFormatter{}
	var buf bytes.Buffer

	result := &runner.RunResult{
		Duration: 1 * time.Second,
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

	if !strings.Contains(buf.String(), "mcptest.compliance") {
		t.Error("expected classname 'mcptest.compliance'")
	}
}
