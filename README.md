# URL Shortener

A production-ready URL shortener service with a modern web interface, built with Go, React, PostgreSQL, and designed for high performance and scalability.

## Features

- **Modern Web Interface**: React-based frontend with responsive design
- **URL Shortening**: Convert long URLs into short, memorable links
- **Analytics Dashboard**: Track click counts and detailed analytics with visual interface
- **High Performance**: Optimized for speed with proper database indexing
- **Scalable Architecture**: Clean architecture with repository pattern
- **Snowflake IDs**: Distributed unique ID generation
- **PostgreSQL**: Reliable data storage with ACID compliance
- **Docker Support**: Complete containerized development and deployment
- **Configuration Management**: Environment-based configuration with validation

## Architecture

The application follows clean architecture principles with a modern frontend:

### **Project Structure**
```
url-shortener/
├── apps/                    # Applications
│   ├── backend/             # Go backend service
│   │   ├── cmd/             # Application entry points
│   │   ├── internal/        # Private application code
│   │   ├── pkg/             # Public packages
│   │   └── README.md        # Backend documentation
│   └── frontend/            # React frontend application
│       ├── src/             # Frontend source code
│       └── README.md        # Frontend documentation
├── infrastructure/          # Infrastructure and deployment
├── scripts/                 # Project automation scripts
│   ├── dev/                 # Development scripts
│   ├── build/               # Build scripts
│   └── test/                # Testing scripts
├── migrations/              # Database migrations
└── docs/                    # Project documentation
```

### **Backend (Go)**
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

