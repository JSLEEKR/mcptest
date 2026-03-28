// Package runner orchestrates MCP test execution and result collection.
package runner

import (
	"fmt"
	"time"
)

// TestStatus represents the outcome of a test.
type TestStatus string

const (
	StatusPass TestStatus = "PASS"
	StatusFail TestStatus = "FAIL"
	StatusSkip TestStatus = "SKIP"
	StatusError TestStatus = "ERROR"
)

// TestResult holds the result of a single test.
type TestResult struct {
	Suite    string        `json:"suite"`
	Name     string        `json:"name"`
	Status   TestStatus    `json:"status"`
	Duration time.Duration `json:"duration"`
	Message  string        `json:"message,omitempty"`
	Details  []string      `json:"details,omitempty"`
}

// SuiteResult holds results for an entire test suite.
type SuiteResult struct {
	Name     string        `json:"name"`
	Results  []TestResult  `json:"results"`
	Duration time.Duration `json:"duration"`
}

// RunResult holds the complete results of a test run.
type RunResult struct {
	ServerCommand string        `json:"serverCommand"`
	Transport     string        `json:"transport"`
	Suites        []SuiteResult `json:"suites"`
	Duration      time.Duration `json:"duration"`
	StartTime     time.Time     `json:"startTime"`
}

// Counts returns pass/fail/skip/error counts.
func (r *RunResult) Counts() (pass, fail, skip, errCount int) {
	for _, s := range r.Suites {
		for _, t := range s.Results {
			switch t.Status {
			case StatusPass:
				pass++
			case StatusFail:
				fail++
			case StatusSkip:
				skip++
			case StatusError:
				errCount++
			}
		}
	}
	return
}

// TotalTests returns the total number of tests.
func (r *RunResult) TotalTests() int {
	p, f, s, e := r.Counts()
	return p + f + s + e
}

// Success returns true if all tests passed (no failures or errors).
func (r *RunResult) Success() bool {
	_, f, _, e := r.Counts()
	return f == 0 && e == 0
}

// Summary returns a human-readable summary string.
func (r *RunResult) Summary() string {
	p, f, s, e := r.Counts()
	total := p + f + s + e
	return fmt.Sprintf("%d tests: %d passed, %d failed, %d skipped, %d errors (%.2fs)",
		total, p, f, s, e, r.Duration.Seconds())
}

// SuiteCounts returns counts for a specific suite.
func (s *SuiteResult) Counts() (pass, fail, skip, errCount int) {
	for _, t := range s.Results {
		switch t.Status {
		case StatusPass:
			pass++
		case StatusFail:
			fail++
		case StatusSkip:
			skip++
		case StatusError:
			errCount++
		}
	}
	return
}
