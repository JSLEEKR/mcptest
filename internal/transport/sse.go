package transport

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/JSLEEKR/mcptest/internal/protocol"
)

// SSETransport communicates with an MCP server via HTTP + Server-Sent Events.
type SSETransport struct {
	baseURL    string
	httpClient *http.Client
	pending    map[string]chan *protocol.Response
	pendingMu  sync.Mutex
	cancelFn   context.CancelFunc
	timeout    time.Duration
	messageURL string
}

// SSEOption configures an SSETransport.
type SSEOption func(*SSETransport)

// WithSSETimeout sets the response timeout for SSE transport.
func WithSSETimeout(d time.Duration) SSEOption {
	return func(s *SSETransport) {
		s.timeout = d
	}
}

// NewSSETransport creates a new SSE transport.
func NewSSETransport(baseURL string, opts ...SSEOption) *SSETransport {
	t := &SSETransport{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 60 * time.Second},
		pending:    make(map[string]chan *protocol.Response),
		timeout:    30 * time.Second,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Start connects to the SSE endpoint and begins reading events.
func (s *SSETransport) Start(ctx context.Context) error {
	ctx, s.cancelFn = context.WithCancel(ctx)

	// Connect to SSE endpoint.
	req, err := http.NewRequestWithContext(ctx, "GET", s.baseURL+"/sse", nil)
	if err != nil {
		return fmt.Errorf("create SSE request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connect to SSE endpoint: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return fmt.Errorf("SSE endpoint returned status %d", resp.StatusCode)
	}

	go s.readSSEEvents(resp.Body)

	// Wait a bit for the endpoint event to arrive.
	time.Sleep(100 * time.Millisecond)

	if s.messageURL == "" {
		s.messageURL = s.baseURL + "/message"
	}

	return nil
}

func (s *SSETransport) readSSEEvents(body io.ReadCloser) {
	defer body.Close()
	scanner := bufio.NewScanner(body)

	var eventType string
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "event:") {
			eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}

		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))

			switch eventType {
			case "endpoint":
				if strings.HasPrefix(data, "/") {
					s.messageURL = s.baseURL + data
				} else {
					s.messageURL = data
				}
			case "message":
				var resp protocol.Response
				if err := json.Unmarshal([]byte(data), &resp); err == nil {
					s.pendingMu.Lock()
					if ch, ok := s.pending[normalizeID(resp.ID)]; ok {
						ch <- &resp
						delete(s.pending, normalizeID(resp.ID))
					}
					s.pendingMu.Unlock()
				}
			}
			eventType = ""
		}
	}
}

// Send sends a request via HTTP POST and waits for the SSE response.
func (s *SSETransport) Send(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	ch := make(chan *protocol.Response, 1)

	key := normalizeID(req.ID)
	s.pendingMu.Lock()
	s.pending[key] = ch
	s.pendingMu.Unlock()

	data, err := json.Marshal(req)
	if err != nil {
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := s.messageURL
	if url == "" {
		url = s.baseURL + "/message"
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := s.httpClient.Do(httpReq)
	if err != nil {
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("send HTTP request: %w", err)
	}
	httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK && httpResp.StatusCode != http.StatusAccepted {
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("server returned status %d", httpResp.StatusCode)
	}

	select {
	case resp := <-ch:
		return resp, nil
	case <-ctx.Done():
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, ctx.Err()
	case <-time.After(s.timeout):
		s.pendingMu.Lock()
		delete(s.pending, key)
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("timeout waiting for SSE response to request %v", req.ID)
	}
}

// SendNotification sends a notification via HTTP POST.
func (s *SSETransport) SendNotification(ctx context.Context, n *protocol.Notification) error {
	data, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	url := s.messageURL
	if url == "" {
		url = s.baseURL + "/message"
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("send notification: %w", err)
	}
	httpResp.Body.Close()

	return nil
}

// Close disconnects from the SSE endpoint.
func (s *SSETransport) Close() error {
	if s.cancelFn != nil {
		s.cancelFn()
	}
	return nil
}

// Type returns "sse".
func (s *SSETransport) Type() string {
	return "sse"
}
