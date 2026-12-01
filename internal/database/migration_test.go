package database

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/BlackIQ/Rachel/internal/enums"
	"github.com/BlackIQ/Rachel/internal/models"
)

func TestToolErrorPersistsAndSerializes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "messages.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	connection, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := connection.Close(); err != nil {
			t.Errorf("close database connection: %v", err)
		}
	})
	connection.SetMaxOpenConns(1)

	if err := Migration(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	chat := models.Chat{ID: uuid.New(), Title: "tool errors"}
	if err := db.Create(&chat).Error; err != nil {
		t.Fatalf("create chat: %v", err)
	}
	toolName := "get_home_temperature"
	want := models.Message{
		ID:        uuid.New(),
		Content:   "sensor offline",
		Role:      enums.Tool,
		ToolName:  &toolName,
		ToolError: true,
		ChatID:    chat.ID,
	}
	if err := db.Create(&want).Error; err != nil {
		t.Fatalf("create tool message: %v", err)
	}

	var got models.Message
	if err := db.First(&got, "id = ?", want.ID).Error; err != nil {
		t.Fatalf("reload tool message: %v", err)
	}
	if !got.ToolError {
		t.Fatal("tool_error was not preserved in SQLite")
	}

	response, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal tool message response: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(response, &fields); err != nil {
		t.Fatalf("unmarshal tool message response: %v", err)
	}
	if fields["tool_error"] != true {
		t.Fatalf("tool_error JSON = %v, want true", fields["tool_error"])
	}
}
