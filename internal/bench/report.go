package bench

import (
	"fmt"
	"io"
	"strings"
)

// FormatReport writes a human-readable benchmark report.
func FormatReport(w io.Writer, result *Result) {
	fmt.Fprintf(w, "\nmcptest benchmark report\n")
	fmt.Fprintf(w, "%s\n\n", strings.Repeat("=", 50))
	fmt.Fprintf(w, "Tool: %s\n", result.ToolName)
	fmt.Fprintf(w, "Iterations: %d\n", result.Iterations)
	fmt.Fprintf(w, "Concurrency: %d\n\n", result.Concurrency)

	fmt.Fprintf(w, "Latency:\n")
	fmt.Fprintf(w, "  Min:  %s\n", result.Min)
	fmt.Fprintf(w, "  P50:  %s\n", result.P50)
	fmt.Fprintf(w, "  P95:  %s\n", result.P95)
	fmt.Fprintf(w, "  P99:  %s\n", result.P99)
	fmt.Fprintf(w, "  Max:  %s\n", result.Max)
	fmt.Fprintf(w, "  Mean: %s\n\n", result.Mean)

	fmt.Fprintf(w, "Throughput: %.2f calls/sec\n", result.Throughput)
	fmt.Fprintf(w, "Total time: %s\n", result.TotalTime)
	fmt.Fprintf(w, "Errors: %d (%.1f%%)\n", result.Errors, result.ErrorRate*100)
	fmt.Fprintf(w, "%s\n", strings.Repeat("=", 50))
}

// FormatJSON writes a JSON benchmark report.
func FormatJSON(w io.Writer, result *Result) error {
	fmt.Fprintf(w, `{
  "tool": %q,
  "iterations": %d,
  "concurrency": %d,
  "latency": {
    "min_ms": %.2f,
    "p50_ms": %.2f,
    "p95_ms": %.2f,
    "p99_ms": %.2f,
    "max_ms": %.2f,
    "mean_ms": %.2f
  },
  "throughput_per_second": %.2f,
  "total_time_seconds": %.3f,
  "errors": %d,
  "error_rate": %.4f
}
`,
		result.ToolName,
		result.Iterations,
		result.Concurrency,
		float64(result.Min.Microseconds())/1000,
		float64(result.P50.Microseconds())/1000,
		float64(result.P95.Microseconds())/1000,
		float64(result.P99.Microseconds())/1000,
		float64(result.Max.Microseconds())/1000,
		float64(result.Mean.Microseconds())/1000,
		result.Throughput,
		result.TotalTime.Seconds(),
		result.Errors,
		result.ErrorRate,
	)
	return nil
}
