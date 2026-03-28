// Package transport provides MCP transport implementations (stdio, SSE).
package transport

import (
	"context"
	"github.com/JSLEEKR/mcptest/internal/protocol"
)

// Transport defines the interface for MCP communication transports.
type Transport interface {
	// Start initializes the transport connection.
	Start(ctx context.Context) error

	// Send sends a JSON-RPC request and waits for a response.
	Send(ctx context.Context, req *protocol.Request) (*protocol.Response, error)

	// SendNotification sends a JSON-RPC notification (no response expected).
	SendNotification(ctx context.Context, n *protocol.Notification) error

	// Close shuts down the transport.
	Close() error

	// Type returns the transport type name.
	Type() string
}
