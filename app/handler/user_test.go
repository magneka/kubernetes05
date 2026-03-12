package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"products-api/handler"
	"products-api/model"
)

func TestUsersHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/users", nil)
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestUsersHandler_ListUsers_PasswordHashStripped(t *testing.T) {
	mock := setupMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "name", "email", "password_hash", "enabled", "retries"}).
		AddRow(1, "Alice", "alice@example.com", "secret_hash_123", true, 0)
	mock.ExpectQuery("SELECT id, name, email, password_hash, enabled, retries FROM users").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
	var users []model.User
	json.NewDecoder(w.Body).Decode(&users)
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].PasswordHash != "" {
		t.Errorf("expected password_hash to be stripped, got %q", users[0].PasswordHash)
	}
}

func TestUsersHandler_CreateUser_PasswordHashStripped(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectExec("INSERT INTO users").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"name":"Alice","email":"alice@example.com","password_hash":"secret_hash_123","enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, w.Code)
	}
	var u model.User
	json.NewDecoder(w.Body).Decode(&u)
	if u.PasswordHash != "" {
		t.Errorf("expected password_hash to be stripped, got %q", u.PasswordHash)
	}
	if u.ID != 1 {
		t.Errorf("expected id 1, got %d", u.ID)
	}
}

func TestUsersHandler_CreateUser_MissingName(t *testing.T) {
	body := `{"email":"alice@example.com","password_hash":"hash"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUsersHandler_CreateUser_MissingEmail(t *testing.T) {
	body := `{"name":"Alice","password_hash":"hash"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUsersHandler_CreateUser_MissingPasswordHash(t *testing.T) {
	body := `{"name":"Alice","email":"alice@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.UsersHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUserByIDHandler_GetUser_PasswordHashStripped(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, email, password_hash, enabled, retries FROM users WHERE").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "password_hash", "enabled", "retries"}).
			AddRow(1, "Alice", "alice@example.com", "secret_hash_123", true, 0))

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()
	handler.UserByIDHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
	var u model.User
	json.NewDecoder(w.Body).Decode(&u)
	if u.PasswordHash != "" {
		t.Errorf("expected password_hash to be stripped, got %q", u.PasswordHash)
	}
}

func TestUserByIDHandler_NotFound(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, email, password_hash, enabled, retries FROM users WHERE").
		WithArgs(999).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "password_hash", "enabled", "retries"}))

	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	w := httptest.NewRecorder()
	handler.UserByIDHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d, got %d", http.StatusNotFound, w.Code)
	}
}
