package main

import (
	"log"
	"net/http"
	"os"

	"exchange-rate-scraper/internal/config"
	"exchange-rate-scraper/internal/database"
	"exchange-rate-scraper/internal/handlers"
	"exchange-rate-scraper/internal/services"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize configuration
	cfg := config.New()

	// Initialize database
	db, err := database.Init(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Close()

	// Initialize services
	apiService := services.NewAPIService(cfg.ExternalAPIURL, cfg.APITimeout)
	dataService := services.NewDataService(db)

	// Initialize handlers
	handler := handlers.NewHandler(apiService, dataService, cfg)

	// Setup router
	r := chi.NewRouter()

	// Add middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Setup routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/exchange_rate", handler.ExchangeRate)
		r.Get("/data", handler.GetStoredData)
		r.Get("/health", handler.HealthCheck)
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
} 