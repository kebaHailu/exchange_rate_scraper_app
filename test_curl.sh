#!/bin/bash

# Test script for Exchange Rate Scraper API
BASE_URL="http://localhost:8080/api/v1"

echo "🚀 Testing Exchange Rate Scraper API"
echo "===================================="

# Test 1: Health Check
echo -e "\n1. Testing Health Check..."
curl -s -X GET "$BASE_URL/health" | jq '.'

# Test 2: Get Exchange Rate (unified endpoint)
echo -e "\n2. Testing Exchange Rate endpoint..."
curl -s -X GET "$BASE_URL/exchange_rate" | jq '.'

# Test 3: Get Stored Data
echo -e "\n3. Testing Get Stored Data..."
curl -s -X GET "$BASE_URL/data" | jq '.'

echo -e "\n🎉 API testing completed!" 