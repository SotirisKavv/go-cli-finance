# CLI Finance — Currency converter with smart caching

A real-time currency converter with intelligent caching and external API integration. Demonstrates HTTP client usage, JSON handling, file caching, and environment configuration in Go.

Quick links:
- Entrypoint: `converter.go`
- Cache file: `rates.json`

---

## 🚀 What is this?

A CLI currency converter that fetches live exchange rates from external APIs with smart local caching. Shows practical integration with REST APIs, data persistence, and configuration management.

---

## ✨ Features

- **Live Exchange Rates:** Real-time data from exchangerate-api.com
- **Smart Caching:** Local JSON cache with 12-hour refresh intervals
- **Environment Config:** Secure API key management with .env files
- **Error Handling:** Graceful API failures and offline operation
- **HTTP Client:** Custom timeout and retry logic

---

## 🦄 Go Skills Demonstrated

- **HTTP Clients:** `net/http` for external API communication
- **JSON Processing:** Marshaling/unmarshaling complex API responses
- **File I/O:** Cache management with automatic refresh logic
- **Time Handling:** Cache expiration and timestamp comparisons
- **Environment Variables:** Configuration with `godotenv` package
- **Error Handling:** Network failures and data validation

---

## 🎯 Learning Objectives

This project demonstrates:
- **External API Integration:** REST API consumption with authentication
- **Caching Strategies:** Time-based cache invalidation and management
- **Configuration Management:** Environment variables and secret handling
- **Network Programming:** HTTP clients with proper error handling

---

## 🛠️ Usage

```powershell
# Set API key in .env file
"EXCHANGEAPI_KEY=your_key_here" | Out-File -Encoding utf8 .env

# Convert currencies
go run converter.go EUR USD 100    # 116.98 USD
go run converter.go JPY EUR 1000   # 6.84 EUR
go run converter.go GBP CAD 50     # 85.32 CAD
```

---

## Next steps (ideas)

- Add historical rates support by date


**Author:** IAmSotiris