package bench

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func makeTestResult() *Result {
	return &Result{
		ToolName:    "echo",
		Iterations:  100,
		Concurrency: 1,
		TotalTime:   2 * time.Second,
		Min:         1 * time.Millisecond,
		P50:         5 * time.Millisecond,
		P95:         10 * time.Millisecond,
		P99:         15 * time.Millisecond,
		Max:         20 * time.Millisecond,
		Mean:        6 * time.Millisecond,
		Throughput:  50.0,
		Errors:      2,
		ErrorRate:   0.02,
	}
}

func TestFormatReport(t *testing.T) {
	var buf bytes.Buffer
	FormatReport(&buf, makeTestResult())

	out := buf.String()

	checks := []string{
		"benchmark report",
		"Tool: echo",
		"Iterations: 100",
		"Min:",
		"P50:",
		"P95:",
		"P99:",
		"Max:",
		"Mean:",
		"Throughput:",
		"Errors: 2",
	}

	for _, check := range checks {
		if !strings.Contains(out, check) {
			t.Errorf("expected output to contain %q", check)
		}
	}
}

func TestFormatJSON(t *testing.T) {
	var buf bytes.Buffer
	err := FormatJSON(&buf, makeTestResult())
	if err != nil {
		t.Fatal(err)
	}

	out := buf.String()

	checks := []string{
		`"tool": "echo"`,
		`"iterations": 100`,
		`"throughput_per_second": 50.00`,
		`"errors": 2`,
	}

	for _, check := range checks {
		if !strings.Contains(out, check) {
			t.Errorf("expected output to contain %q\nGot:\n%s", check, out)
		}
	}
}

func TestFormatReportZeroErrors(t *testing.T) {
	var buf bytes.Buffer
	r := makeTestResult()
	r.Errors = 0
	r.ErrorRate = 0
	FormatReport(&buf, r)

	if !strings.Contains(buf.String(), "Errors: 0") {
		t.Error("expected 'Errors: 0'")
	}
}
