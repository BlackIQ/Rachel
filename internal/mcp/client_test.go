package mcp

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSerializeToolResult(t *testing.T) {
	tests := []struct {
		name        string
		result      *mcp.CallToolResult
		wantContent string
		wantError   bool
	}{
		{
			name: "structured success",
			result: &mcp.CallToolResult{
				StructuredContent: map[string]any{"temperature": 21},
			},
			wantContent: `{"temperature":21}`,
		},
		{
			name: "structured error",
			result: &mcp.CallToolResult{
				StructuredContent: map[string]any{"message": "sensor offline"},
				IsError:           true,
			},
			wantContent: `{"message":"sensor offline"}`,
			wantError:   true,
		},
		{
			name: "text success",
			result: &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "21 degrees"}},
			},
			wantContent: "21 degrees",
		},
		{
			name: "text error",
			result: &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "sensor offline"}},
				IsError: true,
			},
			wantContent: "sensor offline",
			wantError:   true,
		},
		{
			name: "text error with JSON content",
			result: &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: `{"message":"sensor offline"}`}},
				IsError: true,
			},
			wantContent: `{"message":"sensor offline"}`,
			wantError:   true,
		},
		{
			name:        "empty success",
			result:      &mcp.CallToolResult{},
			wantContent: `{"success":true}`,
		},
		{
			name:        "empty error",
			result:      &mcp.CallToolResult{IsError: true},
			wantContent: `{"success":false,"error":"tool returned error"}`,
			wantError:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := serializeToolResult(test.result)
			if got.Content != test.wantContent {
				t.Errorf("Content = %q, want %q", got.Content, test.wantContent)
			}
			if got.IsError != test.wantError {
				t.Errorf("IsError = %t, want %t", got.IsError, test.wantError)
			}

			modelContent := got.ModelContent()
			if !test.wantError {
				if modelContent != test.wantContent {
					t.Errorf("ModelContent = %q, want unchanged content %q", modelContent, test.wantContent)
				}
				return
			}

			var envelope struct {
				IsError bool   `json:"isError"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal([]byte(modelContent), &envelope); err != nil {
				t.Fatalf("unmarshal model content: %v", err)
			}
			if !envelope.IsError {
				t.Error("model content did not preserve the error status")
			}
			if envelope.Content != test.wantContent {
				t.Errorf("model content payload = %q, want %q", envelope.Content, test.wantContent)
			}
		})
	}
}

func TestSerializeNilToolResultIsError(t *testing.T) {
	got := serializeToolResult(nil)
	if !got.IsError {
		t.Fatal("nil result must be an error")
	}
	if got.Content != `{"success":false,"error":"empty result"}` {
		t.Fatalf("Content = %q", got.Content)
	}
}
