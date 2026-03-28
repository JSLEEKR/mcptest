// mcptest is a CLI testing framework for MCP (Model Context Protocol) servers.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/JSLEEKR/mcptest/internal/bench"
	"github.com/JSLEEKR/mcptest/internal/config"
	"github.com/JSLEEKR/mcptest/internal/output"
	"github.com/JSLEEKR/mcptest/internal/runner"
	"github.com/JSLEEKR/mcptest/internal/suite"
	"github.com/JSLEEKR/mcptest/internal/transport"
	"github.com/JSLEEKR/mcptest/pkg/mcptest"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "run":
		os.Exit(runTests())
	case "bench":
		os.Exit(runBenchmark())
	case "validate":
		os.Exit(runValidate())
	case "version":
		fmt.Printf("mcptest v%s\n", version)
		os.Exit(0)
	case "help", "--help", "-h":
		printUsage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`mcptest - MCP Server Testing Framework

Usage:
  mcptest <command> [options]

Commands:
  run       Run test suites against an MCP server
  bench     Benchmark MCP server performance
  validate  Validate MCP server protocol compliance
  version   Show version
  help      Show this help

Run Options:
  --cmd <command>     Server command to run (stdio transport)
  --url <url>         Server URL (SSE transport)
  --suite <name>      Test suite to run (compliance, tools, resources, prompts, edge)
  --file <path>       Custom test file (YAML)
  --output <format>   Output format (text, json, junit)
  --timeout <seconds> Response timeout (default: 30)
  -v, --verbose       Verbose output

Bench Options:
  --cmd <command>     Server command to run
  --url <url>         Server URL
  --iterations <n>    Number of iterations (default: 100)
  --tool <name>       Tool to benchmark (default: first tool)

Examples:
  mcptest run --cmd "node server.js"
  mcptest run --cmd "python server.py" --suite compliance
  mcptest run --cmd "go run ./server" --output json
  mcptest run --url http://localhost:3000/sse
  mcptest bench --cmd "node server.js" --iterations 100
  mcptest validate --cmd "node server.js"`)
}

func parseArgs(args []string) *config.Config {
	cfg := config.DefaultConfig()
	cfg.Suites = nil // reset to empty so we can detect if user specified suites

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--cmd":
			if i+1 < len(args) {
				i++
				parts := strings.Fields(args[i])
				cfg.Command = parts[0]
				if len(parts) > 1 {
					cfg.Args = parts[1:]
				}
			}
		case "--url":
			if i+1 < len(args) {
				i++
				cfg.URL = args[i]
			}
		case "--suite":
			if i+1 < len(args) {
				i++
				cfg.Suites = append(cfg.Suites, args[i])
			}
		case "--file":
			if i+1 < len(args) {
				i++
				fileCfg, err := config.LoadFile(args[i])
				if err != nil {
					fmt.Fprintf(os.Stderr, "error loading test file: %s\n", err)
					os.Exit(2)
				}
				cfg.Tests = fileCfg.Tests
			}
		case "--output":
			if i+1 < len(args) {
				i++
				cfg.OutputFormat = args[i]
			}
		case "--timeout":
			if i+1 < len(args) {
				i++
				var secs int
				fmt.Sscanf(args[i], "%d", &secs)
				cfg.Timeout = time.Duration(secs) * time.Second
			}
		case "--iterations":
			if i+1 < len(args) {
				i++
				fmt.Sscanf(args[i], "%d", &cfg.BenchIterations)
			}
		case "--tool":
			if i+1 < len(args) {
				i++
				// Store in tests as a marker.
				cfg.Tests = append(cfg.Tests, config.TestCase{Name: args[i]})
			}
		case "-v", "--verbose":
			cfg.Verbose = true
		}
	}

	// Default suites if none specified.
	if len(cfg.Suites) == 0 {
		cfg.Suites = []string{"compliance", "tools", "resources", "prompts"}
	}

	return cfg
}

