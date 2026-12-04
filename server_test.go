package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

}

func TestPackageHandler(t *testing.T) {
	pkgReq := `{
		"packages": [{"weightKg": 4}, {"weightKg": 6}],
		"capacity": 10,
		"algorithm": "first_fit"
	}`

	req := httptest.NewRequest("POST", "/packing", strings.NewReader(pkgReq))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	packageHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	var response PackingResponse
	err := json.NewDecoder(w.Body).Decode(&response)

	if err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response.Algorithm != "first_fit" {
		t.Errorf("Expected algorithm 'first_fit', got '%s'", response.Algorithm)
	}

	if response.ContainerCount != 1 {
		t.Errorf("Expected 1 container in response, got %d",
			len(response.Containers))
	}

}

func TestPackageHandlerInvalidInput(t *testing.T) {
	invalidPkgReq := `{
		"packages": [{"weightKg": 4}, {"weightKg": 6}],
		"capacity": "invalid_capacity",
		"algorithm": "first_fit"
	}`

	req := httptest.NewRequest("POST", "/packing", strings.NewReader(invalidPkgReq))
	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	packageHandler(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("Expected Bad Request But Wasn't")
	}

}
