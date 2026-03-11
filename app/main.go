package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Product struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
}

type CountResponse struct {
	Count int `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var db *sql.DB

func main() {
	var err error
	db, err = connectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := createTable(); err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/products/count", countHandler)
	mux.HandleFunc("/products/", productByIDHandler)
	mux.HandleFunc("/products", productsHandler)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func connectDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "3306")
	user := getEnv("DB_USER", "root")
	password := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "productsdb")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, dbName)

	var conn *sql.DB
	var err error

	for i := 0; i < 30; i++ {
		conn, err = sql.Open("mysql", dsn)
		if err == nil {
			err = conn.Ping()
			if err == nil {
				// Connection pool tuning
				conn.SetMaxOpenConns(25)
				conn.SetMaxIdleConns(25)
				conn.SetConnMaxLifetime(5 * time.Minute)
				conn.SetConnMaxIdleTime(5 * time.Minute)
				log.Println("Connected to MySQL (pool: 25 open, 25 idle)")
				return conn, nil
			}
		}
		log.Printf("Waiting for MySQL (attempt %d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("could not connect to MySQL after 30 attempts: %w", err)
}

func createTable() error {
	query := `CREATE TABLE IF NOT EXISTS products (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL,
		quantity INT NOT NULL DEFAULT 0
	)`
	_, err := db.Exec(query)
	return err
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}

// GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := db.Ping(); err != nil {
		respondError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /products/count
func countHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count products")
		return
	}
	respondJSON(w, http.StatusOK, CountResponse{Count: count})
}

// GET /products, POST /products
func productsHandler(w http.ResponseWriter, r *http.Request) {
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
func productByIDHandler(w http.ResponseWriter, r *http.Request) {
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
	rows, err := db.Query("SELECT id, name, description, price, quantity FROM products ORDER BY id DESC LIMIT 200")
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to query products")
		return
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity); err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to scan product")
			return
		}
		products = append(products, p)
	}
	respondJSON(w, http.StatusOK, products)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var p Product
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

	result, err := db.Exec(
		"INSERT INTO products (name, description, price, quantity) VALUES (?, ?, ?, ?)",
		p.Name, p.Description, p.Price, p.Quantity,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	id, _ := result.LastInsertId()
	p.ID = uint(id)
	respondJSON(w, http.StatusCreated, p)
}

func getProduct(w http.ResponseWriter, r *http.Request, id int) {
	var p Product
	err := db.QueryRow("SELECT id, name, description, price, quantity FROM products WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get product")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func updateProduct(w http.ResponseWriter, r *http.Request, id int) {
	var p Product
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

	result, err := db.Exec(
		"UPDATE products SET name = ?, description = ?, price = ?, quantity = ? WHERE id = ?",
		p.Name, p.Description, p.Price, p.Quantity, id,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}

	p.ID = uint(id)
	respondJSON(w, http.StatusOK, p)
}

func deleteProduct(w http.ResponseWriter, r *http.Request, id int) {
	result, err := db.Exec("DELETE FROM products WHERE id = ?", id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondError(w, http.StatusNotFound, "Product not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
