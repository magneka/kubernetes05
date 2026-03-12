package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"products-api/model"
	"products-api/repo"
)

// GET /customers/count
func CustomerCountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	count, err := repo.CountCustomers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count customers")
		return
	}
	respondJSON(w, http.StatusOK, model.CountResponse{Count: count})
}

// GET /customers, POST /customers
func CustomersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listCustomers(w, r)
	case http.MethodPost:
		createCustomer(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// GET /customers/{id}, PUT /customers/{id}, DELETE /customers/{id}
func CustomerByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/customers/")
	if idStr == "" || idStr == "count" {
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getCustomer(w, r, id)
	case http.MethodPut:
		updateCustomer(w, r, id)
	case http.MethodDelete:
		deleteCustomer(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func listCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := repo.ListCustomers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to query customers")
		return
	}
	respondJSON(w, http.StatusOK, customers)
}

func createCustomer(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var c model.Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if c.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if c.Email == "" {
		respondError(w, http.StatusBadRequest, "Email is required")
		return
	}

	if err := repo.CreateCustomer(&c); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create customer")
		return
	}
	respondJSON(w, http.StatusCreated, c)
}

func getCustomer(w http.ResponseWriter, r *http.Request, id int) {
	c, err := repo.GetCustomer(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get customer")
		return
	}
	if c == nil {
		respondError(w, http.StatusNotFound, "Customer not found")
		return
	}
	respondJSON(w, http.StatusOK, c)
}

func updateCustomer(w http.ResponseWriter, r *http.Request, id int) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var c model.Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if c.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if c.Email == "" {
		respondError(w, http.StatusBadRequest, "Email is required")
		return
	}

	found, err := repo.UpdateCustomer(id, &c)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update customer")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "Customer not found")
		return
	}

	c.ID = uint(id)
	respondJSON(w, http.StatusOK, c)
}

func deleteCustomer(w http.ResponseWriter, r *http.Request, id int) {
	found, err := repo.DeleteCustomer(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete customer")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "Customer not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
