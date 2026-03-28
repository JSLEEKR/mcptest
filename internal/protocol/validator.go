package protocol

import (
	"encoding/json"
	"fmt"
)

// ValidateInitializeResult checks the initialize response for spec compliance.
func ValidateInitializeResult(result *InitializeResult) []string {
	var errors []string

	if result.ProtocolVersion == "" {
		errors = append(errors, "protocolVersion is required")
	}

	if result.ServerInfo.Name == "" {
		errors = append(errors, "serverInfo.name is required")
	}

	if result.ServerInfo.Version == "" {
		errors = append(errors, "serverInfo.version is required")
	}

	return errors
}

// ValidateTool checks a tool definition for spec compliance.
func ValidateTool(tool Tool) []string {
	var errors []string

	if tool.Name == "" {
		errors = append(errors, "tool name is required")
	}

	if len(tool.InputSchema) == 0 {
		errors = append(errors, fmt.Sprintf("tool %q: inputSchema is required", tool.Name))
	} else {
		var schema map[string]interface{}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			errors = append(errors, fmt.Sprintf("tool %q: inputSchema is not valid JSON: %v", tool.Name, err))
		} else {
			schemaType, ok := schema["type"]
			if !ok {
				errors = append(errors, fmt.Sprintf("tool %q: inputSchema must have a 'type' field", tool.Name))
			} else if schemaType != "object" {
				errors = append(errors, fmt.Sprintf("tool %q: inputSchema type must be 'object', got %q", tool.Name, schemaType))
			}
		}
	}

	return errors
}

// ValidateResource checks a resource definition for spec compliance.
func ValidateResource(res Resource) []string {
	var errors []string

	if res.URI == "" {
		errors = append(errors, "resource URI is required")
	}

	if res.Name == "" {
		errors = append(errors, "resource name is required")
	}

	return errors
}

// ValidatePrompt checks a prompt definition for spec compliance.
func ValidatePrompt(prompt Prompt) []string {
	var errors []string

	if prompt.Name == "" {
		errors = append(errors, "prompt name is required")
	}

	return errors
}

// ValidateContent checks a content item for spec compliance.
func ValidateContent(content Content) []string {
	var errors []string

	if content.Type == "" {
		errors = append(errors, "content type is required")
	}

	switch content.Type {
	case "text":
		// text field should be present (can be empty string)
	case "image":
		if content.Data == "" {
			errors = append(errors, "image content must have data field")
		}
		if content.MIMEType == "" {
			errors = append(errors, "image content must have mimeType field")
		}
	case "resource":
		if content.URI == "" {
			errors = append(errors, "resource content must have uri field")
		}
	default:
		errors = append(errors, fmt.Sprintf("unknown content type: %q", content.Type))
	}

	return errors
}

// ValidateToolCallResult checks a tool call result for spec compliance.
func ValidateToolCallResult(result *ToolCallResult) []string {
	var errors []string

	if len(result.Content) == 0 && !result.IsError {
		errors = append(errors, "tool call result must have at least one content item or isError must be true")
	}

	for i, c := range result.Content {
		for _, e := range ValidateContent(c) {
			errors = append(errors, fmt.Sprintf("content[%d]: %s", i, e))
		}
	}

	return errors
}

// ValidatePromptMessage checks a prompt message for spec compliance.
func ValidatePromptMessage(msg PromptMessage) []string {
	var errors []string

	if msg.Role == "" {
		errors = append(errors, "message role is required")
	}

	switch msg.Role {
	case "user", "assistant":
		// valid roles
	default:
		errors = append(errors, fmt.Sprintf("invalid message role: %q (expected 'user' or 'assistant')", msg.Role))
	}

	contentErrors := ValidateContent(msg.Content)
	errors = append(errors, contentErrors...)

	return errors
}
