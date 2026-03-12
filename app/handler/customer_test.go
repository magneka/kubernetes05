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

func TestCustomersHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/customers", nil)
	w := httptest.NewRecorder()
	handler.CustomersHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestCustomersHandler_ListCustomers(t *testing.T) {
	mock := setupMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "name", "email", "phone", "address"}).
		AddRow(1, "Alice", "alice@example.com", "555-0001", "123 Main St")
	mock.ExpectQuery("SELECT id, name, email, phone, address FROM customers").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/customers", nil)
	w := httptest.NewRecorder()
	handler.CustomersHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
	var customers []model.Customer
	json.NewDecoder(w.Body).Decode(&customers)
	if len(customers) != 1 {
		t.Errorf("expected 1 customer, got %d", len(customers))
	}
}

func TestCustomersHandler_CreateCustomer(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectExec("INSERT INTO customers").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"name":"Alice","email":"alice@example.com","phone":"555-0001","address":"123 Main St"}`
	req := httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.CustomersHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestCustomersHandler_CreateCustomer_MissingName(t *testing.T) {
	body := `{"email":"alice@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.CustomersHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCustomersHandler_CreateCustomer_MissingEmail(t *testing.T) {
	body := `{"name":"Alice"}`
	req := httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.CustomersHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCustomerByIDHandler_GetCustomer(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, email, phone, address FROM customers WHERE").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "phone", "address"}).
			AddRow(1, "Alice", "alice@example.com", "555-0001", "123 Main St"))

	req := httptest.NewRequest(http.MethodGet, "/customers/1", nil)
	w := httptest.NewRecorder()
	handler.CustomerByIDHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCustomerByIDHandler_NotFound(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, email, phone, address FROM customers WHERE").
		WithArgs(999).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "phone", "address"}))

	req := httptest.NewRequest(http.MethodGet, "/customers/999", nil)
	w := httptest.NewRecorder()
	handler.CustomerByIDHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d, got %d", http.StatusNotFound, w.Code)
	}
}
