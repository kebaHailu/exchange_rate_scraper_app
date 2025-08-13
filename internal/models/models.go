package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ExchangeRate represents the exchange rate data structure for CBE API
type ExchangeRate struct {
	ID               primitive.ObjectID     `json:"id" bson:"_id,omitempty"`
	Date             string                 `json:"date" bson:"date"`
	ExchangeRates    []ExchangeRateDetail   `json:"exchange_rates" bson:"exchange_rates"`
	PublishedAt      time.Time              `json:"published_at" bson:"published_at"`
	LastPublishedAt  time.Time              `json:"last_published_at" bson:"last_published_at"`
	CreatedAt        time.Time              `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" bson:"updated_at"`
}

// ExchangeRateDetail represents individual currency exchange rate details
type ExchangeRateDetail struct {
	Component                    string    `json:"__component" bson:"__component"`
	CashBuying                  float64   `json:"cashBuying" bson:"cash_buying"`
	CashSelling                 float64   `json:"cashSelling" bson:"cash_selling"`
	TransactionalBuying         float64   `json:"transactionalBuying" bson:"transactional_buying"`
	TransactionalSelling        float64   `json:"transactionalSelling" bson:"transactional_selling"`
	CashBuyingChange            float64   `json:"cashBuyingChange" bson:"cash_buying_change"`
	CashSellingChange           float64   `json:"cashSellingChange" bson:"cash_selling_change"`
	TransactionalBuyingChange   float64   `json:"transactionalBuyingChange" bson:"transactional_buying_change"`
	TransactionalSellingChange  float64   `json:"transactionalSellingChange" bson:"transactional_selling_change"`
	Currency                    Currency   `json:"currency" bson:"currency"`
}

// Currency represents currency information
type Currency struct {
	ShowOnHome     bool           `json:"show_on_home" bson:"show_on_home"`
	CurrencyCode   string         `json:"CurrencyCode" bson:"currency_code"`
	CurrencyName   string         `json:"CurrencyName" bson:"currency_name"`
	PublishedAt    time.Time      `json:"published_at" bson:"published_at"`
	CreatedAt      time.Time      `json:"createdAt" bson:"created_at"`
	UpdatedAt      time.Time      `json:"updatedAt" bson:"updated_at"`
	CurrencyAvatar CurrencyAvatar `json:"CurrencyAvator" bson:"currency_avatar"`
}

// CurrencyAvatar represents currency avatar/image information
type CurrencyAvatar struct {
	Name            string    `json:"name" bson:"name"`
	AlternativeText string    `json:"alternativeText" bson:"alternative_text"`
	Caption         string    `json:"caption" bson:"caption"`
	Hash            string    `json:"hash" bson:"hash"`
	Ext             string    `json:"ext" bson:"ext"`
	Mime            string    `json:"mime" bson:"mime"`
	Size            float64   `json:"size" bson:"size"`
	Width           int       `json:"width" bson:"width"`
	Height          int       `json:"height" bson:"height"`
	URL             string    `json:"url" bson:"url"`
	Provider        string    `json:"provider" bson:"provider"`
	CreatedAt       time.Time `json:"createdAt" bson:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" bson:"updated_at"`
}

// APIRequest represents the request structure for fetching data
type APIRequest struct {
	// BaseCurrency is optional, defaults to ETB
	BaseCurrency string `json:"base_currency,omitempty" bson:"base_currency,omitempty"`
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
	ID            string              `json:"_id" bson:"_id"`
	Date          string              `json:"Date" bson:"date"`
	PublishedAt   time.Time           `json:"published_at" bson:"published_at"`
	ExchangeRates []ExchangeRateDetail `json:"ExchangeRate" bson:"exchange_rate"`
	CreatedAt     time.Time           `json:"createdAt" bson:"created_at"`
	UpdatedAt     time.Time           `json:"updatedAt" bson:"updated_at"`
} 