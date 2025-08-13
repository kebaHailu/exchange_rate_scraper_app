package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"exchange-rate-scraper/internal/config"
	"exchange-rate-scraper/internal/models"
	"exchange-rate-scraper/internal/services"

	"github.com/google/uuid"
)

// Handler manages HTTP request handling
type Handler struct {
	apiService  *services.APIService
	dataService *services.DataService
	config      *config.Config
}

// NewHandler creates a new Handler instance
func NewHandler(apiService *services.APIService, dataService *services.DataService, config *config.Config) *Handler {
	return &Handler{
		apiService:  apiService,
		dataService: dataService,
		config:      config,
	}
}

// ExchangeRate handles the unified endpoint that fetches, updates, and returns exchange rate data
func (h *Handler) ExchangeRate(w http.ResponseWriter, r *http.Request) {
	// First, check if we have stored data and when it was last updated
	latestStored, err := h.dataService.GetLatestExchangeRateByPublishedAt()
	
	if err == nil {
		// We have stored data, check if it's recent enough
		timeSinceLastUpdate := time.Since(latestStored.PublishedAt)
		if timeSinceLastUpdate < h.config.CacheDuration {
			// Data is recent enough, return cached data without calling API
			response := h.createCustomResponse(latestStored)
			h.sendJSONResponse(w, http.StatusOK, response)
			return
		}
	}

	// Call CBE API to get latest data
	apiResponse, err := h.apiService.FetchExchangeRates("ETB")
	if err != nil {
		// If we have stored data, return it even if API fails
		if latestStored != nil {
			response := h.createCustomResponse(latestStored)
			response.Message = "Using cached data due to API timeout"
			h.sendJSONResponse(w, http.StatusOK, response)
			return
		}
		
		// If no stored data and API fails, return error
		h.sendErrorResponse(w, r, http.StatusServiceUnavailable, "Failed to fetch data from CBE API", "API timeout or network issue. Please try again later.")
		return
	}

	var previousRates []models.ExchangeRateDetail
	

	// Compare published_at timestamps to see if there's actually new data
	if latestStored != nil && latestStored.PublishedAt.Before(apiResponse.PublishedAt) {
		// There's new data, we should store as a new record
		previousRates = latestStored.ExchangeRates
	} else if latestStored != nil {
		// No new data, return the stored data (even if it's older than cache duration)
		response := h.createCustomResponse(latestStored)
		h.sendJSONResponse(w, http.StatusOK, response)
		return
	}
	// If latestStored is nil, we have no previous data, so we'll update with empty previousRates

	// Calculate change rates if we have previous data
	var exchangeRatesWithChanges []models.ExchangeRateDetail
	if len(previousRates) > 0 {
		exchangeRatesWithChanges = h.dataService.CalculateChangeRates(apiResponse.ExchangeRates, previousRates)
	} else {
		exchangeRatesWithChanges = apiResponse.ExchangeRates
	}

	// Create new exchange rate record
	exchangeRate := &models.ExchangeRate{
		Date:          apiResponse.Date,
		ExchangeRates: exchangeRatesWithChanges,
		PublishedAt:   apiResponse.PublishedAt,
	}
	
	// Set LastPublishedAt only if we have previous data
	if latestStored != nil {
		exchangeRate.LastPublishedAt = latestStored.PublishedAt
	}

	// Store in database
	if err := h.dataService.StoreExchangeRate(exchangeRate); err != nil {
		h.sendErrorResponse(w, r, http.StatusInternalServerError, "Failed to store data in database", err.Error())
		return
	}

	// Create customized response
	response := h.createCustomResponse(exchangeRate)
	
	h.sendJSONResponse(w, http.StatusOK, response)
}

// GetStoredData retrieves stored data from the database
func (h *Handler) GetStoredData(w http.ResponseWriter, r *http.Request) {
	baseCurrency := r.URL.Query().Get("base")
	
	var exchangeRates []models.ExchangeRate
	var err error
	
	if baseCurrency != "" {
		exchangeRates, err = h.dataService.GetExchangeRatesByBase(baseCurrency)
	} else {
		exchangeRates, err = h.dataService.GetAllExchangeRates()
	}
	
	if err != nil {
		h.sendErrorResponse(w, r, http.StatusInternalServerError, "Failed to retrieve data from database", err.Error())
		return
	}

	response := models.CustomResponse{
		Success:   true,
		Message:   "Data retrieved successfully",
		Data:      map[string]interface{}{"exchange_rates": exchangeRates},
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	}

	h.sendJSONResponse(w, http.StatusOK, response)
}

// HealthCheck provides a health check endpoint
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := models.CustomResponse{
		Success:   true,
		Message:   "Service is healthy",
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	}

	h.sendJSONResponse(w, http.StatusOK, response)
}

// createCustomResponse creates a customized response with additional processing
func (h *Handler) createCustomResponse(exchangeRate *models.ExchangeRate) models.CustomResponse {
	// Calculate some additional metrics
	totalRates := len(exchangeRate.ExchangeRates)
	
	// Find the highest and lowest rates (using cash selling rates)
	var highestRate float64
	var lowestRate float64
	var highestCurrency, lowestCurrency string
	
	// Track currencies with changes
	var currenciesWithChanges []string
	var totalChanges float64
	
	first := true
	for _, rateDetail := range exchangeRate.ExchangeRates {
		rate := rateDetail.CashSelling
		
		// Track changes
		if rateDetail.CashSellingChange != 0 || rateDetail.CashBuyingChange != 0 {
			currenciesWithChanges = append(currenciesWithChanges, rateDetail.Currency.CurrencyCode)
			totalChanges += rateDetail.CashSellingChange + rateDetail.CashBuyingChange
		}
		
		if first {
			highestRate = rate
			lowestRate = rate
			highestCurrency = rateDetail.Currency.CurrencyCode
			lowestCurrency = rateDetail.Currency.CurrencyCode
			first = false
		} else {
			if rate > highestRate {
				highestRate = rate
				highestCurrency = rateDetail.Currency.CurrencyCode
			}
			if rate < lowestRate {
				lowestRate = rate
				lowestCurrency = rateDetail.Currency.CurrencyCode
			}
		}
	}

	// Create enhanced data structure
	enhancedData := map[string]interface{}{
		"exchange_rate": exchangeRate,
		"summary": map[string]interface{}{
			"total_currencies":    totalRates,
			"base_currency":       "ETB", // Ethiopian Birr is the base currency
			"highest_rate":        highestRate,
			"highest_currency":    highestCurrency,
			"lowest_rate":         lowestRate,
			"lowest_currency":     lowestCurrency,
			"data_freshness":      time.Since(exchangeRate.CreatedAt).String(),
			"source":              "Commercial Bank of Ethiopia",
			"currencies_with_changes": len(currenciesWithChanges),
			"total_change_amount":     totalChanges,
		},
	}

	return models.CustomResponse{
		Success:   true,
		Message:   "Data fetched and stored successfully",
		Data:      enhancedData,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	}
}

// sendJSONResponse sends a JSON response with the given status code
func (h *Handler) sendJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// sendErrorResponse sends a standardized error response
func (h *Handler) sendErrorResponse(w http.ResponseWriter, r *http.Request, statusCode int, message, error string) {
	response := models.CustomResponse{
		Success:   false,
		Message:   message,
		Data:      map[string]interface{}{"error": error},
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	}

	h.sendJSONResponse(w, statusCode, response)
} 