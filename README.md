<div align="center">

# mcptest

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue?style=for-the-badge)](LICENSE)
[![Tests](https://img.shields.io/badge/Tests-221-brightgreen?style=for-the-badge)](.)
[![MCP](https://img.shields.io/badge/MCP-2024--11--05-purple?style=for-the-badge)](https://modelcontextprotocol.io/)

**CLI testing framework for MCP (Model Context Protocol) servers.**

Validate protocol compliance, test tools/resources/prompts, benchmark performance, and ensure spec conformance for CI/CD pipelines.

</div>

---

## Why This Exists

MCP is the dominant protocol for AI agent tool integration. Thousands of MCP servers exist, but there is **no dedicated testing framework**. Server authors write ad-hoc tests or test manually with `mcp-inspector`. This means:

- **Incomplete protocol compliance** -- missing error codes, malformed responses silently pass
- **No regression testing** across MCP spec versions
- **No CI/CD integration** for MCP server validation
- **No performance benchmarking** for tool call latency

mcptest fills this gap. It is the `pytest` for MCP servers.

## Quick Start

### Install

```bash
go install github.com/JSLEEKR/mcptest/cmd/mcptest@latest
```

### Run All Tests

```bash
# Test a stdio MCP server
mcptest run --cmd "node server.js"

# Test a Python MCP server
mcptest run --cmd "python server.py"

# Test a Go MCP server
mcptest run --cmd "go run ./server"

# Test an SSE MCP server
mcptest run --url http://localhost:3000/sse
```

### Output

```
mcptest - MCP Server Testing Framework
==================================================
Server: node server.js
Transport: stdio

Suite: compliance (9 passed, 0 failed, 0 skipped, 0 errors)
--------------------------------------------------
  [PASS] initialize handshake - server: my-server v1.0.0 (0.012s)
  [PASS] initialize response has protocolVersion - protocol version: 2024-11-05 (0.000s)
  [PASS] initialize response has serverInfo - my-server v1.0.0 (0.000s)
  [PASS] initialize response has capabilities - capabilities: [tools resources] (0.000s)
  [PASS] json-rpc version is 2.0 (0.005s)
  [PASS] response has valid id (0.004s)
  [PASS] unknown method returns error - error code: -32601 (0.003s)
  [PASS] invalid params returns error - error code: -32602 (0.003s)
  [PASS] notification handling - server stable after notifications (0.004s)

Suite: tools (6 passed, 0 failed, 0 skipped, 0 errors)
--------------------------------------------------
  [PASS] tools/list returns valid response - found 3 tools (0.005s)
  [PASS] tools have required fields - all 3 tools have required fields (0.000s)
  [PASS] tools have valid input schemas - all 3 tools have valid schemas (0.000s)
  [PASS] tools/call with valid tool - tool "echo" returned 1 content items (0.008s)
  [PASS] tools/call with unknown tool returns error (0.003s)
  [PASS] tools/call result has valid content - tool call result content is valid (0.007s)

==================================================
20 tests: 20 passed, 0 failed, 0 skipped, 0 errors (0.15s)
RESULT: PASS
```

## Test Suites

### Compliance Suite

Tests MCP protocol compliance:

| Test | What it checks |
|------|---------------|
| Initialize handshake | Server responds to `initialize` with valid result |
| Protocol version | `protocolVersion` field is present |
| Server info | `serverInfo.name` and `serverInfo.version` are present |
| Capabilities | Server declares capabilities correctly |
| JSON-RPC version | All responses have `jsonrpc: "2.0"` |
| Response ID | Response IDs match request IDs |
| Unknown method | Server returns proper error for unknown methods |
| Invalid params | Server returns error for malformed parameters |
| Notifications | Server remains stable after receiving notifications |

### Tools Suite

Tests MCP tools functionality:

| Test | What it checks |
|------|---------------|
| tools/list | Returns valid response with tool definitions |
| Required fields | Every tool has `name` and `inputSchema` |
| Input schemas | Every `inputSchema` is valid JSON Schema with `type: "object"` |
| tools/call | Calling a valid tool returns content |
| Unknown tool | Calling non-existent tool returns error |
| Content validation | Tool call results have valid content types |

### Resources Suite

Tests MCP resources functionality:

| Test | What it checks |
|------|---------------|
| resources/list | Returns valid response with resource definitions |
| Required fields | Every resource has `uri` and `name` |
| resources/read | Reading a valid resource returns content |
| Invalid URI | Reading non-existent resource returns error |

### Prompts Suite

Tests MCP prompts functionality:

| Test | What it checks |
|------|---------------|
| prompts/list | Returns valid response with prompt definitions |
| Required fields | Every prompt has `name` |
| prompts/get | Getting a prompt returns messages array |
| Unknown prompt | Getting non-existent prompt returns error |
| Message roles | All prompt messages have valid roles (`user` or `assistant`) |

### Edge Cases Suite

Tests robustness and error handling:

| Test | What it checks |
|------|---------------|
| Concurrent calls | 5 simultaneous tool calls don't crash the server |
| Large payloads | 100KB payload doesn't crash the server |
| Unicode handling | Multi-script unicode input is handled correctly |
| Empty arguments | Tools handle missing arguments gracefully |
| Rapid sequential | 20 rapid sequential calls don't cause instability |
| Special characters | Tool names with special chars are rejected properly |

## CLI Reference

### Run Tests

```bash
# Run all default suites (compliance, tools, resources, prompts)
mcptest run --cmd "node server.js"

# Run specific suite
mcptest run --cmd "node server.js" --suite compliance
mcptest run --cmd "node server.js" --suite tools
mcptest run --cmd "node server.js" --suite edge

# Run multiple suites
mcptest run --cmd "node server.js" --suite compliance --suite tools

# Output formats
mcptest run --cmd "node server.js" --output json    # JSON for CI parsing
mcptest run --cmd "node server.js" --output junit   # JUnit XML for CI integration
mcptest run --cmd "node server.js" --output text    # Human-readable (default)

# Custom timeout
mcptest run --cmd "node server.js" --timeout 60

# Verbose output
mcptest run --cmd "node server.js" -v

# Custom test file
mcptest run --cmd "node server.js" --file tests.yaml
```

### Benchmark

```bash
# Benchmark first available tool (100 iterations)
mcptest bench --cmd "node server.js"

# Benchmark specific tool
mcptest bench --cmd "node server.js" --tool echo

# Custom iterations
mcptest bench --cmd "node server.js" --iterations 500

# JSON output
mcptest bench --cmd "node server.js" --output json
```

#### Benchmark Output

```
mcptest benchmark report
==================================================
Tool: echo
Iterations: 100
Concurrency: 1

Latency:
  Min:  1.2ms
  P50:  3.5ms
  P95:  8.1ms
  P99:  12.4ms
  Max:  15.2ms
  Mean: 4.1ms

Throughput: 243.90 calls/sec
Total time: 410ms
Errors: 0 (0.0%)
==================================================
```

### Validate

Quick compliance-only check:

```bash
mcptest validate --cmd "node server.js"
```

## Custom Test Files

Define custom tests in YAML:

```yaml
tests:
  - name: "echo returns input"
    method: "tools/call"
    params:
      name: "echo"
      arguments:
        message: "hello world"
    expect:
      content:
        - type: "text"
          text: "hello world"

  - name: "add returns sum"
    method: "tools/call"
    params:
      name: "add"
      arguments:
        a: 1
        b: 2
    expect:
      content:
        - type: "text"
          text: "3"

  - name: "unknown tool returns error"
    method: "tools/call"
    params:
      name: "nonexistent"
    expect:
      error:
        code: -32602
```

Run with:

```bash
mcptest run --cmd "node server.js" --file tests.yaml
```

## CI/CD Integration

### GitHub Actions

```yaml
name: MCP Server Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - run: go install github.com/JSLEEKR/mcptest/cmd/mcptest@latest
      - run: npm install  # or pip install, etc.
      - run: mcptest run --cmd "node server.js" --output junit > results.xml
      - uses: dorny/test-reporter@v1
        if: always()
        with:
          name: MCP Tests
          path: results.xml
          reporter: java-junit
```

### GitLab CI

```yaml
mcp-test:
  stage: test
  script:
    - go install github.com/JSLEEKR/mcptest/cmd/mcptest@latest
    - mcptest run --cmd "node server.js" --output junit > results.xml
  artifacts:
    reports:
      junit: results.xml
```

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All tests passed |
| 1 | One or more tests failed |
| 2 | Configuration error |
| 3 | Server connection error |

## Programmatic Usage

Use the `pkg/mcptest` package in your Go tests:

```go
package myserver_test

import (
    "context"
    "testing"

    "github.com/JSLEEKR/mcptest/pkg/mcptest"
)

func TestMyMCPServer(t *testing.T) {
    client := mcptest.NewStdioClient("go", []string{"run", "./cmd/server"})
    ctx := context.Background()

    if err := client.Start(ctx); err != nil {
        t.Fatal(err)
    }
    defer client.Close()

    caps, err := client.Initialize(ctx)
    if err != nil {
        t.Fatal(err)
    }

    t.Logf("Connected to %s v%s", caps.ServerInfo.Name, caps.ServerInfo.Version)

    // Test tools
    tools, err := client.ListTools(ctx)
    if err != nil {
        t.Fatal(err)
    }

    if err := mcptest.AssertToolExists(tools.Tools, "my-tool"); err != nil {
        t.Fatal(err)
    }

    // Call a tool
    result, err := client.CallTool(ctx, "my-tool", map[string]interface{}{
        "input": "test",
    })
    if err != nil {
        t.Fatal(err)
    }

    if err := mcptest.AssertContentContains(result, "expected output"); err != nil {
        t.Fatal(err)
    }
}
```

## Architecture

```
mcptest/
├── cmd/mcptest/          # CLI entrypoint
├── internal/
│   ├── protocol/         # JSON-RPC 2.0 + MCP message types & validation
│   ├── transport/        # Stdio and SSE transport implementations
│   ├── runner/           # Test runner orchestrator
│   ├── suite/            # Built-in test suites (compliance, tools, etc.)
│   ├── bench/            # Performance benchmarking
│   ├── config/           # Configuration loading (YAML/JSON)
│   └── output/           # Output formatters (text, JSON, JUnit XML)
└── pkg/mcptest/          # Public API (client, assertions, fixtures)
```

## Supported Transports

| Transport | Flag | Status |
|-----------|------|--------|
| stdio | `--cmd "..."` | Fully supported |
| SSE | `--url "..."` | Fully supported |

## MCP Spec Compliance

mcptest validates against the [MCP specification](https://spec.modelcontextprotocol.io/) version `2024-11-05`:

- JSON-RPC 2.0 message format
- Initialize handshake with capability negotiation
- Tool definitions with JSON Schema input validation
- Resource definitions with URI and MIME types
- Prompt definitions with argument handling
- Standard error codes (-32700 to -32603)
- Notification handling

## License

MIT
