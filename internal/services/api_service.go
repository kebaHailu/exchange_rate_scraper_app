package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"exchange-rate-scraper/internal/models"
)

// APIService handles external API calls
type APIService struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// NewAPIService creates a new APIService instance
func NewAPIService(baseURL string, timeout time.Duration) *APIService {
	return &APIService{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// FetchExchangeRates calls the CBE API to get exchange rate data with retry logic
func (s *APIService) FetchExchangeRates(baseCurrency string) (*models.ExternalAPIResponse, error) {
	// CBE API doesn't use base currency parameter, it returns all currencies
	url := s.baseURL

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "ExchangeRateScraper/1.0")
	req.Header.Set("Accept", "application/json")

	// Retry logic
	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := s.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("attempt %d failed: %w", attempt, err)
			if attempt < maxRetries {
				// Wait before retry (exponential backoff)
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			return nil, lastErr
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			lastErr = fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			return nil, lastErr
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = fmt.Errorf("failed to read response body: %w", err)
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			return nil, lastErr
		}

		// CBE API returns an array, we take the first (latest) record
		var apiResponseArray []models.ExternalAPIResponse
		if err := json.Unmarshal(body, &apiResponseArray); err != nil {
			lastErr = fmt.Errorf("failed to unmarshal response: %w", err)
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			return nil, lastErr
		}

		if len(apiResponseArray) == 0 {
			lastErr = fmt.Errorf("no exchange rate data available")
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			return nil, lastErr
		}

		// Success! Return the first (latest) record
		return &apiResponseArray[0], nil
	}

	return nil, lastErr
} 