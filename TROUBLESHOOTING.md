# Troubleshooting Guide

## 🚨 Common Issues and Solutions

### **1. API Timeout Error**

**Error:**

```json
{
  "success": false,
  "message": "Failed to fetch data from CBE API",
  "data": {
    "error": "context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
  }
}
```

**Causes:**

- CBE API server is slow or overloaded
- Network connectivity issues
- Firewall blocking the request
- DNS resolution problems

**Solutions:**

#### **A. Increase Timeout (Recommended)**

```bash
# Set longer timeout in your .env file
API_TIMEOUT_SECONDS=120
```

#### **B. Use Cached Data (Automatic)**

The system automatically falls back to cached data when API fails:

```json
{
  "success": true,
  "message": "Using cached data due to API timeout",
  "data": {
    "exchange_rate": { ... }
  }
}
```

#### **C. Check Network Connectivity**

```bash
# Test if you can reach the CBE API
curl -I https://combanketh.et/cbeapi/daily-exchange-rates

# Test with timeout
curl --max-time 30 https://combanketh.et/cbeapi/daily-exchange-rates
```

#### **D. Use Different Network**

- Try from different location/network
- Check if corporate firewall is blocking
- Try using VPN

### **2. Database Connection Issues**

**Error:**

```
Failed to connect to database: no such table
```

**Solution:**

```bash
# Delete the database file to recreate tables
rm sqlite.db

# Restart the application
go run main.go
```

### **3. Port Already in Use**

**Error:**

```
Failed to start server: listen tcp :8080: bind: address already in use
```

**Solution:**

```bash
# Find process using port 8080
netstat -ano | findstr :8080

# Kill the process or use different port
set PORT=8081
go run main.go
```

### **4. Missing Dependencies**

**Error:**

```
go: cannot find module providing package
```

**Solution:**

```bash
# Download dependencies
go mod tidy

# Verify modules
go mod verify
```

## 🔧 Configuration Options

### **Environment Variables**

Create a `.env` file in your project root:

```bash
# Server Configuration
PORT=8080

# Database Configuration
DATABASE_URL=sqlite.db

# External API Configuration
EXTERNAL_API_URL=https://combanketh.et/cbeapi/daily-exchange-rates?_limit=1&_sort=Date%3ADESC&csrt=9779594423328154562

# Cache Configuration (in minutes)
CACHE_DURATION_MINUTES=60

# API Configuration (in seconds)
API_TIMEOUT_SECONDS=60

# Optional: Set to "release" for production
GIN_MODE=debug
```

### **Timeout Settings**

| Setting                  | Default | Recommended | Use Case         |
| ------------------------ | ------- | ----------- | ---------------- |
| `API_TIMEOUT_SECONDS`    | 60      | 120         | Slow networks    |
| `CACHE_DURATION_MINUTES` | 60      | 30          | Frequent updates |
| `CACHE_DURATION_MINUTES` | 60      | 120         | Stable networks  |

## 🧪 Testing the API

### **1. Health Check**

```bash
curl http://localhost:8080/api/v1/health
```

### **2. Test with Timeout**

```bash
# Test the exchange rate endpoint
curl -X GET http://localhost:8080/api/v1/exchange_rate

# Test with verbose output
curl -v -X GET http://localhost:8080/api/v1/exchange_rate
```

### **3. Test CBE API Directly**

```bash
# Test the CBE API directly
curl -I https://combanketh.et/cbeapi/daily-exchange-rates?_limit=1&_sort=Date%3ADESC&csrt=9779594423328154562

# Test with timeout
curl --max-time 30 https://combanketh.et/cbeapi/daily-exchange-rates?_limit=1&_sort=Date%3ADESC&csrt=9779594423328154562
```

## 🔄 Retry Logic

The system includes automatic retry logic:

- **Max Retries:** 3 attempts
- **Backoff:** Exponential (1s, 2s, 3s delays)
- **Fallback:** Returns cached data if available

## 📊 Monitoring

### **Check Application Logs**

```bash
# Run with verbose logging
go run main.go

# Look for these messages:
# - "Server starting on port 8080"
# - "Database initialized successfully"
# - "Using cached data due to API timeout"
```

### **Check Database**

```bash
# View database contents (if you have sqlite3 installed)
sqlite3 sqlite.db "SELECT * FROM exchange_rates ORDER BY created_at DESC LIMIT 5;"
```

## 🚀 Production Deployment

### **1. Use Production Mode**

```bash
GIN_MODE=release
```

### **2. Increase Timeouts**

```bash
API_TIMEOUT_SECONDS=120
CACHE_DURATION_MINUTES=30
```

### **3. Use Process Manager**

```bash
# Install PM2 (Node.js process manager)
npm install -g pm2

# Start with PM2
pm2 start "go run main.go" --name exchange-rate-api
```

## 📞 Getting Help

If you're still experiencing issues:

1. **Check the logs** for specific error messages
2. **Test network connectivity** to the CBE API
3. **Verify configuration** in your `.env` file
4. **Try with different timeout settings**
5. **Check if the issue is intermittent** (try multiple times)

## 🎯 Quick Fixes

### **Immediate Solutions:**

1. **Increase timeout:**

   ```bash
   echo "API_TIMEOUT_SECONDS=120" >> .env
   ```

2. **Use cached data:**

   - The system automatically falls back to cached data
   - No action needed

3. **Restart the application:**

   ```bash
   go run main.go
   ```

4. **Check if CBE API is accessible:**
   ```bash
   curl -I https://combanketh.et
   ```
