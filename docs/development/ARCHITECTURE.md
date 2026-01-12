# URL Shortener Architecture

## Overview

The URL Shortener follows a clean architecture pattern with proper dependency injection and graceful shutdown handling. All components are wired together through a dependency injection container that ensures proper initialization order and resource management.

## Architecture Layers

### 1. Application Layer (`internal/app`)
- **App**: Main application orchestrator with graceful shutdown
- **Container**: Dependency injection container managing all components
- **Interfaces**: Contracts for application components

### 2. HTTP Layer (`internal/handler`)
- **Router**: HTTP route configuration with middleware
- **Handlers**: HTTP request/response handling
- **Middleware**: Cross-cutting concerns (CORS, rate limiting, security)

### 3. Service Layer (`internal/service`)
- **URLService**: Business logic for URL shortening and resolution
- **AnalyticsService**: Business logic for analytics and tracking

### 4. Repository Layer (`internal/repository`)
- **URLRepository**: Data access for URL mappings
- **AnalyticsRepository**: Data access for analytics data

### 5. Infrastructure Layer
- **Config**: Configuration management
- **Database**: PostgreSQL connection pooling
- **Snowflake**: Distributed ID generation

## Dependency Injection

The application uses a container-based dependency injection pattern:

```go
// Container initialization order:
1. Configuration loading
2. Database connection pool
3. Snowflake ID generator
4. Repository implementations
5. Service implementations
6. HTTP server setup
```

### Benefits
- **Testability**: Easy to mock dependencies for unit testing
- **Maintainability**: Clear separation of concerns
- **Flexibility**: Easy to swap implementations
- **Resource Management**: Proper cleanup and shutdown handling

## Graceful Shutdown

The application implements comprehensive graceful shutdown:

1. **Signal Handling**: Listens for SIGINT/SIGTERM
2. **HTTP Server Shutdown**: 30-second timeout for active requests
3. **Background Operations**: 2-second grace period for analytics goroutines
4. **Resource Cleanup**: Database connections and other resources
5. **Logging**: Detailed shutdown progress logging

## Health Checks

Multiple health check endpoints are available:

- `GET /health` - Basic health status
- `GET /health/detailed` - Detailed component status
- `GET /health/ready` - Kubernetes readiness probe
- `GET /health/live` - Kubernetes liveness probe

## Error Handling

Centralized error handling with:

- **Middleware**: Global error catching and logging
- **Context Logging**: Request context in error logs
- **Graceful Degradation**: Analytics failures don't break URL operations
- **Proper HTTP Status Codes**: RESTful error responses

## Configuration

Environment-based configuration with validation:

- **Server**: HTTP server settings
- **Database**: PostgreSQL connection parameters
- **Snowflake**: ID generation settings
- **Application**: Environment and logging configuration

## Testing Strategy

- **Unit Tests**: Individual component testing
- **Integration Tests**: End-to-end workflow testing
- **Wiring Tests**: Dependency injection validation
- **Health Check Tests**: System health validation

## Deployment Considerations

- **Container Ready**: Dockerfile and docker-compose setup
- **Health Checks**: Kubernetes-compatible health endpoints
- **Graceful Shutdown**: Safe deployment and scaling
- **Configuration**: Environment variable based configuration
- **Logging**: Structured logging for production monitoring