package server

import (
	"API_QA/db"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dbTest, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Не удалось подключиться к тестовой БД: %v", err)
	}

	if err := dbTest.AutoMigrate(&db.Question{}, &db.Answer{}); err != nil {
		t.Fatalf("Ошибка миграции тестовой БД: %v", err)
	}

	dataBase = dbTest
	return dbTest
}

func TestCreateQuestion(t *testing.T) {
	setupTestDB(t)

	payload := map[string]string{"Text": "Test question"}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	CreateQuestion(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Ожидался статус 200, получили %d", resp.StatusCode)
	}

	var question db.Question
	json.NewDecoder(resp.Body).Decode(&question)
	if question.Text != "Test question" {
		t.Fatalf("Ожидался текст 'Test question', получили '%s'", question.Text)
	}
}

func TestGetQuestions(t *testing.T) {
	dbTest := setupTestDB(t)

	question := db.Question{Text: "Another question", CreatedAt: time.Now()}
	dbTest.Create(&question)

	req := httptest.NewRequest(http.MethodGet, "/questions", nil)
	w := httptest.NewRecorder()

	GetQuestions(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Ожидался статус 200, получили %d", resp.StatusCode)
	}

	var questions []db.Question
	json.NewDecoder(resp.Body).Decode(&questions)
	if len(questions) < 1 || questions[len(questions)-1].Text != "Another question" {
		fmt.Println(len(questions))
		fmt.Println(questions)
		t.Fatalf("Неверный ответ от GET /questions")
	}
}
