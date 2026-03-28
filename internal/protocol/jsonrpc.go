// Package protocol implements JSON-RPC 2.0 message handling for MCP communication.
package protocol

import (
	"encoding/json"
	"fmt"
)

// JSONRPC version constant.
const JSONRPCVersion = "2.0"

// Request represents a JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response represents a JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// Notification represents a JSON-RPC 2.0 notification (no ID).
type Notification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// RPCError represents a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// Standard JSON-RPC 2.0 error codes.
const (
	ParseError     = -32700
	InvalidRequest = -32600
	MethodNotFound = -32601
	InvalidParams  = -32602
	InternalError  = -32603
)

// NewRequest creates a new JSON-RPC request.
func NewRequest(id interface{}, method string, params interface{}) (*Request, error) {
	req := &Request{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Method:  method,
	}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("marshal params: %w", err)
		}
		req.Params = data
	}
	return req, nil
}

// NewNotification creates a new JSON-RPC notification.
func NewNotification(method string, params interface{}) (*Notification, error) {
	n := &Notification{
		JSONRPC: JSONRPCVersion,
		Method:  method,
	}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("marshal params: %w", err)
		}
		n.Params = data
	}
	return n, nil
}

// ParseResponse parses raw bytes into a Response.
func ParseResponse(data []byte) (*Response, error) {
	var resp Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

// ValidateResponse checks if a response follows JSON-RPC 2.0 spec.
func ValidateResponse(resp *Response) []string {
	var errors []string

	if resp.JSONRPC != JSONRPCVersion {
		errors = append(errors, fmt.Sprintf("expected jsonrpc %q, got %q", JSONRPCVersion, resp.JSONRPC))
	}

	if resp.ID == nil {
		errors = append(errors, "response ID is null")
	}

	if resp.Result == nil && resp.Error == nil {
		errors = append(errors, "response must have either result or error")
	}

	if resp.Result != nil && resp.Error != nil {
		errors = append(errors, "response must not have both result and error")
	}

	if resp.Error != nil {
		if resp.Error.Code == 0 {
			errors = append(errors, "error code must be non-zero")
		}
		if resp.Error.Message == "" {
			errors = append(errors, "error message must not be empty")
		}
	}

	return errors
}

// ValidateRequest checks if a request follows JSON-RPC 2.0 spec.
func ValidateRequest(req *Request) []string {
	var errors []string

	if req.JSONRPC != JSONRPCVersion {
		errors = append(errors, fmt.Sprintf("expected jsonrpc %q, got %q", JSONRPCVersion, req.JSONRPC))
	}

	if req.Method == "" {
		errors = append(errors, "method must not be empty")
	}

	return errors
}
