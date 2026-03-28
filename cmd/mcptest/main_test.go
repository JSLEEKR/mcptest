package main

import (
	"testing"
)

func TestParseArgsCmd(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node server.js"})
	if cfg.Command != "node" {
		t.Errorf("expected command 'node', got %q", cfg.Command)
	}
	if len(cfg.Args) != 1 || cfg.Args[0] != "server.js" {
		t.Errorf("expected args ['server.js'], got %v", cfg.Args)
	}
}

func TestParseArgsCmdMultipleArgs(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "python -m server --port 3000"})
	if cfg.Command != "python" {
		t.Errorf("expected command 'python', got %q", cfg.Command)
	}
	if len(cfg.Args) != 4 {
		t.Errorf("expected 4 args, got %d: %v", len(cfg.Args), cfg.Args)
	}
}

func TestParseArgsURL(t *testing.T) {
	cfg := parseArgs([]string{"--url", "http://localhost:3000"})
	if cfg.URL != "http://localhost:3000" {
		t.Errorf("expected URL 'http://localhost:3000', got %q", cfg.URL)
	}
}

func TestParseArgsSuite(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "--suite", "compliance", "--suite", "tools"})
	if len(cfg.Suites) != 2 {
		t.Errorf("expected 2 suites, got %d", len(cfg.Suites))
	}
}

func TestParseArgsDefaultSuites(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node"})
	if len(cfg.Suites) != 4 {
		t.Errorf("expected 4 default suites, got %d", len(cfg.Suites))
	}
}

func TestParseArgsOutput(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "--output", "json"})
	if cfg.OutputFormat != "json" {
		t.Errorf("expected output 'json', got %q", cfg.OutputFormat)
	}
}

func TestParseArgsVerbose(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "-v"})
	if !cfg.Verbose {
		t.Error("expected verbose true")
	}

	cfg = parseArgs([]string{"--cmd", "node", "--verbose"})
	if !cfg.Verbose {
		t.Error("expected verbose true")
	}
}

func TestParseArgsTimeout(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "--timeout", "60"})
	if cfg.Timeout.Seconds() != 60 {
		t.Errorf("expected timeout 60s, got %s", cfg.Timeout)
	}
}

func TestParseArgsIterations(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "--iterations", "200"})
	if cfg.BenchIterations != 200 {
		t.Errorf("expected iterations 200, got %d", cfg.BenchIterations)
	}
}

func TestParseArgsTool(t *testing.T) {
	cfg := parseArgs([]string{"--cmd", "node", "--tool", "echo"})
	if len(cfg.Tests) != 1 || cfg.Tests[0].Name != "echo" {
		t.Error("expected tool 'echo' in tests")
	}
}

func TestParseArgsEmpty(t *testing.T) {
	cfg := parseArgs([]string{})
	if cfg.Command != "" {
		t.Errorf("expected empty command, got %q", cfg.Command)
	}
	// Should have default suites.
	if len(cfg.Suites) != 4 {
		t.Errorf("expected 4 default suites, got %d", len(cfg.Suites))
	}
}

func TestParseArgsCombined(t *testing.T) {
	cfg := parseArgs([]string{
		"--cmd", "node server.js",
		"--suite", "compliance",
		"--output", "junit",
		"--timeout", "10",
		"-v",
	})

	if cfg.Command != "node" {
		t.Errorf("expected command 'node', got %q", cfg.Command)
	}
	if len(cfg.Suites) != 1 {
		t.Errorf("expected 1 suite, got %d", len(cfg.Suites))
	}
	if cfg.OutputFormat != "junit" {
		t.Errorf("expected output 'junit', got %q", cfg.OutputFormat)
	}
	if cfg.Timeout.Seconds() != 10 {
		t.Errorf("expected timeout 10s, got %s", cfg.Timeout)
	}
	if !cfg.Verbose {
		t.Error("expected verbose true")
	}
}

func TestVersion(t *testing.T) {
	if version != "1.0.0" {
		t.Errorf("expected version '1.0.0', got %q", version)
	}
}
