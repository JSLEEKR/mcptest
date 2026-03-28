package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

// TextFormatter outputs human-readable test results.
type TextFormatter struct{}

// Format writes the test results in text format.
func (f *TextFormatter) Format(w io.Writer, result *runner.RunResult) error {
	fmt.Fprintf(w, "\nmcptest - MCP Server Testing Framework\n")
	fmt.Fprintf(w, "%s\n\n", strings.Repeat("=", 50))
	fmt.Fprintf(w, "Server: %s\n", result.ServerCommand)
	fmt.Fprintf(w, "Transport: %s\n\n", result.Transport)

	for _, suite := range result.Suites {
		p, fl, sk, e := suite.Counts()
		fmt.Fprintf(w, "Suite: %s (%d passed, %d failed, %d skipped, %d errors)\n",
			suite.Name, p, fl, sk, e)
		fmt.Fprintf(w, "%s\n", strings.Repeat("-", 50))

		for _, t := range suite.Results {
			icon := statusIcon(t.Status)
			fmt.Fprintf(w, "  %s %s", icon, t.Name)
			if t.Message != "" {
				fmt.Fprintf(w, " - %s", t.Message)
			}
			fmt.Fprintf(w, " (%.3fs)\n", t.Duration.Seconds())

			if t.Status == runner.StatusFail || t.Status == runner.StatusError {
				for _, d := range t.Details {
					fmt.Fprintf(w, "      %s\n", d)
				}
			}
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintf(w, "%s\n", strings.Repeat("=", 50))
	fmt.Fprintf(w, "%s\n", result.Summary())

	if result.Success() {
		fmt.Fprintf(w, "RESULT: PASS\n")
	} else {
		fmt.Fprintf(w, "RESULT: FAIL\n")
	}

	return nil
}

func statusIcon(status runner.TestStatus) string {
	switch status {
	case runner.StatusPass:
		return "[PASS]"
	case runner.StatusFail:
		return "[FAIL]"
	case runner.StatusSkip:
		return "[SKIP]"
	case runner.StatusError:
		return "[ERR ]"
	default:
		return "[????]"
	}
}
