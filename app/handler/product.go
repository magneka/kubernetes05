package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"products-api/model"
	"products-api/repo"
)

// GET /products/count
func ProductCountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	count, err := repo.CountProducts()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count products")
		return
	}
	respondJSON(w, http.StatusOK, model.CountResponse{Count: count})
}

// GET /products, POST /products
func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listProducts(w, r)
	case http.MethodPost:
		createProduct(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// GET /products/{id}, PUT /products/{id}, DELETE /products/{id}
func ProductByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/products/")
	if idStr == "" || idStr == "count" {
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getProduct(w, r, id)
	case http.MethodPut:
		updateProduct(w, r, id)
	case http.MethodDelete:
		deleteProduct(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	products, err := repo.ListProducts()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to query products")
		return
	}
	respondJSON(w, http.StatusOK, products)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var p model.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if p.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if p.Price < 0 {
		respondError(w, http.StatusBadRequest, "Price must be non-negative")
		return
	}

	if err := repo.CreateProduct(&p); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}
	respondJSON(w, http.StatusCreated, p)
}

func getProduct(w http.ResponseWriter, r *http.Request, id int) {
	p, err := repo.GetProduct(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get product")
		return
	}
	if p == nil {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func updateProduct(w http.ResponseWriter, r *http.Request, id int) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var p model.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if p.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if p.Price < 0 {
		respondError(w, http.StatusBadRequest, "Price must be non-negative")
		return
	}

	found, err := repo.UpdateProduct(id, &p)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update product")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}

	p.ID = uint(id)
	respondJSON(w, http.StatusOK, p)
}

func deleteProduct(w http.ResponseWriter, r *http.Request, id int) {
	found, err := repo.DeleteProduct(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
