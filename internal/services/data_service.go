package services

import (
	"context"
	"exchange-rate-scraper/internal/database"
	"exchange-rate-scraper/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// DataService handles database operations
type DataService struct {
	db *database.MongoDB
}

// NewDataService creates a new DataService instance
func NewDataService(db *database.MongoDB) *DataService {
	return &DataService{db: db}
}

// StoreExchangeRate stores exchange rate data in the database
func (s *DataService) StoreExchangeRate(exchangeRate *models.ExchangeRate) error {
	collection := s.db.GetCollection("exchange_rates")
	
	// Set timestamps
	now := time.Now()
	if exchangeRate.ID.IsZero() {
		exchangeRate.ID = primitive.NewObjectID()
	}
	exchangeRate.CreatedAt = now
	exchangeRate.UpdatedAt = now

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, exchangeRate)
	return err
}

// GetLatestExchangeRate retrieves the most recent exchange rate data
func (s *DataService) GetLatestExchangeRate() (*models.ExchangeRate, error) {
	collection := s.db.GetCollection("exchange_rates")
	
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exchangeRate models.ExchangeRate
	err := collection.FindOne(ctx, bson.M{}, opts).Decode(&exchangeRate)
	if err != nil {
		return nil, err
	}
	return &exchangeRate, nil
}

// GetLatestExchangeRateByPublishedAt retrieves the latest exchange rate by published_at time
func (s *DataService) GetLatestExchangeRateByPublishedAt() (*models.ExchangeRate, error) {
	collection := s.db.GetCollection("exchange_rates")
	
	opts := options.FindOne().SetSort(bson.D{{Key: "published_at", Value: -1}})
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exchangeRate models.ExchangeRate
	err := collection.FindOne(ctx, bson.M{}, opts).Decode(&exchangeRate)
	if err != nil {
		return nil, err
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
	collection := s.db.GetCollection("exchange_rates")
	
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var exchangeRates []models.ExchangeRate
	if err = cursor.All(ctx, &exchangeRates); err != nil {
		return nil, err
	}
	return exchangeRates, nil
}

// GetExchangeRatesByBase retrieves exchange rates filtered by base currency
func (s *DataService) GetExchangeRatesByBase(base string) ([]models.ExchangeRate, error) {
	collection := s.db.GetCollection("exchange_rates")
	
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{"base": base}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var exchangeRates []models.ExchangeRate
	if err = cursor.All(ctx, &exchangeRates); err != nil {
		return nil, err
	}
	return exchangeRates, nil
}

// GetExchangeRateByID retrieves a specific exchange rate by ID
func (s *DataService) GetExchangeRateByID(id primitive.ObjectID) (*models.ExchangeRate, error) {
	collection := s.db.GetCollection("exchange_rates")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exchangeRate models.ExchangeRate
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&exchangeRate)
	if err != nil {
		return nil, err
	}
	return &exchangeRate, nil
} 