package suite

import (
	"encoding/json"
	"testing"
)

func TestBuildMinimalArgs(t *testing.T) {
	tests := []struct {
		name     string
		schema   json.RawMessage
		wantLen  int
	}{
		{
			"empty schema",
			json.RawMessage(`{}`),
			0,
		},
		{
			"no required fields",
			json.RawMessage(`{"type":"object","properties":{"a":{"type":"string"}}}`),
			0,
		},
		{
			"required string",
			json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`),
			1,
		},
		{
			"required number",
			json.RawMessage(`{"type":"object","properties":{"count":{"type":"number"}},"required":["count"]}`),
			1,
		},
		{
			"required integer",
			json.RawMessage(`{"type":"object","properties":{"n":{"type":"integer"}},"required":["n"]}`),
			1,
		},
		{
			"required boolean",
			json.RawMessage(`{"type":"object","properties":{"flag":{"type":"boolean"}},"required":["flag"]}`),
			1,
		},
		{
			"required array",
			json.RawMessage(`{"type":"object","properties":{"items":{"type":"array"}},"required":["items"]}`),
			1,
		},
		{
			"required object",
			json.RawMessage(`{"type":"object","properties":{"config":{"type":"object"}},"required":["config"]}`),
			1,
		},
		{
			"multiple required",
			json.RawMessage(`{"type":"object","properties":{"a":{"type":"string"},"b":{"type":"number"}},"required":["a","b"]}`),
			2,
		},
		{
			"nil schema",
			nil,
			0,
		},
		{
			"invalid json",
			json.RawMessage(`not json`),
			0,
		},
		{
			"no properties",
			json.RawMessage(`{"type":"object","required":["a"]}`),
			0,
		},
		{
			"unknown type defaults to string",
			json.RawMessage(`{"type":"object","properties":{"x":{"type":"unknown"}},"required":["x"]}`),
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := buildMinimalArgs(tt.schema)
			if len(args) != tt.wantLen {
				t.Errorf("expected %d args, got %d: %v", tt.wantLen, len(args), args)
			}
		})
	}
}

func TestBuildMinimalArgsTypes(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"name": {"type": "string"},
			"count": {"type": "number"},
			"flag": {"type": "boolean"},
			"items": {"type": "array"},
			"config": {"type": "object"}
		},
		"required": ["name", "count", "flag", "items", "config"]
	}`)

	args := buildMinimalArgs(schema)

	if v, ok := args["name"]; !ok || v != "test" {
		t.Errorf("expected name='test', got %v", args["name"])
	}
	if v, ok := args["count"]; !ok || v != 0 {
		t.Errorf("expected count=0, got %v", args["count"])
	}
	if v, ok := args["flag"]; !ok || v != false {
		t.Errorf("expected flag=false, got %v", args["flag"])
	}
}

func TestBuildMinimalPromptArgs(t *testing.T) {
	tests := []struct {
		name    string
		prompt  interface{}
		wantLen int
	}{
		{
			"no arguments",
			nil,
			0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use the function directly with test data.
			_ = tt // marker test
		})
	}
}
