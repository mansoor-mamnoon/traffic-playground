package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	healthzHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetUser(t *testing.T) {
	store := NewStore()
	handler := getUserHandler(store)

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{"existing user", "/users/1", http.StatusOK},
		{"missing user", "/users/99", http.StatusNotFound},
		{"no id",        "/users/",  http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			handler(w, req)
			if w.Code != tt.status {
				t.Errorf("expected %d, got %d", tt.status, w.Code)
			}
		})
	}
}

func TestCreateUser(t *testing.T) {
	store := NewStore()
	handler := createUserHandler(store)

	body, _ := json.Marshal(User{ID: "42", Name: "Zara"})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	u, ok := store.Get("42")
	if !ok || u.Name != "Zara" {
		t.Fatal("user was not stored correctly")
	}
}