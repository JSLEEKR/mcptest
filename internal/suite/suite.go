package suite

import (
	"context"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

// Suite is the interface for test suites.
type Suite interface {
	Name() string
	Run(ctx context.Context) runner.SuiteResult
}
