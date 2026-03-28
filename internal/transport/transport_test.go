package transport

import (
	"testing"
	"time"
)

func TestNewStdioTransport(t *testing.T) {
	tr := NewStdioTransport("node", []string{"server.js"})
	if tr == nil {
		t.Fatal("expected non-nil transport")
	}
	if tr.Type() != "stdio" {
		t.Errorf("expected type 'stdio', got %q", tr.Type())
	}
	if tr.command != "node" {
		t.Errorf("expected command 'node', got %q", tr.command)
	}
	if len(tr.args) != 1 || tr.args[0] != "server.js" {
		t.Errorf("expected args ['server.js'], got %v", tr.args)
	}
}

func TestStdioTransportOptions(t *testing.T) {
	tr := NewStdioTransport("python", []string{"srv.py"},
		WithEnv([]string{"FOO=bar"}),
		WithDir("/tmp"),
		WithTimeout(5*time.Second),
	)

	if len(tr.env) != 1 || tr.env[0] != "FOO=bar" {
		t.Errorf("expected env ['FOO=bar'], got %v", tr.env)
	}
	if tr.dir != "/tmp" {
		t.Errorf("expected dir '/tmp', got %q", tr.dir)
	}
	if tr.timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %s", tr.timeout)
	}
}

func TestStdioTransportDefaultTimeout(t *testing.T) {
	tr := NewStdioTransport("node", nil)
	if tr.timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %s", tr.timeout)
	}
}

func TestNormalizeID(t *testing.T) {
	tests := []struct {
		input interface{}
		want  string
	}{
		{float64(1), "1"},
		{float64(42), "42"},
		{"abc", "abc"},
		{nil, "<nil>"},
	}

	for _, tt := range tests {
		got := normalizeID(tt.input)
		if got != tt.want {
			t.Errorf("normalizeID(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNewSSETransport(t *testing.T) {
	tr := NewSSETransport("http://localhost:3000")
	if tr == nil {
		t.Fatal("expected non-nil transport")
	}
	if tr.Type() != "sse" {
		t.Errorf("expected type 'sse', got %q", tr.Type())
	}
	if tr.baseURL != "http://localhost:3000" {
		t.Errorf("expected baseURL 'http://localhost:3000', got %q", tr.baseURL)
	}
}

func TestSSETransportTrailingSlash(t *testing.T) {
	tr := NewSSETransport("http://localhost:3000/")
	if tr.baseURL != "http://localhost:3000" {
		t.Errorf("expected trailing slash removed, got %q", tr.baseURL)
	}
}

func TestSSETransportOptions(t *testing.T) {
	tr := NewSSETransport("http://localhost:3000",
		WithSSETimeout(10*time.Second),
	)
	if tr.timeout != 10*time.Second {
		t.Errorf("expected timeout 10s, got %s", tr.timeout)
	}
}

func TestSSETransportDefaultTimeout(t *testing.T) {
	tr := NewSSETransport("http://localhost:3000")
	if tr.timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %s", tr.timeout)
	}
}

func TestStdioTransportCloseWithoutStart(t *testing.T) {
	tr := NewStdioTransport("node", nil)
	// Close without starting should not panic.
	err := tr.Close()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSSETransportCloseWithoutStart(t *testing.T) {
	tr := NewSSETransport("http://localhost:3000")
	err := tr.Close()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStdioGetStderrEmpty(t *testing.T) {
	tr := NewStdioTransport("node", nil)
	stderr := tr.GetStderr()
	if len(stderr) != 0 {
		t.Errorf("expected empty stderr, got %d items", len(stderr))
	}
}
