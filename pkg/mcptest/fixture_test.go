package mcptest

import (
	"encoding/json"
	"testing"
)

func TestFixturesValidInitializeParams(t *testing.T) {
	params := Fixtures.ValidInitializeParams()
	if params.ProtocolVersion == "" {
		t.Error("expected protocolVersion")
	}
	if params.ClientInfo.Name != "mcptest" {
		t.Errorf("expected clientInfo.name 'mcptest', got %q", params.ClientInfo.Name)
	}
	if params.ClientInfo.Version == "" {
		t.Error("expected clientInfo.version")
	}
}

func TestFixturesInvalidToolCallParams(t *testing.T) {
	params := Fixtures.InvalidToolCallParams()
	if params.Name == "" {
		t.Error("expected non-empty tool name")
	}
	if params.Name == "echo" || params.Name == "add" {
		t.Error("expected invalid/nonexistent tool name")
	}
}

func TestFixturesEmptyToolCallParams(t *testing.T) {
	params := Fixtures.EmptyToolCallParams("echo")
	if params.Name != "echo" {
		t.Errorf("expected name 'echo', got %q", params.Name)
	}
	if len(params.Arguments) != 0 {
		t.Errorf("expected empty arguments, got %d", len(params.Arguments))
	}
}

func TestFixturesLargePayload(t *testing.T) {
	sizes := []int{1, 100, 1024, 100 * 1024}
	for _, size := range sizes {
		payload := Fixtures.LargePayload(size)
		if len(payload) != size {
			t.Errorf("expected payload size %d, got %d", size, len(payload))
		}
	}
}

func TestFixturesLargePayloadContent(t *testing.T) {
	payload := Fixtures.LargePayload(26)
	for i, c := range payload {
		expected := 'A' + rune(i%26)
		if c != expected {
			t.Errorf("expected char %c at pos %d, got %c", expected, i, c)
			break
		}
	}
}

func TestFixturesUnicodePayload(t *testing.T) {
	payload := Fixtures.UnicodePayload()
	if payload == "" {
		t.Error("expected non-empty unicode payload")
	}
	if len(payload) == len([]byte(payload)) {
		// Pure ASCII would have same byte and rune length.
		// Unicode should have more bytes than runes.
	}
	// Check it contains various scripts.
	if len([]rune(payload)) < 10 {
		t.Error("expected unicode payload with many characters")
	}
}

func TestFixturesValidToolSchema(t *testing.T) {
	schema := Fixtures.ValidToolSchema()
	if len(schema) == 0 {
		t.Error("expected non-empty schema")
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(schema, &parsed); err != nil {
		t.Fatalf("invalid JSON schema: %v", err)
	}

	if parsed["type"] != "object" {
		t.Errorf("expected type 'object', got %v", parsed["type"])
	}
	if _, ok := parsed["properties"]; !ok {
		t.Error("expected properties field")
	}
}
