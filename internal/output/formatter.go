// Package output provides output formatting for test results.
package output

import (
	"io"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

// Formatter defines the interface for output formatters.
type Formatter interface {
	Format(w io.Writer, result *runner.RunResult) error
}

// NewFormatter creates a formatter for the given format name.
func NewFormatter(format string) Formatter {
	switch format {
	case "json":
		return &JSONFormatter{}
	case "junit":
		return &JUnitFormatter{}
	default:
		return &TextFormatter{}
	}
}
