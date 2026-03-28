package protocol

import (
	"encoding/json"
	"testing"
)

func TestNewRequest(t *testing.T) {
	tests := []struct {
		name   string
		id     interface{}
		method string
		params interface{}
	}{
		{"with int id", 1, "test/method", nil},
		{"with string id", "abc", "test/method", nil},
		{"with params", 1, "tools/call", map[string]string{"name": "test"}},
		{"with nil params", 2, "tools/list", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := NewRequest(tt.id, tt.method, tt.params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if req.JSONRPC != JSONRPCVersion {
				t.Errorf("expected jsonrpc %q, got %q", JSONRPCVersion, req.JSONRPC)
			}
			if req.Method != tt.method {
				t.Errorf("expected method %q, got %q", tt.method, req.Method)
			}
			if req.ID != tt.id {
				t.Errorf("expected id %v, got %v", tt.id, req.ID)
			}
		})
	}
}

func TestNewRequestMarshal(t *testing.T) {
	req, err := NewRequest(1, "tools/call", map[string]string{"name": "echo"})
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc 2.0, got %v", parsed["jsonrpc"])
	}
	if parsed["method"] != "tools/call" {
		t.Errorf("expected method tools/call, got %v", parsed["method"])
	}
}

func TestNewNotification(t *testing.T) {
	n, err := NewNotification("notifications/initialized", nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.JSONRPC != JSONRPCVersion {
		t.Errorf("expected jsonrpc %q, got %q", JSONRPCVersion, n.JSONRPC)
	}
	if n.Method != "notifications/initialized" {
		t.Errorf("expected method notifications/initialized, got %q", n.Method)
	}
}

func TestNewNotificationWithParams(t *testing.T) {
	params := map[string]string{"key": "value"}
	n, err := NewNotification("test/notify", params)
	if err != nil {
		t.Fatal(err)
	}
	if n.Params == nil {
		t.Error("expected params to be set")
	}
}

func TestParseResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			"valid success response",
			`{"jsonrpc":"2.0","id":1,"result":{"key":"value"}}`,
			false,
		},
		{
			"valid error response",
			`{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"Method not found"}}`,
			false,
		},
		{
			"invalid json",
			`not json`,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := ParseResponse([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Error("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.JSONRPC != "2.0" {
				t.Errorf("expected jsonrpc 2.0, got %q", resp.JSONRPC)
			}
		})
	}
}

func TestValidateResponse(t *testing.T) {
	tests := []struct {
		name      string
		resp      Response
		wantCount int
	}{
		{
			"valid success",
			Response{JSONRPC: "2.0", ID: float64(1), Result: json.RawMessage(`{}`)},
			0,
		},
		{
			"valid error",
			Response{JSONRPC: "2.0", ID: float64(1), Error: &RPCError{Code: -32601, Message: "not found"}},
			0,
		},
		{
			"wrong version",
			Response{JSONRPC: "1.0", ID: float64(1), Result: json.RawMessage(`{}`)},
			1,
		},
		{
			"null id",
			Response{JSONRPC: "2.0", ID: nil, Result: json.RawMessage(`{}`)},
			1,
		},
		{
			"no result or error",
			Response{JSONRPC: "2.0", ID: float64(1)},
			1,
		},
		{
			"both result and error",
			Response{JSONRPC: "2.0", ID: float64(1), Result: json.RawMessage(`{}`), Error: &RPCError{Code: -1, Message: "err"}},
			1,
		},
		{
			"error with zero code",
			Response{JSONRPC: "2.0", ID: float64(1), Error: &RPCError{Code: 0, Message: "err"}},
			1,
		},
		{
			"error with empty message",
			Response{JSONRPC: "2.0", ID: float64(1), Error: &RPCError{Code: -1, Message: ""}},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateResponse(&tt.resp)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestValidateRequest(t *testing.T) {
	tests := []struct {
		name      string
		req       Request
		wantCount int
	}{
		{
			"valid request",
			Request{JSONRPC: "2.0", ID: 1, Method: "tools/list"},
			0,
		},
		{
			"wrong version",
			Request{JSONRPC: "1.0", ID: 1, Method: "tools/list"},
			1,
		},
		{
			"empty method",
			Request{JSONRPC: "2.0", ID: 1, Method: ""},
			1,
		},
		{
			"both errors",
			Request{JSONRPC: "1.0", ID: 1, Method: ""},
			2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := ValidateRequest(&tt.req)
			if len(errors) != tt.wantCount {
				t.Errorf("expected %d errors, got %d: %v", tt.wantCount, len(errors), errors)
			}
		})
	}
}

func TestRPCErrorError(t *testing.T) {
	e := &RPCError{Code: -32601, Message: "Method not found"}
	got := e.Error()
	if got != "JSON-RPC error -32601: Method not found" {
		t.Errorf("unexpected error string: %s", got)
	}
}

func TestErrorCodes(t *testing.T) {
	if ParseError != -32700 {
		t.Errorf("ParseError = %d, want -32700", ParseError)
	}
	if InvalidRequest != -32600 {
		t.Errorf("InvalidRequest = %d, want -32600", InvalidRequest)
	}
	if MethodNotFound != -32601 {
		t.Errorf("MethodNotFound = %d, want -32601", MethodNotFound)
	}
	if InvalidParams != -32602 {
		t.Errorf("InvalidParams = %d, want -32602", InvalidParams)
	}
	if InternalError != -32603 {
		t.Errorf("InternalError = %d, want -32603", InternalError)
	}
}
