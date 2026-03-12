package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"products-api/model"
	"products-api/repo"
)

// GET /users/count
func UserCountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	count, err := repo.CountUsers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count users")
		return
	}
	respondJSON(w, http.StatusOK, model.CountResponse{Count: count})
}

// GET /users, POST /users
func UsersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listUsers(w, r)
	case http.MethodPost:
		createUser(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// GET /users/{id}, PUT /users/{id}, DELETE /users/{id}
func UserByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	if idStr == "" || idStr == "count" {
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getUser(w, r, id)
	case http.MethodPut:
		updateUser(w, r, id)
	case http.MethodDelete:
		deleteUser(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := repo.ListUsers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to query users")
		return
	}
	for i := range users {
		users[i].PasswordHash = ""
	}
	respondJSON(w, http.StatusOK, users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if u.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if u.Email == "" {
		respondError(w, http.StatusBadRequest, "Email is required")
		return
	}
	if u.PasswordHash == "" {
		respondError(w, http.StatusBadRequest, "Password hash is required")
		return
	}

	if err := repo.CreateUser(&u); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}
	u.PasswordHash = ""
	respondJSON(w, http.StatusCreated, u)
}

func getUser(w http.ResponseWriter, r *http.Request, id int) {
	u, err := repo.GetUser(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}
	if u == nil {
		respondError(w, http.StatusNotFound, "User not found")
		return
	}
	u.PasswordHash = ""
	respondJSON(w, http.StatusOK, u)
}

func updateUser(w http.ResponseWriter, r *http.Request, id int) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if u.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}
	if u.Email == "" {
		respondError(w, http.StatusBadRequest, "Email is required")
		return
	}
	if u.PasswordHash == "" {
		respondError(w, http.StatusBadRequest, "Password hash is required")
		return
	}

	found, err := repo.UpdateUser(id, &u)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "User not found")
		return
	}

	u.ID = uint(id)
	u.PasswordHash = ""
	respondJSON(w, http.StatusOK, u)
}

func deleteUser(w http.ResponseWriter, r *http.Request, id int) {
	found, err := repo.DeleteUser(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}
	if !found {
		respondError(w, http.StatusNotFound, "User not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
