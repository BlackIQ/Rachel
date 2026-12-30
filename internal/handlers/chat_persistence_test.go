package handlers

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/BlackIQ/Rachel/internal/database"
	"github.com/BlackIQ/Rachel/internal/enums"
	"github.com/BlackIQ/Rachel/internal/models"
)

func newTestChat(t *testing.T) models.Chat {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := database.InitDB(); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	chat := models.Chat{ID: uuid.New(), Title: "chat", UpdatedAt: time.Unix(1, 0)}
	if err := db.Create(&chat).Error; err != nil {
		t.Fatal(err)
	}
	return chat
}

func TestDeleteChatDatabaseError(t *testing.T) {
	chat := newTestChat(t)
	db := database.GetDB()
	if err := db.Exec(`CREATE TRIGGER reject_delete BEFORE UPDATE OF deleted_at ON chats
		BEGIN SELECT RAISE(ABORT, 'delete failed'); END`).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.DELETE("/chats/:id", DeleteChat)
	check := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/chats/"+chat.ID.String(), nil))
		if w.Code != want || strings.Contains(w.Body.String(), "delete failed") {
			t.Fatalf("delete returned %d %s, want %d", w.Code, w.Body, want)
		}
	}
	check(http.StatusInternalServerError)
	if err := db.Exec("DROP TRIGGER reject_delete").Error; err != nil {
		t.Fatal(err)
	}
	check(http.StatusNoContent)
	check(http.StatusNotFound)
}

func TestCreateMessageChatTimestamp(t *testing.T) {
	chat := newTestChat(t)
	db := database.GetDB()
	if err := db.Exec(`CREATE TRIGGER reject_timestamp BEFORE UPDATE OF updated_at ON chats
		BEGIN SELECT RAISE(ABORT, 'timestamp failed'); END`).Error; err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	run := func(context.Context, []models.Message) ([]models.Message, error) {
		return []models.Message{{Role: enums.Assistant, Content: "reply"}}, nil
	}
	router := gin.New()
	router.POST("/chats/:chatID/messages", func(ctx *gin.Context) { createMessage(ctx, run) })
	send := func() {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/chats/"+chat.ID.String()+"/messages", strings.NewReader(`{"content":"hi"}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), "reply") || strings.Contains(w.Body.String(), "timestamp failed") {
			t.Fatalf("send returned %d %s", w.Code, w.Body)
		}
	}

	send()
	if !strings.Contains(logs.String(), "timestamp failed") {
		t.Errorf("missing timestamp update error in log: %s", logs.String())
	}
	var count int64
	if err := db.Model(&models.Message{}).Where("chat_id = ?", chat.ID).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("saved %d messages, want the complete turn: %v", count, err)
	}

	if err := db.Exec("DROP TRIGGER reject_timestamp").Error; err != nil {
		t.Fatal(err)
	}
	send()
	var updated models.Chat
	if err := db.First(&updated, "id = ?", chat.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !updated.UpdatedAt.After(chat.UpdatedAt) {
		t.Errorf("chat timestamp did not advance: %v", updated.UpdatedAt)
	}
}
