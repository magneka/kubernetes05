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

func TestProductsHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/products", nil)
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestProductsHandler_ListProducts(t *testing.T) {
	mock := setupMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "name", "description", "price", "quantity"}).
		AddRow(1, "Widget", "A widget", 9.99, 10).
		AddRow(2, "Gadget", "A gadget", 19.99, 5)
	mock.ExpectQuery("SELECT id, name, description, price, quantity FROM products").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
	var products []model.Product
	json.NewDecoder(w.Body).Decode(&products)
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestProductsHandler_CreateProduct(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectExec("INSERT INTO products").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{"name":"Widget","description":"A widget","price":9.99,"quantity":10}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, w.Code)
	}
	var p model.Product
	json.NewDecoder(w.Body).Decode(&p)
	if p.ID != 1 {
		t.Errorf("expected id 1, got %d", p.ID)
	}
}

func TestProductsHandler_CreateProduct_MissingName(t *testing.T) {
	body := `{"price":9.99,"quantity":10}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestProductsHandler_CreateProduct_NegativePrice(t *testing.T) {
	body := `{"name":"Widget","price":-5.00}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestProductsHandler_CreateProduct_InvalidJSON(t *testing.T) {
	body := `{invalid json`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	w := httptest.NewRecorder()
	handler.ProductsHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestProductCountHandler_GetCount(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT COUNT").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(42))

	req := httptest.NewRequest(http.MethodGet, "/products/count", nil)
	w := httptest.NewRecorder()
	handler.ProductCountHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
	var resp model.CountResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Count != 42 {
		t.Errorf("expected count 42, got %d", resp.Count)
	}
}

func TestProductCountHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/products/count", nil)
	w := httptest.NewRecorder()
	handler.ProductCountHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestProductByIDHandler_GetProduct(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, description, price, quantity FROM products WHERE").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "price", "quantity"}).
			AddRow(1, "Widget", "A widget", 9.99, 10))

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	w := httptest.NewRecorder()
	handler.ProductByIDHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestProductByIDHandler_NotFound(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectQuery("SELECT id, name, description, price, quantity FROM products WHERE").
		WithArgs(999).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "price", "quantity"}))

	req := httptest.NewRequest(http.MethodGet, "/products/999", nil)
	w := httptest.NewRecorder()
	handler.ProductByIDHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestProductByIDHandler_InvalidID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/products/abc", nil)
	w := httptest.NewRecorder()
	handler.ProductByIDHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestProductByIDHandler_Delete(t *testing.T) {
	mock := setupMockDB(t)
	mock.ExpectExec("DELETE FROM products WHERE").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	w := httptest.NewRecorder()
	handler.ProductByIDHandler(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d, got %d", http.StatusNoContent, w.Code)
	}
}
