// Package bench provides performance benchmarking for MCP servers.
package bench

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

// Config holds benchmark configuration.
type Config struct {
	Iterations  int
	Concurrency int
	ToolName    string
	ToolArgs    map[string]interface{}
}

// Result holds benchmark results.
type Result struct {
	ToolName    string        `json:"toolName"`
	Iterations  int           `json:"iterations"`
	Concurrency int           `json:"concurrency"`
	TotalTime   time.Duration `json:"totalTime"`
	Latencies   []time.Duration `json:"-"`
	P50         time.Duration `json:"p50"`
	P95         time.Duration `json:"p95"`
	P99         time.Duration `json:"p99"`
	Min         time.Duration `json:"min"`
	Max         time.Duration `json:"max"`
	Mean        time.Duration `json:"mean"`
	Throughput  float64       `json:"throughputPerSecond"`
	Errors      int           `json:"errors"`
	ErrorRate   float64       `json:"errorRate"`
}

// RunBenchmark executes a performance benchmark.
func RunBenchmark(ctx context.Context, client *mcptest.Client, cfg Config) (*Result, error) {
	if cfg.Iterations < 1 {
		cfg.Iterations = 100
	}
	if cfg.Concurrency < 1 {
		cfg.Concurrency = 1
	}

	// If no tool specified, pick the first one.
	if cfg.ToolName == "" {
		tools, err := client.ListTools(ctx)
		if err != nil {
			return nil, fmt.Errorf("list tools: %w", err)
		}
		if len(tools.Tools) == 0 {
			return nil, fmt.Errorf("no tools available for benchmarking")
		}
		cfg.ToolName = tools.Tools[0].Name
	}

	result := &Result{
		ToolName:    cfg.ToolName,
		Iterations:  cfg.Iterations,
		Concurrency: cfg.Concurrency,
	}

	// Sequential benchmark.
	latencies := make([]time.Duration, 0, cfg.Iterations)
	errors := 0

	start := time.Now()

	for i := 0; i < cfg.Iterations; i++ {
		callStart := time.Now()
		_, err := client.CallTool(ctx, cfg.ToolName, cfg.ToolArgs)
		elapsed := time.Since(callStart)

		if err != nil {
			errors++
		} else {
			latencies = append(latencies, elapsed)
		}
	}

	result.TotalTime = time.Since(start)
	result.Errors = errors
	result.ErrorRate = float64(errors) / float64(cfg.Iterations)
	result.Latencies = latencies

	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool {
			return latencies[i] < latencies[j]
		})

		result.Min = latencies[0]
		result.Max = latencies[len(latencies)-1]
		result.P50 = percentile(latencies, 50)
		result.P95 = percentile(latencies, 95)
		result.P99 = percentile(latencies, 99)

		var total time.Duration
		for _, l := range latencies {
			total += l
		}
		result.Mean = total / time.Duration(len(latencies))
	}

	if result.TotalTime > 0 {
		result.Throughput = float64(cfg.Iterations) / result.TotalTime.Seconds()
	}

	return result, nil
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
