package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

type CreateUserRequest struct {
	FullName          string    `json:"full_name"`
	SocialNetworkLink string    `json:"social_network_link"`
	PhoneNumber       string    `json:"phone_number"`
	Email             string    `json:"email"`
	BirthDate         time.Time `json:"birth_date"`
	Password          string    `json:"password"`
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

var db *sql.DB

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func connectToDatabase(connStr string) error {
	var err error
	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			log.Printf("database is reachable on attempt %d", i+1)
			return nil
		}
		log.Printf("waiting for database, attempt %d: %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("failed to connect to database: %w", err)
}

func createUsersTable() error {
	if db == nil {
		return errors.New("database not connected")
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		full_name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		phone_number TEXT,
		password TEXT,
		social_network_link TEXT,
		birth_date TIMESTAMP
	);`

	_, err := db.Exec(createTableSQL)
	return err
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HealthResponse{
		Status:   "healthy",
		Database: "connected",
	}

	if db == nil || db.Ping() != nil {
		response.Status = "degraded"
		response.Database = "unavailable"
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "User registry backend is running",
		"health":  "/health",
		"users":   "/api/users",
	})
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "only POST is allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.FullName == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	if db == nil {
		http.Error(w, "database not connected", http.StatusInternalServerError)
		return
	}

	query := `INSERT INTO users (full_name, email, phone_number, password, social_network_link, birth_date)
		VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := db.Exec(query, req.FullName, req.Email, req.PhoneNumber, req.Password, req.SocialNetworkLink, req.BirthDate)
	if err != nil {
		log.Printf("insert user failed: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "created",
		"message": fmt.Sprintf("user %s created", req.FullName),
	})
}

func setupServer() {
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/users", createUserHandler)
}

func main() {
	port := getEnv("PORT", "8080")
	connStr := getEnv("DATABASE_URL", "postgres://postgres:password@db:5432/postgres?sslmode=disable")

	if err := connectToDatabase(connStr); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := createUsersTable(); err != nil {
		log.Fatalf("failed to create users table: %v", err)
	}

	setupServer()

	log.Printf("backend started on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func SetDBForTesting(testDB *sql.DB) {
	db = testDB
}

func GetDB() *sql.DB {
	return db
}