### **Frontend (React + TypeScript)**
- **src/components/**: React components (URL shortener, analytics, navigation)
- **src/services/**: API integration layer
- **src/types/**: TypeScript type definitions
- **src/hooks/**: Custom React hooks
- **Vite**: Fast build tool and development server
- **Tailwind CSS**: Utility-first CSS framework
- **Responsive Design**: Mobile-first, accessible interface

## Quick Start

### Option 1: Full Stack Development (Recommended)

```bash
# Clone and set up complete development environment
git clone <repository-url>
cd url-shortener

# Start backend services
./scripts/dev/setup.sh

# In a new terminal, start frontend
./scripts/dev/start-frontend.sh
```

This will start:
- **Backend API**: http://localhost:8080
- **Frontend Web App**: http://localhost:3000
- **PostgreSQL**: localhost:5432
- **Redis**: localhost:6379

### Option 2: Quick Full-Stack Start

```bash
# Start everything with one command
./scripts/dev/start-fullstack.sh
```

### Option 3: Local Development

#### Prerequisites

- Go 1.25.5 or higher
- Node.js 18 or higher (for frontend)
- Docker and Docker Compose (for database services)
- Make (optional, for convenience commands)

#### Setup

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd url-shortener
   ```

2. Copy environment configuration:
   ```bash
   cp .env.example .env
   ```

3. Start database services:
   ```bash
   make docker-up
   # or
   docker-compose up postgres redis -d
   ```

4. Run migrations:
   ```bash
   make migrate-up
   ```

5. Build and run the backend:
   ```bash
   make build
   make run
   ```

6. Start the frontend (in a new terminal):
   ```bash
   ./scripts/dev/start-frontend.sh
   ```

## Development Workflow

### Docker Development (Hot Reload)

```bash
# Start development environment with hot reload
make docker-dev-up

# View application logs
docker-compose logs -f app

# Stop development environment
make docker-dev-down

# Complete teardown (removes containers and optionally data)
make dev-teardown
```

### Local Development

```bash
# Start dependencies only
docker-compose up postgres redis -d

# Run the application locally
make run

# Run tests
make test

# Build for production
make build-prod
```

### Available Commands

```bash
# Development
make dev-setup      # Complete development environment setup
make dev-teardown   # Tear down development environment
make docker-dev-up  # Start development with hot reload
make docker-dev-down# Stop development services

# Building
make build          # Build locally
make build-docker   # Build Docker images
make build-prod     # Build optimized production binaries

# Testing
make test           # Run all tests
make test-unit      # Run unit tests only
make test-integration # Run integration tests only
make test-coverage  # Run tests with coverage report

# Database
make migrate-up     # Run database migrations
make migrate-status # Show migration status

# Utilities
make clean          # Clean build artifacts
make fmt            # Format code
make lint           # Lint code (requires golangci-lint)
```

## API Endpoints

### URL Shortening
```bash
# Create a shortened URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/url"}'

# Access shortened URL (redirects to original)
curl -L http://localhost:8080/{shortCode}
```

### Analytics
```bash
# Get URL analytics
curl http://localhost:8080/api/analytics/{shortCode}
```

### Health Check
```bash
# Application health status
curl http://localhost:8080/health
```

## Frontend Features

The React-based web interface provides:

### URL Shortening Interface
- **Clean Input Form**: Easy-to-use URL input with validation
- **Instant Feedback**: Real-time error handling and success notifications
- **Recent URLs**: Local storage of recently shortened URLs
- **Copy to Clipboard**: One-click copying of shortened URLs

### Analytics Dashboard
- **Search by Short Code**: Look up analytics for any shortened URL
- **Comprehensive Metrics**: 
  - Total clicks
  - Unique visitors
  - Creation timestamps
  - First and last access times
- **Recent Clicks Table**: Detailed click history with user agents, IP addresses, and referrers
- **Responsive Design**: Works seamlessly on desktop and mobile

### User Experience
- **Modern Design**: Clean, professional interface with Tailwind CSS
- **Loading States**: Visual feedback for all async operations
- **Error Handling**: Clear error messages with helpful suggestions
- **Accessibility**: ARIA labels and keyboard navigation support
- **Performance**: Fast loading with optimized builds

## Configuration

The application uses environment-based configuration with validation. See `.env.example` for all available options.

### Key Configuration Options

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
MACHINE_ID=1                    # Unique machine ID (0-1023)
SNOWFLAKE_EPOCH=1640995200000  # Custom epoch timestamp
```

### Configuration Features

- **Environment-based**: All configuration via environment variables
- **Validation**: Comprehensive validation with helpful error messages
- **Defaults**: Sensible defaults for development
- **Machine ID Assignment**: Automatic IP-based machine ID generation
- **Connection Pooling**: Configurable database connection pool settings

## Database

The application uses PostgreSQL with optimized schema design:

### Tables
- **urls**: URL mappings with Snowflake IDs
- **url_analytics**: Aggregated analytics data
- **click_events**: Detailed click tracking with metadata

### Features
- **Snowflake IDs**: Distributed unique ID generation
- **Optimized Indexes**: Fast lookups and analytics queries
- **Foreign Key Constraints**: Data integrity and referential consistency
- **Migration System**: Version-controlled schema changes

## Testing

The project uses comprehensive testing with both unit and property-based tests:

```bash
# Run all tests
make test

# Run specific test types
make test-unit           # Unit tests only
make test-integration    # Integration tests only
make test-coverage       # Tests with coverage report

# Run tests in Docker
./scripts/test.sh docker

# Run specific package tests
./scripts/test.sh config
./scripts/test.sh repository
```

### Testing Features
- **Unit Tests**: Fast, isolated component testing
- **Integration Tests**: End-to-end workflow testing
- **Property-Based Tests**: Comprehensive input validation
- **Test Containers**: Real database testing with Docker
- **Coverage Reports**: HTML coverage reports generated

## Docker Support

### Development
- **Hot Reload**: Automatic restart on code changes with Air
- **Service Dependencies**: PostgreSQL and Redis automatically configured
- **Development Tools**: Integrated debugging and development utilities

### Production
- **Multi-stage Builds**: Optimized production images
- **Security**: Non-root user, minimal attack surface
- **Health Checks**: Built-in health monitoring
- **Resource Efficiency**: Alpine-based images for small footprint

## Performance

### Snowflake ID Generation
- **High Throughput**: 4+ million IDs per second per machine
- **Distributed**: No coordination required between machines
- **Time-Ordered**: Newer URLs get larger IDs (useful for analytics)
- **Collision-Free**: Mathematical guarantee of uniqueness

### Database Optimization
- **Connection Pooling**: Configurable pool sizes for optimal performance
- **Indexes**: Strategic indexing for fast lookups and analytics
- **Query Optimization**: Efficient queries for high-throughput operations

## Documentation

- **[Development Guide](docs/DEVELOPMENT.md)**: Comprehensive development setup and workflow
- **[API Documentation](docs/API.md)**: Detailed API endpoint documentation (coming soon)
- **[Deployment Guide](docs/DEPLOYMENT.md)**: Production deployment instructions (coming soon)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Run the test suite: `make test`
5. Submit a pull request

## License

This project is licensed under the MIT License.