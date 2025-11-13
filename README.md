# Alphabet Greeting API

A production-ready Go web service that returns a greeting or an error based on the first letter of the provided name. Built with clean architecture principles for maintainability, testability, and scalability.

## 📋 Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Design Decisions](#design-decisions)

## ✨ Features

- ✅ RESTful API endpoint for name-based greetings
- ✅ Clean Architecture with proper separation of concerns
- ✅ Comprehensive unit and integration tests
- ✅ Graceful shutdown handling
- ✅ Request logging and recovery middleware
- ✅ CORS support for cross-origin requests
- ✅ Health check endpoint
- ✅ Production-ready error handling
- ✅ Environment-based configuration

## 🏗️ Architecture

This project follows **Clean Architecture** principles with clear separation between layers:

```
┌─────────────────────────────────────────┐
│          HTTP Layer (Handler)           │
│  - Request/Response handling            │
│  - HTTP-specific logic                  │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│       Business Layer (Service)          │
│  - Business logic                       │
│  - Use case orchestration               │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│        Domain Layer (Entities)          │
│  - Core business entities               │
│  - Validation rules                     │
│  - Domain errors                        │
└─────────────────────────────────────────┘
```

## 📁 Project Structure

```
alphabet-greeting-api/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/
│   │   ├── greeting.go             # Domain entities and validation
│   │   └── greeting_test.go        # Domain layer tests
│   ├── service/
│   │   ├── greeting_service.go     # Business logic implementation
│   │   └── greeting_service_test.go # Service layer tests
│   ├── handler/
│   │   ├── greeting_handler.go     # HTTP handlers
│   │   └── greeting_handler_test.go # Handler layer tests
│   └── middleware/
│       └── middleware.go           # HTTP middleware
├── pkg/
│   └── response/
│       └── response.go             # Response utilities
├── go.mod                          # Go module definition
└── README.md                       # This file
```

### Directory Explanation

- **cmd/api**: Application entry point and initialization
- **internal/domain**: Core business entities, validation logic, and domain errors
- **internal/service**: Business logic and use case implementations
- **internal/handler**: HTTP request handlers and routing
- **internal/middleware**: HTTP middleware (logging, recovery, CORS)
- **pkg/response**: Reusable response utilities for JSON formatting

## 📦 Requirements

- Go 1.18 or later
- No external dependencies (uses only Go standard library)

## 🚀 Installation

1. Clone the repository:
```bash
git clone https://github.com/NajaahMAT/alphabet-greeting-api.git
cd alphabet-greeting-api
```

2. Download dependencies (if any):
```bash
go mod download
```

3. Build the application:
```bash
go build -o bin/api cmd/api/main.go
```

## 💻 Usage

### Running the Server

#### Development Mode
```bash
go run cmd/api/main.go
```

#### Production Mode
```bash
# Build first
go build -o bin/api cmd/api/main.go

# Run the binary
./bin/api
```

The server will start on port `8080` by default. You can change the port using the `PORT` environment variable:

```bash
PORT=3000 go run cmd/api/main.go
```

### Making Requests

#### Using curl

**Successful Request (A-M):**
```bash
curl "http://localhost:8080/hello-world?name=Alice"
# Response: {"message":"Hello Alice"}
```

**Error Request (N-Z):**
```bash
curl "http://localhost:8080/hello-world?name=Zane"
# Response: {"error":"Invalid Input"}
```

**Missing Name Parameter:**
```bash
curl "http://localhost:8080/hello-world"
# Response: {"error":"Invalid Input"}
```

#### Using PowerShell

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/hello-world?name=Alice"
```

#### Health Check
```bash
curl http://localhost:8080/health
# Response: {"status":"ok"}
```

## 📖 API Documentation

### Endpoints

#### `GET /hello-world`

Generates a greeting based on the first letter of the provided name.

**Query Parameters:**
- `name` (required): The name to generate a greeting for

**Response:**

**Success (200 OK)** - First letter is A-M:
```json
{
  "message": "Hello Alice"
}
```

**Error (400 Bad Request)** - First letter is N-Z or name is missing:
```json
{
  "error": "Invalid Input"
}
```

**Examples:**

| Name    | First Letter | Status | Response                          |
|---------|--------------|--------|-----------------------------------|
| Alice   | A            | 200    | `{"message":"Hello Alice"}`       |
| Bob     | B            | 200    | `{"message":"Hello Bob"}`         |
| Mary    | M            | 200    | `{"message":"Hello Mary"}`        |
| Nancy   | N            | 400    | `{"error":"Invalid Input"}`       |
| Zane    | Z            | 400    | `{"error":"Invalid Input"}`       |
| (empty) | -            | 400    | `{"error":"Invalid Input"}`       |

#### `GET /health`

Health check endpoint for monitoring.

**Response (200 OK):**
```json
{
  "status": "ok"
}
```

## 🧪 Testing

### Run All Tests

```bash
go test ./...
```

### Run Tests with Coverage

```bash
go test -cover ./...
```

### Run Tests with Detailed Coverage Report

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Run Tests by Package

```bash
# Domain layer tests
go test ./internal/domain

# Service layer tests
go test ./internal/service

# Handler layer tests
go test ./internal/handler
```

### Test Coverage

The project includes comprehensive tests covering:
- ✅ Domain validation logic
- ✅ Service business logic
- ✅ HTTP handler functionality
- ✅ Integration tests
- ✅ Edge cases and error scenarios

Expected coverage: **>90%**

## 🎯 Design Decisions

### 1. Clean Architecture
- **Why**: Separates concerns, makes code testable, and allows easy maintenance
- **Benefit**: Each layer can be tested independently without dependencies on other layers

### 2. Standard Library Only
- **Why**: No external dependencies means smaller binary size and fewer security vulnerabilities
- **Benefit**: Easy deployment and maintenance

### 3. Graceful Shutdown
- **Why**: Ensures in-flight requests complete before server shutdown
- **Benefit**: Better reliability and user experience

### 4. Middleware Pattern
- **Why**: Cross-cutting concerns (logging, recovery, CORS) are separated from business logic
- **Benefit**: Reusable, testable, and maintainable

### 5. Interface-Based Design
- **Why**: Service layer uses interfaces for dependency injection
- **Benefit**: Easy to mock for testing and swap implementations

### 6. Domain-Driven Validation
- **Why**: Validation logic lives in the domain layer
- **Benefit**: Business rules are centralized and reusable

### 7. Proper Error Handling
- **Why**: Domain-specific errors are defined and handled consistently
- **Benefit**: Better error messages and debugging experience

## 🔧 Configuration

The application supports the following environment variables:

- `PORT`: Server port (default: 8080)

Example:
```bash
export PORT=3000
go run cmd/api/main.go
```

## 🐛 Troubleshooting

### Port Already in Use
If you see "address already in use" error:
```bash
# Windows PowerShell
Get-Process -Id (Get-NetTCPConnection -LocalPort 8080).OwningProcess | Stop-Process

# Or use a different port
PORT=3001 go run cmd/api/main.go
```

### Module Issues
```bash
go mod tidy
go mod verify
```

## 📝 License

This project is part of a technical assessment.

## 👤 Author

NajaahMAT

---

**Note**: This is a production-ready implementation following industry best practices for Go web services.
