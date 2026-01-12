# URL Shortener Backend

Go-based backend service for the URL shortener application.

## Features

- **URL Shortening**: Convert long URLs into short, memorable links
- **Analytics**: Track click counts and detailed analytics
- **High Performance**: Optimized for speed with proper database indexing
- **Snowflake IDs**: Distributed unique ID generation
- **PostgreSQL**: Reliable data storage with ACID compliance

## Architecture

- **cmd/**: Application entry points (server, migrate)
- **internal/**: Private application code
  - **config/**: Configuration management and validation
  - **handler/**: HTTP request handlers and middleware
  - **service/**: Business logic layer
  - **repository/**: Data access layer with PostgreSQL implementation
  - **model/**: Data models and structures
  - **migration/**: Database migration system
- **pkg/**: Public packages that can be imported
  - **snowflake/**: Snowflake ID generator with Base62 encoding
  - **validator/**: Input validation utilities

## Development

### Prerequisites

- Go 1.25.5 or higher
- PostgreSQL 15+
- Redis 7+ (optional, for future caching)

### Local Development

```bash
# From project root
cd apps/backend

# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go

# Run migrations
go run cmd/migrate/main.go migrate
```

### Docker Development

```bash
# From project root
docker-compose up backend
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## API Endpoints

### URL Shortening
```bash
POST /api/shorten
{
  "url": "https://example.com/very/long/url"
}
```

### Analytics
```bash
GET /api/analytics/{shortCode}
```

### Health Check
```bash
GET /health
```

## Configuration

Environment variables:

```bash
# Database
DATABASE_URL=postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable
DB_MAX_CONNECTIONS=25
DB_MIN_CONNECTIONS=5

# Server
HOST=localhost
PORT=8080
BASE_URL=http://localhost:8080

# Application
ENV=development
LOG_LEVEL=debug
DEBUG=true

# Snowflake ID Generator
MACHINE_ID=1
```

## Building

```bash
# Build for development
go build -o bin/server cmd/server/main.go
go build -o bin/migrate cmd/migrate/main.go

# Build for production
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go
```