# Exchange Rate Scraper Backend

A high-performance Go backend service that fetches exchange rate data from the Commercial Bank of Ethiopia (CBE) API, stores it in a database, and returns customized responses with change rate tracking. Built with Chi framework for optimal performance and standard library compliance.

## 🚀 Features

- **CBE API Integration**: Fetches exchange rate data from Commercial Bank of Ethiopia API
- **Database Storage**: Stores fetched data in MongoDB database using native driver
- **Change Rate Tracking**: Automatically calculates and stores price changes from previous data
- **Custom Response Formatting**: Returns enhanced responses with additional metrics
- **RESTful API**: Clean REST API endpoints with proper error handling
- **Health Checks**: Built-in health check endpoint
- **Configuration Management**: Environment-based configuration
- **Smart Caching**: Efficient caching with timestamp-based updates
- **Chi Framework**: High-performance HTTP router with standard library compliance

## 🏗️ Architecture

## 📊 Change Rate Functionality

The system automatically tracks changes in exchange rates by comparing current data with previous data:

### Change Rate Fields

- `cashBuyingChange`: Change in cash buying rate
- `cashSellingChange`: Change in cash selling rate
- `transactionalBuyingChange`: Change in transactional buying rate
- `transactionalSellingChange`: Change in transactional selling rate

### How Change Rates Work

1. **First Call**: All change rates are 0 (no previous data to compare)
2. **Subsequent Calls**:
   - If CBE has new data → Calculate changes vs previous data
   - If no new data → Return cached data with existing change rates
3. **Calculation**: `current_rate - previous_rate`

### Example Response with Changes

```json
{
  "exchange_rates": [
    {
      "cashBuying": 134.4486,
      "cashSelling": 137.1376,
      "cashBuyingChange": 0.5,
      "cashSellingChange": -0.3,
      "currency": {
        "CurrencyCode": "USD",
        "CurrencyName": "US DOLLAR"
      }
    }
  ],
  "summary": {
    "currencies_with_changes": 1,
    "total_change_amount": 0.2
  }
}
```

## 📁 Project Structure

```
exchange-rate-scraper/
├── main.go                 # Application entry point with Chi router
├── go.mod                  # Go module dependencies
├── env.example             # Environment configuration template
├── README.md              # This file
├── test_change_rates.go   # Change rate testing script
├── test_chi_conversion.go # Chi framework test
├── Dockerfile             # Container configuration
├── docker-compose.yml     # Multi-container setup
└── internal/              # Internal application code
    ├── config/            # Configuration management
    ├── database/          # Database initialization and setup
    ├── handlers/          # HTTP request handlers (Chi-compatible)
    ├── models/            # Data models and structures
    └── services/          # Business logic services
```

## 🛠️ Installation & Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Quick Start

```bash
# Clone and setup
git clone <repository-url>
cd exchange-rate-scraper
go mod tidy

# Configure environment
cp env.example .env
# Edit .env with your settings

# Run the application
go run main.go
```

## ⚙️ Configuration

Environment variables (copy `env.example` to `.env`):

| Variable                 | Default                   | Description               |
| ------------------------ | ------------------------- | ------------------------- |
| `PORT`                   | 8080                      | Server port               |
| `DATABASE_URL`           | mongodb://localhost:27017 | MongoDB connection string |
| `EXTERNAL_API_URL`       | CBE API URL               | External API endpoint     |
| `CACHE_DURATION_MINUTES` | 60                        | Cache duration in minutes |
| `API_TIMEOUT_SECONDS`    | 60                        | API request timeout       |
| `ENVIRONMENT`            | development               | App environment           |

## 🌐 API Endpoints

### 1. Get Exchange Rate

**GET** `/api/v1/exchange_rate`

Fetches latest exchange rate data from CBE API, calculates changes, and stores in database.

**Response:**

```json
{
  "success": true,
  "message": "Data fetched and stored successfully",
  "data": {
    "exchange_rate": {
      "id": 1,
      "date": "2025-08-12",
      "exchange_rates": [
        {
          "cashBuying": 134.4486,
          "cashSelling": 137.1376,
          "cashBuyingChange": 0.5,
          "cashSellingChange": 0.3,
          "currency": {
            "CurrencyCode": "USD",
            "CurrencyName": "US DOLLAR"
          }
        }
      ],
      "published_at": "2025-08-12T04:59:10.456Z"
    },
    "summary": {
      "total_currencies": 1,
      "base_currency": "ETB",
      "highest_rate": 137.1376,
      "highest_currency": "USD",
      "currencies_with_changes": 1,
      "total_change_amount": 0.8
    }
  },
  "timestamp": "2025-08-12T04:59:12.5Z",
  "request_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### 2. Get Stored Data

**GET** `/api/v1/data`

Retrieves stored exchange rate data from database.

**Query Parameters:**

- `base` (optional): Filter by base currency

### 3. Health Check

**GET** `/api/v1/health`

Returns service health status.

## 💻 Usage Examples

### Using curl

```bash
# Get latest exchange rate data
curl -X GET http://localhost:8080/api/v1/exchange_rate

