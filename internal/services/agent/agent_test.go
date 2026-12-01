package agent

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/BlackIQ/Rachel/internal/enums"
	"github.com/BlackIQ/Rachel/internal/models"
)

func TestBuildOllamaMessagesPreservesPersistedToolError(t *testing.T) {
	toolName := "get_home_temperature"
	messages := buildOllamaMessages([]models.Message{{
		Content:   "sensor offline",
		Role:      enums.Tool,
		ToolName:  &toolName,
		ToolError: true,
	}})
	if len(messages) != 1 {
		t.Fatalf("got %d messages, want 1", len(messages))
	}
	if messages[0].ToolName != toolName {
		t.Fatalf("ToolName = %q, want %q", messages[0].ToolName, toolName)
	}

	var envelope struct {
		IsError bool   `json:"isError"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(messages[0].Content), &envelope); err != nil {
		t.Fatalf("unmarshal tool history content: %v", err)
	}
	if !envelope.IsError || envelope.Content != "sensor offline" {
		t.Fatalf("error status/payload = (%t, %q), want (true, %q)", envelope.IsError, envelope.Content, "sensor offline")
	}
}

func TestToolCallFailurePreservesErrorDetails(t *testing.T) {
	wantMessage := "connection lost\n\x01"
	got := toolCallFailure(errors.New(wantMessage))
	if !got.IsError {
		t.Fatal("transport failure must be an error result")
	}

	var envelope struct {
		IsError bool   `json:"isError"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(got.ModelContent()), &envelope); err != nil {
		t.Fatalf("unmarshal model content: %v", err)
	}
	if !envelope.IsError || envelope.Content != wantMessage {
		t.Fatalf("unexpected failure payload: %+v", envelope)
	}
}