func createClient(cfg *config.Config) (*mcptest.Client, error) {
	if cfg.URL != "" {
		return mcptest.NewSSEClient(cfg.URL), nil
	}
	return mcptest.NewStdioClient(cfg.Command, cfg.Args,
		transport.WithTimeout(cfg.Timeout),
	), nil
}

func runTests() int {
	cfg := parseArgs(os.Args[2:])

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %s\n", err)
		return 2
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	client, err := createClient(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating client: %s\n", err)
		return 2
	}

	if err := client.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error starting server: %s\n", err)
		return 3
	}
	defer client.Close()

	// Perform initialize handshake.
	caps, err := client.Initialize(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error during initialize: %s\n", err)
		return 3
	}

	if cfg.Verbose {
		fmt.Fprintf(os.Stderr, "Connected to %s v%s (protocol: %s)\n",
			caps.ServerInfo.Name, caps.ServerInfo.Version, caps.ProtocolVersion)
	}

	// Build suites.
	r := runner.NewRunner(cfg)
	for _, name := range cfg.Suites {
		switch name {
		case "compliance":
			r.AddSuite(suite.NewComplianceSuite(client))
		case "tools":
			r.AddSuite(suite.NewToolsSuite(client))
		case "resources":
			r.AddSuite(suite.NewResourcesSuite(client))
		case "prompts":
			r.AddSuite(suite.NewPromptsSuite(client))
		case "edge":
			r.AddSuite(suite.NewEdgeSuite(client))
		}
	}

	result, err := r.Run(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running tests: %s\n", err)
		return 1
	}

	// Format and output results.
	formatter := output.NewFormatter(cfg.OutputFormat)
	if err := formatter.Format(os.Stdout, result); err != nil {
		fmt.Fprintf(os.Stderr, "error formatting output: %s\n", err)
		return 1
	}

	if result.Success() {
		return 0
	}
	return 1
}

func runBenchmark() int {
	cfg := parseArgs(os.Args[2:])

	if cfg.Command == "" && cfg.URL == "" {
		fmt.Fprintf(os.Stderr, "error: --cmd or --url required\n")
		return 2
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	client, err := createClient(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating client: %s\n", err)
		return 2
	}

	if err := client.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error starting server: %s\n", err)
		return 3
	}
	defer client.Close()

	if _, err := client.Initialize(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error during initialize: %s\n", err)
		return 3
	}

	toolName := ""
	if len(cfg.Tests) > 0 {
		toolName = cfg.Tests[0].Name
	}

	benchCfg := bench.Config{
		Iterations:  cfg.BenchIterations,
		Concurrency: cfg.BenchConcurrency,
		ToolName:    toolName,
	}

	result, err := bench.RunBenchmark(ctx, client, benchCfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "benchmark error: %s\n", err)
		return 1
	}

	if cfg.OutputFormat == "json" {
		bench.FormatJSON(os.Stdout, result)
	} else {
		bench.FormatReport(os.Stdout, result)
	}

	return 0
}

func runValidate() int {
	cfg := parseArgs(os.Args[2:])
	cfg.Suites = []string{"compliance"}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %s\n", err)
		return 2
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	client, err := createClient(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating client: %s\n", err)
		return 2
	}

	if err := client.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error starting server: %s\n", err)
		return 3
	}
	defer client.Close()

	if _, err := client.Initialize(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error during initialize: %s\n", err)
		return 3
	}

	r := runner.NewRunner(cfg)
	r.AddSuite(suite.NewComplianceSuite(client))

	result, err := r.Run(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running validation: %s\n", err)
		return 1
	}

	formatter := output.NewFormatter(cfg.OutputFormat)
	if err := formatter.Format(os.Stdout, result); err != nil {
		fmt.Fprintf(os.Stderr, "error formatting output: %s\n", err)
		return 1
	}

	if result.Success() {
		fmt.Println("\nValidation PASSED: Server is MCP compliant")
		return 0
	}
	fmt.Println("\nValidation FAILED: Server has compliance issues")
	return 1
}
