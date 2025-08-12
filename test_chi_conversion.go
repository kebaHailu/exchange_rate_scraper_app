package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"exchange-rate-scraper/internal/config"
	"exchange-rate-scraper/internal/handlers"
	"exchange-rate-scraper/internal/services"

	"github.com/go-chi/chi/v5"
)

func TestChiConversion(t *testing.T) {
	// Create a test configuration
	cfg := &config.Config{
		DatabaseURL:    "test.db",
		ExternalAPIURL: "https://test.api.com",
		ServerPort:     "8080",
		CacheDuration:  60,
		APITimeout:     60,
	}

	// Create mock services (you would need to implement these for full testing)
	apiService := &services.APIService{}
	dataService := &services.DataService{}

	// Create handler
	handler := handlers.NewHandler(apiService, dataService, cfg)

	// Create Chi router
	r := chi.NewRouter()
	r.Get("/health", handler.HealthCheck)

	// Create test request
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create response recorder
	rr := httptest.NewRecorder()

	// Serve the request
	r.ServeHTTP(rr, req)

	// Check status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check content type
	if contentType := rr.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, "application/json")
	}
} 