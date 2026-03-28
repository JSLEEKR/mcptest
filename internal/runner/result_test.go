package runner

import (
	"testing"
	"time"
)

func TestRunResultCounts(t *testing.T) {
	result := &RunResult{
		Suites: []SuiteResult{
			{
				Name: "suite1",
				Results: []TestResult{
					{Status: StatusPass},
					{Status: StatusPass},
					{Status: StatusFail},
				},
			},
			{
				Name: "suite2",
				Results: []TestResult{
					{Status: StatusSkip},
					{Status: StatusError},
					{Status: StatusPass},
				},
			},
		},
	}

	p, f, s, e := result.Counts()
	if p != 3 {
		t.Errorf("expected 3 passed, got %d", p)
	}
	if f != 1 {
		t.Errorf("expected 1 failed, got %d", f)
	}
	if s != 1 {
		t.Errorf("expected 1 skipped, got %d", s)
	}
	if e != 1 {
		t.Errorf("expected 1 error, got %d", e)
	}
}

func TestRunResultTotalTests(t *testing.T) {
	result := &RunResult{
		Suites: []SuiteResult{
			{
				Results: []TestResult{
					{Status: StatusPass},
					{Status: StatusFail},
				},
			},
		},
	}

	if result.TotalTests() != 2 {
		t.Errorf("expected 2 total, got %d", result.TotalTests())
	}
}

func TestRunResultSuccess(t *testing.T) {
	tests := []struct {
		name     string
		statuses []TestStatus
		want     bool
	}{
		{"all pass", []TestStatus{StatusPass, StatusPass}, true},
		{"with skip", []TestStatus{StatusPass, StatusSkip}, true},
		{"with fail", []TestStatus{StatusPass, StatusFail}, false},
		{"with error", []TestStatus{StatusPass, StatusError}, false},
		{"empty", []TestStatus{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := make([]TestResult, len(tt.statuses))
			for i, s := range tt.statuses {
				results[i] = TestResult{Status: s}
			}
			r := &RunResult{
				Suites: []SuiteResult{{Results: results}},
			}
			if r.Success() != tt.want {
				t.Errorf("expected Success() = %v", tt.want)
			}
		})
	}
}

func TestRunResultSummary(t *testing.T) {
	result := &RunResult{
		Duration: 1500 * time.Millisecond,
		Suites: []SuiteResult{
			{
				Results: []TestResult{
					{Status: StatusPass},
					{Status: StatusFail},
				},
			},
		},
	}

	summary := result.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
}

func TestSuiteResultCounts(t *testing.T) {
	suite := &SuiteResult{
		Results: []TestResult{
			{Status: StatusPass},
			{Status: StatusPass},
			{Status: StatusFail},
			{Status: StatusSkip},
		},
	}

	p, f, s, e := suite.Counts()
	if p != 2 {
		t.Errorf("expected 2 passed, got %d", p)
	}
	if f != 1 {
		t.Errorf("expected 1 failed, got %d", f)
	}
	if s != 1 {
		t.Errorf("expected 1 skipped, got %d", s)
	}
	if e != 0 {
		t.Errorf("expected 0 errors, got %d", e)
	}
}

func TestTestStatusConstants(t *testing.T) {
	if StatusPass != "PASS" {
		t.Errorf("StatusPass = %q, want 'PASS'", StatusPass)
	}
	if StatusFail != "FAIL" {
		t.Errorf("StatusFail = %q, want 'FAIL'", StatusFail)
	}
	if StatusSkip != "SKIP" {
		t.Errorf("StatusSkip = %q, want 'SKIP'", StatusSkip)
	}
	if StatusError != "ERROR" {
		t.Errorf("StatusError = %q, want 'ERROR'", StatusError)
	}
}

func TestEmptyRunResult(t *testing.T) {
	result := &RunResult{}

	p, f, s, e := result.Counts()
	if p != 0 || f != 0 || s != 0 || e != 0 {
		t.Error("expected all zero counts")
	}
	if result.TotalTests() != 0 {
		t.Error("expected 0 total tests")
	}
	if !result.Success() {
		t.Error("expected empty result to be successful")
	}
}

func TestTestResultDuration(t *testing.T) {
	tr := TestResult{
		Suite:    "test",
		Name:     "test name",
		Status:   StatusPass,
		Duration: 100 * time.Millisecond,
		Message:  "ok",
	}

	if tr.Duration != 100*time.Millisecond {
		t.Errorf("expected 100ms duration, got %s", tr.Duration)
	}
}

func TestTestResultDetails(t *testing.T) {
	tr := TestResult{
		Status:  StatusFail,
		Details: []string{"detail1", "detail2"},
	}

	if len(tr.Details) != 2 {
		t.Errorf("expected 2 details, got %d", len(tr.Details))
	}
}
