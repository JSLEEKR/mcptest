// Package mcptest provides a reusable MCP test client for writing custom tests.
package mcptest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"

	"github.com/JSLEEKR/mcptest/internal/protocol"
	"github.com/JSLEEKR/mcptest/internal/transport"
)

// Client is a test-oriented MCP client.
type Client struct {
	transport transport.Transport
	idCounter int64
	caps      *protocol.InitializeResult
}

// NewStdioClient creates a client that communicates via stdio.
func NewStdioClient(command string, args []string, opts ...transport.StdioOption) *Client {
	return &Client{
		transport: transport.NewStdioTransport(command, args, opts...),
	}
}

// NewSSEClient creates a client that communicates via SSE.
func NewSSEClient(url string, opts ...transport.SSEOption) *Client {
	return &Client{
		transport: transport.NewSSETransport(url, opts...),
	}
}

// Start initializes the transport connection.
func (c *Client) Start(ctx context.Context) error {
	return c.transport.Start(ctx)
}

// Close shuts down the client.
func (c *Client) Close() error {
	return c.transport.Close()
}

// TransportType returns the transport type.
func (c *Client) TransportType() string {
	return c.transport.Type()
}

func (c *Client) nextID() int64 {
	return atomic.AddInt64(&c.idCounter, 1)
}

// Initialize performs the MCP initialize handshake.
func (c *Client) Initialize(ctx context.Context) (*protocol.InitializeResult, error) {
	params := protocol.InitializeParams{
		ProtocolVersion: protocol.MCPProtocolVersion,
		Capabilities: protocol.ClientCaps{
			Roots: &protocol.RootsCap{ListChanged: true},
		},
		ClientInfo: protocol.Implementation{
			Name:    "mcptest",
			Version: "1.0.0",
		},
	}

	req, err := protocol.NewRequest(c.nextID(), "initialize", params)
	if err != nil {
		return nil, fmt.Errorf("create initialize request: %w", err)
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("send initialize: %w", err)
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.InitializeResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal initialize result: %w", err)
	}

	c.caps = &result

	// Send initialized notification.
	notif, err := protocol.NewNotification("notifications/initialized", nil)
	if err != nil {
		return nil, fmt.Errorf("create initialized notification: %w", err)
	}
	if err := c.transport.SendNotification(ctx, notif); err != nil {
		return nil, fmt.Errorf("send initialized notification: %w", err)
	}

	return &result, nil
}

// Capabilities returns the server capabilities from the initialize handshake.
func (c *Client) Capabilities() *protocol.InitializeResult {
	return c.caps
}

// ListTools calls tools/list.
func (c *Client) ListTools(ctx context.Context) (*protocol.ToolsListResult, error) {
	req, err := protocol.NewRequest(c.nextID(), "tools/list", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.ToolsListResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal tools/list result: %w", err)
	}

	return &result, nil
}

// CallTool calls tools/call with the given arguments.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]interface{}) (*protocol.ToolCallResult, error) {
	params := protocol.ToolCallParams{
		Name:      name,
		Arguments: args,
	}

	req, err := protocol.NewRequest(c.nextID(), "tools/call", params)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.ToolCallResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal tools/call result: %w", err)
	}

	return &result, nil
}

// ListResources calls resources/list.
func (c *Client) ListResources(ctx context.Context) (*protocol.ResourcesListResult, error) {
	req, err := protocol.NewRequest(c.nextID(), "resources/list", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.ResourcesListResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal resources/list result: %w", err)
	}

	return &result, nil
}

// ReadResource calls resources/read.
func (c *Client) ReadResource(ctx context.Context, uri string) (*protocol.ResourceReadResult, error) {
	params := protocol.ResourceReadParams{URI: uri}

	req, err := protocol.NewRequest(c.nextID(), "resources/read", params)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.ResourceReadResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal resources/read result: %w", err)
	}

	return &result, nil
}

// ListPrompts calls prompts/list.
func (c *Client) ListPrompts(ctx context.Context) (*protocol.PromptsListResult, error) {
	req, err := protocol.NewRequest(c.nextID(), "prompts/list", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.PromptsListResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal prompts/list result: %w", err)
	}

	return &result, nil
}

// GetPrompt calls prompts/get.
func (c *Client) GetPrompt(ctx context.Context, name string, args map[string]string) (*protocol.PromptGetResult, error) {
	params := protocol.PromptGetParams{
		Name:      name,
		Arguments: args,
	}

	req, err := protocol.NewRequest(c.nextID(), "prompts/get", params)
	if err != nil {
		return nil, err
	}

	resp, err := c.transport.Send(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, resp.Error
	}

	var result protocol.PromptGetResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal prompts/get result: %w", err)
	}

	return &result, nil
}

// SendRaw sends a raw JSON-RPC request and returns the raw response.
func (c *Client) SendRaw(ctx context.Context, method string, params interface{}) (*protocol.Response, error) {
	req, err := protocol.NewRequest(c.nextID(), method, params)
	if err != nil {
		return nil, err
	}

	return c.transport.Send(ctx, req)
}
