package models

import (
	"time"

	"gorm.io/gorm"
)

// ExchangeRate represents the exchange rate data structure for CBE API
type ExchangeRate struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Date      string         `json:"date" gorm:"not null"`
	ExchangeRates []ExchangeRateDetail `json:"exchange_rates" gorm:"serializer:json"`
	PublishedAt time.Time    `json:"published_at"`
	LastPublishedAt time.Time `json:"last_published_at"` // Track previous update time
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// ExchangeRateDetail represents individual currency exchange rate details
type ExchangeRateDetail struct {
	Component           string    `json:"__component"`
	CashBuying         float64   `json:"cashBuying"`
	CashSelling        float64   `json:"cashSelling"`
	TransactionalBuying float64   `json:"transactionalBuying"`
	TransactionalSelling float64  `json:"transactionalSelling"`
	CashBuyingChange     float64 `json:"cashBuyingChange" gorm:"default:0"`
	CashSellingChange    float64 `json:"cashSellingChange" gorm:"default:0"`
	TransactionalBuyingChange  float64 `json:"transactionalBuyingChange" gorm:"default:0"`
	TransactionalSellingChange float64 `json:"transactionalSellingChange" gorm:"default:0"`
	Currency           Currency  `json:"currency"`
}

// Currency represents currency information
type Currency struct {
	ShowOnHome     bool      `json:"show_on_home"`
	CurrencyCode   string    `json:"CurrencyCode"`
	CurrencyName   string    `json:"CurrencyName"`
	PublishedAt    time.Time `json:"published_at"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	CurrencyAvatar CurrencyAvatar `json:"CurrencyAvator"`
}

// CurrencyAvatar represents currency avatar/image information
type CurrencyAvatar struct {
	Name           string    `json:"name"`
	AlternativeText string   `json:"alternativeText"`
	Caption        string    `json:"caption"`
	Hash           string    `json:"hash"`
	Ext            string    `json:"ext"`
	Mime           string    `json:"mime"`
	Size           float64   `json:"size"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	URL            string    `json:"url"`
	Provider       string    `json:"provider"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// APIRequest represents the request structure for fetching data
type APIRequest struct {
	// BaseCurrency is optional, defaults to ETB
	BaseCurrency string `json:"base_currency,omitempty"`
}

// CustomResponse represents the customized response structure
type CustomResponse struct {
	Success   bool                   `json:"success"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	RequestID string                 `json:"request_id,omitempty"`
}

// ExternalAPIResponse represents the response from the CBE API
type ExternalAPIResponse struct {
	ID            string              `json:"_id"`
	Date          string              `json:"Date"`
	PublishedAt   time.Time           `json:"published_at"`
	ExchangeRates []ExchangeRateDetail `json:"ExchangeRate"`
	CreatedAt     time.Time           `json:"createdAt"`
	UpdatedAt     time.Time           `json:"updatedAt"`
} 