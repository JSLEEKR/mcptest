package bench

import (
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	sorted := []time.Duration{
		1 * time.Millisecond,
		2 * time.Millisecond,
		3 * time.Millisecond,
		4 * time.Millisecond,
		5 * time.Millisecond,
		6 * time.Millisecond,
		7 * time.Millisecond,
		8 * time.Millisecond,
		9 * time.Millisecond,
		10 * time.Millisecond,
	}

	p50 := percentile(sorted, 50)
	if p50 != 5*time.Millisecond {
		t.Errorf("p50 = %s, want 5ms", p50)
	}

	p99 := percentile(sorted, 99)
	if p99 != 10*time.Millisecond {
		t.Errorf("p99 = %s, want 10ms", p99)
	}

	p0 := percentile(sorted, 0)
	if p0 != 1*time.Millisecond {
		t.Errorf("p0 = %s, want 1ms", p0)
	}
}

func TestPercentileEmpty(t *testing.T) {
	result := percentile(nil, 50)
	if result != 0 {
		t.Errorf("expected 0 for empty slice, got %s", result)
	}
}

func TestPercentileSingle(t *testing.T) {
	sorted := []time.Duration{5 * time.Millisecond}
	result := percentile(sorted, 50)
	if result != 5*time.Millisecond {
		t.Errorf("expected 5ms, got %s", result)
	}
}

func TestBenchConfigDefaults(t *testing.T) {
	cfg := Config{}
	if cfg.Iterations != 0 {
		t.Errorf("expected 0 default iterations, got %d", cfg.Iterations)
	}
	if cfg.Concurrency != 0 {
		t.Errorf("expected 0 default concurrency, got %d", cfg.Concurrency)
	}
}

func TestResultFields(t *testing.T) {
	result := &Result{
		ToolName:    "echo",
		Iterations:  100,
		Concurrency: 1,
		TotalTime:   1 * time.Second,
		P50:         5 * time.Millisecond,
		P95:         10 * time.Millisecond,
		P99:         15 * time.Millisecond,
		Min:         1 * time.Millisecond,
		Max:         20 * time.Millisecond,
		Mean:        6 * time.Millisecond,
		Throughput:  100.0,
		Errors:      2,
		ErrorRate:   0.02,
	}

	if result.ToolName != "echo" {
		t.Errorf("expected tool name 'echo', got %q", result.ToolName)
	}
	if result.Throughput != 100.0 {
		t.Errorf("expected throughput 100.0, got %f", result.Throughput)
	}
	if result.ErrorRate != 0.02 {
		t.Errorf("expected error rate 0.02, got %f", result.ErrorRate)
	}
}
