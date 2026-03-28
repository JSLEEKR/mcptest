package transport

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"github.com/JSLEEKR/mcptest/internal/protocol"
)

// StdioTransport communicates with an MCP server via stdin/stdout.
type StdioTransport struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  io.ReadCloser
	scanner *bufio.Scanner
	mu      sync.Mutex

	// pending tracks in-flight requests awaiting responses.
	pending   map[interface{}]chan *protocol.Response
	pendingMu sync.Mutex

	// StderrOutput captures server stderr for diagnostics.
	StderrOutput []string
	stderrMu     sync.Mutex

	command string
	args    []string
	env     []string
	dir     string
	timeout time.Duration
}

// StdioOption configures a StdioTransport.
type StdioOption func(*StdioTransport)

// WithEnv sets environment variables for the server process.
func WithEnv(env []string) StdioOption {
	return func(s *StdioTransport) {
		s.env = env
	}
}

// WithDir sets the working directory for the server process.
func WithDir(dir string) StdioOption {
	return func(s *StdioTransport) {
		s.dir = dir
	}
}

// WithTimeout sets the response timeout.
func WithTimeout(d time.Duration) StdioOption {
	return func(s *StdioTransport) {
		s.timeout = d
	}
}

// NewStdioTransport creates a new stdio transport.
func NewStdioTransport(command string, args []string, opts ...StdioOption) *StdioTransport {
	t := &StdioTransport{
		command: command,
		args:    args,
		pending: make(map[interface{}]chan *protocol.Response),
		timeout: 30 * time.Second,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Start launches the MCP server process and begins reading responses.
func (s *StdioTransport) Start(ctx context.Context) error {
	s.cmd = exec.CommandContext(ctx, s.command, s.args...)
	if len(s.env) > 0 {
		s.cmd.Env = s.env
	}
	if s.dir != "" {
		s.cmd.Dir = s.dir
	}

	var err error
	s.stdin, err = s.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}

	s.stdout, err = s.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}

	s.stderr, err = s.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	s.scanner = bufio.NewScanner(s.stdout)
	s.scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer

	// Read stderr in background.
	go s.readStderr()

	// Read responses in background.
	go s.readResponses()

	return nil
}

func (s *StdioTransport) readStderr() {
	scanner := bufio.NewScanner(s.stderr)
	for scanner.Scan() {
		line := scanner.Text()
		s.stderrMu.Lock()
		s.StderrOutput = append(s.StderrOutput, line)
		s.stderrMu.Unlock()
	}
}

func (s *StdioTransport) readResponses() {
	for s.scanner.Scan() {
		line := s.scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var resp protocol.Response
		if err := json.Unmarshal(line, &resp); err != nil {
			continue
		}

		s.pendingMu.Lock()
		if ch, ok := s.pending[normalizeID(resp.ID)]; ok {
			ch <- &resp
			delete(s.pending, normalizeID(resp.ID))
		}
		s.pendingMu.Unlock()
	}
}

// normalizeID converts the JSON-decoded ID to a comparable string.
func normalizeID(id interface{}) string {
	switch v := id.(type) {
	case float64:
		return fmt.Sprintf("%d", int(v))
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}

// Send sends a request and waits for the corresponding response.
func (s *StdioTransport) Send(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	ch := make(chan *protocol.Response, 1)

	s.pendingMu.Lock()
	s.pending[normalizeID(req.ID)] = ch
	s.pendingMu.Unlock()

	if err := s.writeMessage(req); err != nil {
		s.pendingMu.Lock()
		delete(s.pending, normalizeID(req.ID))
		s.pendingMu.Unlock()
		return nil, err
	}

	select {
	case resp := <-ch:
		return resp, nil
	case <-ctx.Done():
		s.pendingMu.Lock()
		delete(s.pending, normalizeID(req.ID))
		s.pendingMu.Unlock()
		return nil, ctx.Err()
	case <-time.After(s.timeout):
		s.pendingMu.Lock()
		delete(s.pending, normalizeID(req.ID))
		s.pendingMu.Unlock()
		return nil, fmt.Errorf("timeout waiting for response to request %v", req.ID)
	}
}

// SendNotification sends a notification without waiting for a response.
func (s *StdioTransport) SendNotification(ctx context.Context, n *protocol.Notification) error {
	return s.writeMessage(n)
}

func (s *StdioTransport) writeMessage(msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	data = append(data, '\n')
	if _, err := s.stdin.Write(data); err != nil {
		return fmt.Errorf("write message: %w", err)
	}

	return nil
}

// Close terminates the server process.
func (s *StdioTransport) Close() error {
	if s.stdin != nil {
		s.stdin.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd.Wait()
	}
	return nil
}

// Type returns "stdio".
func (s *StdioTransport) Type() string {
	return "stdio"
}

// GetStderr returns captured stderr output.
func (s *StdioTransport) GetStderr() []string {
	s.stderrMu.Lock()
	defer s.stderrMu.Unlock()
	result := make([]string, len(s.StderrOutput))
	copy(result, s.StderrOutput)
	return result
}
