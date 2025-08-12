package services

import (
	"exchange-rate-scraper/internal/models"

	"gorm.io/gorm"
)

// DataService handles database operations
type DataService struct {
	db *gorm.DB
}

// NewDataService creates a new DataService instance
func NewDataService(db *gorm.DB) *DataService {
	return &DataService{db: db}
}

// StoreExchangeRate stores exchange rate data in the database
func (s *DataService) StoreExchangeRate(exchangeRate *models.ExchangeRate) error {
	result := s.db.Create(exchangeRate)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// GetLatestExchangeRate retrieves the most recent exchange rate data
func (s *DataService) GetLatestExchangeRate() (*models.ExchangeRate, error) {
	var exchangeRate models.ExchangeRate
	result := s.db.Order("created_at desc").First(&exchangeRate)
	if result.Error != nil {
		return nil, result.Error
	}
	return &exchangeRate, nil
}

// GetLatestExchangeRateByPublishedAt retrieves the latest exchange rate by published_at time
func (s *DataService) GetLatestExchangeRateByPublishedAt() (*models.ExchangeRate, error) {
	var exchangeRate models.ExchangeRate
	result := s.db.Order("published_at desc").First(&exchangeRate)
	if result.Error != nil {
		return nil, result.Error
	}
	return &exchangeRate, nil
}

// CalculateChangeRates calculates the change rates between current and previous data
func (s *DataService) CalculateChangeRates(currentRates []models.ExchangeRateDetail, previousRates []models.ExchangeRateDetail) []models.ExchangeRateDetail {
	// Create a map of previous rates for quick lookup
	previousRatesMap := make(map[string]models.ExchangeRateDetail)
	for _, rate := range previousRates {
		previousRatesMap[rate.Currency.CurrencyCode] = rate
	}

	// Calculate changes for current rates
	for i := range currentRates {
		// Initialize change rates to 0 (default values)
		currentRates[i].CashBuyingChange = 0
		currentRates[i].CashSellingChange = 0
		currentRates[i].TransactionalBuyingChange = 0
		currentRates[i].TransactionalSellingChange = 0
		
		currencyCode := currentRates[i].Currency.CurrencyCode
		if previousRate, exists := previousRatesMap[currencyCode]; exists {
			// Calculate changes only if we have previous data
			currentRates[i].CashBuyingChange = currentRates[i].CashBuying - previousRate.CashBuying
			currentRates[i].CashSellingChange = currentRates[i].CashSelling - previousRate.CashSelling
			currentRates[i].TransactionalBuyingChange = currentRates[i].TransactionalBuying - previousRate.TransactionalBuying
			currentRates[i].TransactionalSellingChange = currentRates[i].TransactionalSelling - previousRate.TransactionalSelling
		}
		// If no previous rate exists, changes remain 0 (default value)
	}

	return currentRates
}

// GetAllExchangeRates retrieves all exchange rate records
func (s *DataService) GetAllExchangeRates() ([]models.ExchangeRate, error) {
	var exchangeRates []models.ExchangeRate
	result := s.db.Order("created_at desc").Find(&exchangeRates)
	if result.Error != nil {
		return nil, result.Error
	}
	return exchangeRates, nil
}

// GetExchangeRatesByBase retrieves exchange rates filtered by base currency
func (s *DataService) GetExchangeRatesByBase(base string) ([]models.ExchangeRate, error) {
	var exchangeRates []models.ExchangeRate
	result := s.db.Where("base = ?", base).Order("created_at desc").Find(&exchangeRates)
	if result.Error != nil {
		return nil, result.Error
	}
	return exchangeRates, nil
}

// GetExchangeRateByID retrieves a specific exchange rate by ID
func (s *DataService) GetExchangeRateByID(id uint) (*models.ExchangeRate, error) {
	var exchangeRate models.ExchangeRate
	result := s.db.First(&exchangeRate, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &exchangeRate, nil
} 