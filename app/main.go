package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"products-api/handler"
	"products-api/repo"
)

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	repo.Init(db)

	if err := repo.CreateTables(); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthHandler)

	// Product routes
	mux.HandleFunc("/products/count", handler.ProductCountHandler)
	mux.HandleFunc("/products/", handler.ProductByIDHandler)
	mux.HandleFunc("/products", handler.ProductsHandler)

	// Customer routes
	mux.HandleFunc("/customers/count", handler.CustomerCountHandler)
	mux.HandleFunc("/customers/", handler.CustomerByIDHandler)
	mux.HandleFunc("/customers", handler.CustomersHandler)

	// User routes
	mux.HandleFunc("/users/count", handler.UserCountHandler)
	mux.HandleFunc("/users/", handler.UserByIDHandler)
	mux.HandleFunc("/users", handler.UsersHandler)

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
