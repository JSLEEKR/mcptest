// Package config handles test configuration loading and validation.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the complete test configuration.
type Config struct {
	// Server configuration.
	Command string   `json:"command" yaml:"command"`
	Args    []string `json:"args" yaml:"args"`
	URL     string   `json:"url" yaml:"url"`
	Env     []string `json:"env" yaml:"env"`
	Dir     string   `json:"dir" yaml:"dir"`

	// Test configuration.
	Suites  []string      `json:"suites" yaml:"suites"`
	Timeout time.Duration `json:"timeout" yaml:"timeout"`
	Verbose bool          `json:"verbose" yaml:"verbose"`

	// Output configuration.
	OutputFormat string `json:"outputFormat" yaml:"outputFormat"`
	OutputFile   string `json:"outputFile" yaml:"outputFile"`

	// Custom tests.
	Tests []TestCase `json:"tests" yaml:"tests"`

	// Benchmark configuration.
	BenchIterations int `json:"benchIterations" yaml:"benchIterations"`
	BenchConcurrency int `json:"benchConcurrency" yaml:"benchConcurrency"`
}

// TestCase represents a custom test definition.
type TestCase struct {
	Name   string                 `json:"name" yaml:"name"`
	Method string                 `json:"method" yaml:"method"`
	Params map[string]interface{} `json:"params" yaml:"params"`
	Expect *Expectation           `json:"expect" yaml:"expect"`
}

// Expectation defines what to expect from a test response.
type Expectation struct {
	Status  string                 `json:"status" yaml:"status"`
	Error   *ErrorExpectation      `json:"error" yaml:"error"`
	Content []ContentExpectation   `json:"content" yaml:"content"`
	Result  map[string]interface{} `json:"result" yaml:"result"`
}

// ErrorExpectation defines expected error response.
type ErrorExpectation struct {
	Code    int    `json:"code" yaml:"code"`
	Message string `json:"message" yaml:"message"`
}

// ContentExpectation defines expected content items.
type ContentExpectation struct {
	Type string `json:"type" yaml:"type"`
	Text string `json:"text" yaml:"text"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Timeout:          30 * time.Second,
		OutputFormat:     "text",
		BenchIterations:  100,
		BenchConcurrency: 1,
		Suites:           []string{"compliance", "tools", "resources", "prompts"},
	}
}

// LoadFile loads configuration from a YAML or JSON file.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	cfg := DefaultConfig()

	// Try YAML first, then JSON.
	if err := yaml.Unmarshal(data, cfg); err != nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config file: %w", err)
		}
	}

	return cfg, nil
}

// Validate checks the configuration for errors.
func (c *Config) Validate() error {
	if c.Command == "" && c.URL == "" {
		return fmt.Errorf("either command or url must be specified")
	}

	if c.Command != "" && c.URL != "" {
		return fmt.Errorf("specify either command or url, not both")
	}

	for _, suite := range c.Suites {
		switch suite {
		case "compliance", "tools", "resources", "prompts", "edge":
			// valid
		default:
			return fmt.Errorf("unknown suite: %q", suite)
		}
	}

	if c.OutputFormat != "" {
		switch c.OutputFormat {
		case "text", "json", "junit":
			// valid
		default:
			return fmt.Errorf("unknown output format: %q", c.OutputFormat)
		}
	}

	if c.BenchIterations < 1 {
		return fmt.Errorf("bench iterations must be >= 1")
	}

	if c.BenchConcurrency < 1 {
		return fmt.Errorf("bench concurrency must be >= 1")
	}

	return nil
}

// TransportType returns "stdio" or "sse" based on config.
func (c *Config) TransportType() string {
	if c.URL != "" {
		return "sse"
	}
	return "stdio"
}

// HasSuite checks if a suite is enabled.
func (c *Config) HasSuite(name string) bool {
	if len(c.Suites) == 0 {
		return true // all suites by default
	}
	for _, s := range c.Suites {
		if s == name {
			return true
		}
	}
	return false
}
