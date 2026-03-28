package output

import (
	"encoding/json"
	"io"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

// JSONFormatter outputs test results as JSON.
type JSONFormatter struct{}

// jsonOutput is the JSON output structure.
type jsonOutput struct {
	Server    string            `json:"server"`
	Transport string            `json:"transport"`
	Duration  float64           `json:"durationSeconds"`
	Success   bool              `json:"success"`
	Summary   string            `json:"summary"`
	Counts    jsonCounts        `json:"counts"`
	Suites    []jsonSuiteOutput `json:"suites"`
}

type jsonCounts struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	Errors  int `json:"errors"`
}

type jsonSuiteOutput struct {
	Name     string           `json:"name"`
	Duration float64          `json:"durationSeconds"`
	Counts   jsonCounts       `json:"counts"`
	Tests    []jsonTestOutput `json:"tests"`
}

type jsonTestOutput struct {
	Name     string   `json:"name"`
	Status   string   `json:"status"`
	Duration float64  `json:"durationSeconds"`
	Message  string   `json:"message,omitempty"`
	Details  []string `json:"details,omitempty"`
}

// Format writes the test results in JSON format.
func (f *JSONFormatter) Format(w io.Writer, result *runner.RunResult) error {
	p, fl, sk, e := result.Counts()

	out := jsonOutput{
		Server:    result.ServerCommand,
		Transport: result.Transport,
		Duration:  result.Duration.Seconds(),
		Success:   result.Success(),
		Summary:   result.Summary(),
		Counts: jsonCounts{
			Total:   result.TotalTests(),
			Passed:  p,
			Failed:  fl,
			Skipped: sk,
			Errors:  e,
		},
	}

	for _, suite := range result.Suites {
		sp, sf, ss, se := suite.Counts()
		so := jsonSuiteOutput{
			Name:     suite.Name,
			Duration: suite.Duration.Seconds(),
			Counts: jsonCounts{
				Total:   sp + sf + ss + se,
				Passed:  sp,
				Failed:  sf,
				Skipped: ss,
				Errors:  se,
			},
		}

		for _, t := range suite.Results {
			so.Tests = append(so.Tests, jsonTestOutput{
				Name:     t.Name,
				Status:   string(t.Status),
				Duration: t.Duration.Seconds(),
				Message:  t.Message,
				Details:  t.Details,
			})
		}

		out.Suites = append(out.Suites, so)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(out)
}