# Get stored data
curl http://localhost:8080/api/v1/data

# Get data filtered by base currency
curl "http://localhost:8080/api/v1/data?base=ETB"

# Health check
curl http://localhost:8080/api/v1/health
```

## 🗄️ Database Schema

### MongoDB Collections

#### ExchangeRate Collection

- `_id`: MongoDB ObjectID (primary key)
- `date`: Date of the exchange rates
- `exchange_rates`: Array containing detailed exchange rate information
- `published_at`: When the data was published by CBE
- `last_published_at`: Previous update timestamp
- `created_at`: Record creation timestamp
- `updated_at`: Record update timestamp

### Exchange Rate Details

Each exchange rate entry contains:

- `cashBuying`: Cash buying rate
- `cashSelling`: Cash selling rate
- `transactionalBuying`: Transactional buying rate
- `transactionalSelling`: Transactional selling rate
- `cashBuyingChange`: Change in cash buying rate from previous update
- `cashSellingChange`: Change in cash selling rate from previous update
- `transactionalBuyingChange`: Change in transactional buying rate from previous update
- `transactionalSellingChange`: Change in transactional selling rate from previous update
- `currency`: Currency information (code, name, avatar, etc.)

## 🧪 Testing

### Run Tests

```bash
# Run all tests
go test ./...

# Test change rate functionality
go run test_change_rates.go

# Test Chi framework conversion
go test -v test_chi_conversion.go
```

### Test Change Rates

The test script demonstrates change rate functionality:

1. Makes a first call (should show no changes)
2. Waits 5 seconds
3. Makes a second call (may show changes if CBE updated data)
4. Displays the results

## 🐳 Deployment

### Docker (Recommended)

```bash
# Build and run with Docker
docker build -t exchange-rate-scraper .
docker run -p 8080:8080 exchange-rate-scraper

# Or use docker-compose
docker-compose up --build
```

### Production Considerations

1. **Environment Variables**: Use proper environment management
2. **Database**: MongoDB Atlas for cloud-hosted MongoDB
3. **Logging**: Implement structured logging
4. **Monitoring**: Add metrics and health checks
5. **Security**: Implement authentication and rate limiting
6. **SSL/TLS**: Use HTTPS in production

## 🚀 Deployment

### Render (Recommended)

The easiest way to deploy this application is using Render's Blueprint deployment:

1. **Fork/Clone** this repository to your GitHub account
2. **Connect** to [Render.com](https://render.com)
3. **Create Blueprint** and select this repository
4. **Deploy** - Render will automatically:
   - Create a MongoDB database
   - Deploy the Go application
   - Configure environment variables
   - Set up SSL certificates

For detailed deployment instructions, see [RENDER_DEPLOYMENT.md](RENDER_DEPLOYMENT.md).

### Other Platforms

- **Heroku**: Use Heroku's MongoDB add-on
- **DigitalOcean**: Deploy with App Platform
- **AWS**: Use ECS with DocumentDB
- **Google Cloud**: Use Cloud Run with Firestore

## 🔧 Development

### Adding New Features

1. **New Models**: Add to `internal/models/`
2. **New Services**: Add to `internal/services/`
3. **New Handlers**: Add to `internal/handlers/`
4. **New Routes**: Add to `main.go`

### Code Style

- Use `gofmt` for code formatting
- Follow Go naming conventions
- Add comments for exported functions and types

## 📝 Error Handling

Standardized error responses:

```json
{
  "success": false,
  "message": "Error description",
  "data": {
    "error": "Detailed error information"
  },
  "timestamp": "2025-08-12T04:59:00Z",
  "request_id": "550e8400-e29b-41d4-a716-446655440003"
}
```

**HTTP Status Codes:**

- `200`: Success
- `400`: Bad Request (invalid input)
- `503`: Service Unavailable (API timeout or network issues)
- `500`: Internal Server Error

## 📄 License

This project is licensed under the MIT License.
