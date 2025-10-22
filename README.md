# Product Update Service

A high-performance Go service that simulates an e-commerce platform's product update flow with asynchronous event processing and thread-safe in-memory storage.

## Table of Contents

* [Features](#features)
* [Quick Start](#quick-start)
* [API Documentation](#api-documentation)
* [Architecture](#architecture)
* [Production Considerations](#production-considerations)
* [Troubleshooting](#troubleshooting)
* [Development](#development)
* [Configuration](#configuration)
* [Support](#support)

## Features

* 🚀 **RESTful API** with Gin framework
* 🔄 **Asynchronous Processing** with configurable worker pool
* 🛡️ **Thread-safe Operations** with proper synchronization
* 📊 **Comprehensive Testing** including concurrency safety tests
* 🏗️ **Clean Architecture** with hexagonal design pattern
* 🔍 **Structured Logging** for easy debugging
* ⚡ **High Performance** with efficient concurrency patterns

## Quick Start

### Prerequisites

* Go 1.23 or higher
* Git

### Installation

1. **Clone the repository**

```bash
git clone https://github.com/NaimBiswas/product-update-service.git
cd product-update-service
```

2. **Install dependencies**

```bash
go mod download
go mod tidy
```

3. **Run the service**

```bash
go run cmd/server/main.go
```

The service will start on `http://localhost:8080`

### Using Makefile

```bash
# Build the application
go build -o bin/server cmd/server/main.go

# Run the service
go run cmd/server/main.go

# Run tests
go test ./... -v

# Run tests with race detector
go test ./... -race -v

# Run integration tests only
go test -run TestIntegration -v
```

## API Documentation

### POST /api/v1/events

Submit a product update event for asynchronous processing.

**Request:**

```json
{
  "product_id": "abc123",
  "price": 49.99,
  "stock": 100
}
```

**Response:**

* `202 Accepted` - Event accepted for processing
* `400 Bad Request` - Invalid payload
* `500 Internal Server Error` - Server error

### GET /api/v1/products/:id

Retrieve the current state of a product.

**Response:**

```json
{
  "success": true,
  "data": {
    "product_id": "abc123",
    "price": 49.99,
    "stock": 100
  }
}
```

**Status Codes:**

* `200 OK` - Product found
* `404 Not Found` - Product not found
* `500 Internal Server Error` - Server error

### GET /health

Health check endpoint.

**Response:**

```json
{
  "status": "healthy"
}
```

## Architecture

### Design Choices

#### 1. Hexagonal Architecture

The service follows the **ports and adapters** pattern:

* **Domain Layer** : Core business models and interfaces
* **Application Layer** : Business logic and use cases
* **Infrastructure Layer** : Technical implementations
* **API Layer** : HTTP handlers and routes

#### 2. Worker Pool Pattern

* **Configurable Workers** : 3-5 workers process events concurrently
* **Non-blocking Operations** : HTTP requests return immediately
* **Load Distribution** : Multiple workers handle events from shared queue

#### 3. Thread-Safe Operations

* **Mutex Protection** : All shared data structures use proper synchronization
* **Channel-based Communication** : Safe message passing between components
* **Immutable Data** : Product data is copied to prevent race conditions

#### 4. Gin Framework Selection

* **Performance** : High-performance HTTP framework
* **Middleware Support** : Easy to add logging, recovery, and validation
* **Validation** : Built-in request validation

### Component Diagram

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   HTTP Client   │──▶│   API Handlers   │──▶│  Product Service│
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         │                       ▼                       ▼
         │              ┌─────────────────┐    ┌─────────────────┐
         └──────────────│   Event Queue   │◀──│   Worker Pool   │
                        └─────────────────┘    └─────────────────┘
                                     │                 │
                                     ▼                 ▼
                        ┌─────────────────┐    ┌─────────────────┐
                        │ Product Store   │◀──│   Workers (3-5) │
                        └─────────────────┘    └─────────────────┘
```

## Production Considerations

### 1. Persistence Layer

#### Current Implementation

* **In-Memory Storage** : Fast but volatile (data lost on restart)

#### Production Recommendations

* PostgreSQL
* Redis

### 2. Queueing System

#### Current Implementation

* **In-Memory Channel** : Simple but limited capacity

#### Production Recommendations

* RabbitMQ
* AWS SQS

### 3. High-Throughput Strategies

* Kubernetes deployment, horizontal scaling, database sharding, caching
* Connection pooling, read replicas, batch processing
* Monitoring with Prometheus, distributed tracing, structured logging

### 4. Error Handling & Retry Mechanisms

* Exponential backoff retries
* Circuit breaker pattern

## Troubleshooting

### Common Issues and Solutions

1. **Data Consistency Problems**
2. **Products Not Updating Despite Events Being Received**

**Debugging Steps:**

* Monitor worker logs
* Verify event order
* Check for race conditions
* Validate event payloads
* Ensure storage connectivity
* Enable detailed logging

### Monitoring and Observability

* Queue depth
* Processing rate
* Error rate
* Worker utilization
* API response times
* Memory usage

Health check endpoint: `/health/detailed`

Alerting strategies: queue backlog, error spike, worker death, high latency

## Development

### Running Tests

```bash
# All tests
go test ./... -v

# With race detection
go test ./... -race -v

# Specific test categories
go test ./internal/infrastructure/persistence/memory/... -v
go test ./internal/application/services/... -v
go test ./internal/api/handlers/... -v

# Integration tests
go test -run TestIntegration -v

# Benchmark tests
go test -bench=. -benchmem
```

### Code Quality

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Static analysis
golangci-lint run
```

### Building for Production

```bash
# Build optimized binary
GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/server cmd/server/main.go

# Build with version information
go build -ldflags="-X main.version=1.0.0 -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/server cmd/server/main.go
```

## Configuration

### Environment Variables

```bash
# Server configuration
PORT=8080
WORKER_POOL_SIZE=3
QUEUE_BUFFER_SIZE=1000

# Database (for production)
DATABASE_URL=postgres://user:pass@localhost:5432/products
REDIS_URL=redis://localhost:6379

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Monitoring
METRICS_PORT=9090
TRACING_ENABLED=true
```

## Folder Structure

```bash
product-update-service/
├── .gitignore
├── README.md
├── go.mod
├── go.sum
├── Makefile
├── .env.example
├── integration_test.go
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── events.go
│   │   │   ├── products.go
│   │   │   ├── events_test.go
│   │   │   └── products_test.go
│   │   ├── routes/
│   │   │   └── routes.go
│   │   ├── responses/
│   │   │   └── responses.go
│   │   └── middleware/
│   │       └── middleware.go
│   ├── domain/
│   │   ├── models/
│   │   │   └── product.go
│   │   └── ports/
│   │       ├── repository.go
│   │       └── service.go
│   ├── application/
│   │   └── services/
│   │       ├── product_service.go
│   │       └── product_service_test.go
│   ├── infrastructure/
│   │   ├── persistence/
│   │   │   └── memory/
│   │   │       ├── product_store.go
│   │   │       ├── event_queue.go
│   │   │       ├── product_store_test.go
│   │   │       └── event_queue_test.go
│   │   └── worker/
│   │       ├── pool.go
│   │       ├── worker.go
│   │       ├── processor.go
│   │       └── worker_test.go
│   └── config/
│       └── config.go
├── pkg/
│   ├── logger/
│   │   └── logger.go
│   ├── utils/
│   │   └── validation.go
│   └── errors/
│       └── app_errors.go
├── scripts/
│   ├── build.sh
│   └── run.sh
├── deployments/
│   └── docker/
│       └── Dockerfile
└── docs/
    ├── api.md
    └── architecture.md
```