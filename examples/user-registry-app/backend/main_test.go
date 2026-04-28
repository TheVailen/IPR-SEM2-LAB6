package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetEnv(t *testing.T) {
	t.Setenv("LAB6_ENV_TEST", "value")
	if got := getEnv("LAB6_ENV_TEST", "fallback"); got != "value" {
		t.Fatalf("expected env value, got %q", got)
	}

	if got := getEnv("LAB6_ENV_MISSING", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback, got %q", got)
	}
}

func TestHealthHandlerWithoutDB(t *testing.T) {
	originalDB := db
	db = nil
	defer func() { db = originalDB }()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	healthHandler(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "unavailable") {
		t.Fatalf("expected database status in body, got %s", rr.Body.String())
	}
}

func TestRootHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	rootHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "User registry backend") {
		t.Fatalf("unexpected response body: %s", rr.Body.String())
	}
}

func TestCreateUserHandlerRequiresDB(t *testing.T) {
	originalDB := db
	db = nil
	defer func() { db = originalDB }()

	body := `{"full_name":"John","email":"john@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	createUserHandler(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
}

func TestCreateUserHandlerRejectsBrokenJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	createUserHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestCreateUserHandlerSetsCORSHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/users", nil)
	rr := httptest.NewRecorder()

	createUserHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	if rr.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("expected Access-Control-Allow-Origin header")
	}
}

func TestCreateUsersTableNilDB(t *testing.T) {
	originalDB := db
	db = nil
	defer func() { db = originalDB }()

	if err := createUsersTable(); err == nil {
		t.Fatal("expected error when db is nil")
	}
}

func TestConnectToDatabaseInvalidDSN(t *testing.T) {
	err := connectToDatabase("postgres://bad::dsn")
	if err == nil {
		t.Fatal("expected connection error")
	}
}

func TestCreateUserRequestJSON(t *testing.T) {
	payload := `{"full_name":"Jane","email":"jane@example.com","birth_date":"2024-01-02T03:04:05Z"}`
	var req CreateUserRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}

	if req.FullName != "Jane" || req.Email != "jane@example.com" {
		t.Fatalf("unexpected parsed payload: %+v", req)
	}
}

func TestSetAndGetDB(t *testing.T) {
	current := db
	mock := &sql.DB{}
	defer func() { db = current }()

	SetDBForTesting(mock)
	if GetDB() != mock {
		t.Fatal("expected mock db to be returned")
	}
}
