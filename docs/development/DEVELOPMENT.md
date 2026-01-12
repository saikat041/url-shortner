# Development Guide

This guide covers setting up and working with the URL Shortener development environment.

## Prerequisites

- Docker and Docker Compose
- Go 1.25.5+ (for local development)
- Git

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd url-shortener
./scripts/dev-setup.sh
```

This script will:
- Create a `.env` file from `.env.example`
- Build and start all services (PostgreSQL, Redis, Application)
- Run database migrations
- Verify all services are healthy

### 2. Access Services

- **Application**: http://localhost:8080
- **PostgreSQL**: localhost:5432 (user: postgres, password: postgres, db: url_shortener)
- **Redis**: localhost:6379

## Development Workflow

### Running the Application

#### Option 1: Docker Development (Recommended)
```bash
# Start all services with hot reload
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up

# View application logs
docker-compose logs -f app

# Restart just the application
docker-compose restart app
```

#### Option 2: Local Development
```bash
# Start dependencies only
docker-compose up postgres redis -d

# Run migrations
go run ./cmd/migrate migrate

# Start the application locally
go run ./cmd/server
```

### Configuration

The application uses environment-based configuration. Key configuration files:

- `.env` - Local environment variables
- `.env.example` - Template with all available options
- `internal/config/config.go` - Configuration structure and loading

#### Key Environment Variables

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
SNOWFLAKE_EPOCH=1640995200000
```

### Testing

#### Run All Tests
```bash
# Local testing
./scripts/test.sh local

# Docker testing
./scripts/test.sh docker

# CI testing with coverage
./scripts/test.sh ci
```

#### Run Specific Tests
```bash
# Unit tests only
./scripts/test.sh unit

# Integration tests only
./scripts/test.sh integration

# Specific package tests
./scripts/test.sh config
./scripts/test.sh repository
./scripts/test.sh service
./scripts/test.sh handler
```

#### Manual Testing
```bash
# Run tests locally
go test ./... -v

# Run tests with coverage
go test ./... -v -race -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Run specific package tests
go test ./internal/config -v
```

### Building

#### Local Build
```bash
# Build for local development
./scripts/build.sh --type local

# Build for production
./scripts/build.sh --type production

# Custom output directory
./scripts/build.sh --output dist
```

#### Docker Build
```bash
# Build Docker images
./scripts/build.sh --type docker

# Manual Docker build
docker build -t url-shortener:dev -f Dockerfile.dev --target development .
docker build -t url-shortener:prod -f Dockerfile --target production .
```

### Database Operations

#### Migrations
```bash
# Run migrations (Docker)
docker-compose run --rm migrate

# Run migrations (Local)
go run ./cmd/migrate migrate

# Check migration status
go run ./cmd/migrate status
```

#### Database Access
```bash
# Access PostgreSQL (Docker)
docker-compose exec postgres psql -U postgres -d url_shortener

# Access Redis (Docker)
docker-compose exec redis redis-cli

# Connect from local tools
psql -h localhost -U postgres -d url_shortener
redis-cli -h localhost
```

### Debugging

#### Application Logs
```bash
# View application logs
docker-compose logs -f app

# View all service logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f postgres
docker-compose logs -f redis
```

#### Debug Mode
Set `DEBUG=true` in your `.env` file to enable:
- Verbose logging
- Source file locations in logs
- Additional debug information

#### Health Checks
```bash
# Check application health
curl http://localhost:8080/health

# Check service status
docker-compose ps
```

## Project Structure

```
url-shortener/
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── migrate/           # Database migration tool
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── handler/          # HTTP handlers
│   ├── migration/        # Database migration logic
│   ├── model/           # Data models
│   ├── repository/      # Data access layer
│   └── service/         # Business logic layer
├── pkg/                  # Public packages
│   ├── snowflake/       # Snowflake ID generator
│   └── validator/       # Input validation
├── migrations/          # SQL migration files
├── scripts/            # Development scripts
├── docs/              # Documentation
├── docker-compose.yml # Production Docker setup
├── docker-compose.dev.yml # Development overrides
├── Dockerfile         # Production Docker image
├── Dockerfile.dev     # Development Docker image
└── .env.example      # Environment template
```

## API Endpoints

### URL Shortening
```bash
# Create short URL
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/url"}'

# Access short URL (redirects)
curl -L http://localhost:8080/{shortCode}
```

### Analytics
```bash
# Get URL analytics
curl http://localhost:8080/analytics/{shortCode}
```

### Health Check
```bash
# Application health
curl http://localhost:8080/health
```

## Common Tasks

### Adding New Features

1. **Update Requirements**: Modify `.kiro/specs/url-shortener/requirements.md`
2. **Update Design**: Modify `.kiro/specs/url-shortener/design.md`
3. **Update Tasks**: Modify `.kiro/specs/url-shortener/tasks.md`
4. **Implement**: Follow the task list for implementation
5. **Test**: Add appropriate unit and integration tests
6. **Document**: Update relevant documentation

### Database Schema Changes

1. **Create Migration**: Add new SQL file in `migrations/`
2. **Update Models**: Modify structs in `internal/model/`
3. **Update Repositories**: Modify data access code
4. **Test Migration**: Run `./scripts/test.sh integration`

### Configuration Changes

1. **Update Config Struct**: Modify `internal/config/config.go`
2. **Update Environment**: Add variables to `.env.example`
3. **Update Documentation**: Update this guide
4. **Test Configuration**: Run `./scripts/test.sh config`

## Troubleshooting

### Common Issues

#### Port Already in Use
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>

# Or use different port
export PORT=8081
```

#### Database Connection Issues
```bash
# Check PostgreSQL status
docker-compose ps postgres

# Restart PostgreSQL
docker-compose restart postgres

# Check logs
docker-compose logs postgres
```

#### Build Issues
```bash
# Clean Go module cache
go clean -modcache

# Clean Docker build cache
docker system prune -a

# Rebuild from scratch
docker-compose build --no-cache
```

### Getting Help

1. **Check Logs**: Always start with `docker-compose logs -f`
2. **Verify Configuration**: Ensure `.env` file is properly configured
3. **Check Service Health**: Use `docker-compose ps` to verify all services are running
4. **Run Tests**: Use `./scripts/test.sh` to verify functionality

## Performance Considerations

### Development Environment

- **Hot Reload**: Enabled by default with Air in Docker development
- **Database Connections**: Limited to 25 max connections in development
- **Logging**: Debug level enabled for detailed information

### Production Considerations

- **Connection Pooling**: Configured for high throughput
- **Health Checks**: Enabled for all services
- **Security**: Non-root user in Docker containers
- **Resource Limits**: Configure based on deployment environment

## Next Steps

1. **Redis Integration**: Add caching layer for improved performance
2. **Monitoring**: Add metrics and monitoring (Prometheus/Grafana)
3. **Load Testing**: Performance testing with realistic workloads
4. **CI/CD**: Automated testing and deployment pipelines