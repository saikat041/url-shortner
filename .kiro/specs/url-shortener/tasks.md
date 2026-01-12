# Implementation Plan: URL Shortener

## Overview

This implementation plan creates a production-ready URL shortener using Go, PostgreSQL, and the Snowflake ID generation algorithm. The system follows clean architecture principles with separate layers for HTTP handling, business logic, and data access.

## Tasks

- [x] 1. Set up project structure and dependencies
  - Initialize Go module with proper project structure
  - Add dependencies: Gin (HTTP), pgx (PostgreSQL), testify (testing)
  - Create directory structure: cmd/, internal/, pkg/, migrations/
  - Set up development environment with Docker Compose
  - _Requirements: All requirements (foundational setup)_

- [x] 2. Implement Snowflake ID generator
  - [x] 2.1 Create Snowflake ID generator with proper bit manipulation
    - Implement 64-bit ID generation with timestamp, machine ID, and sequence
    - Handle clock synchronization and sequence overflow
    - Add machine ID configuration via environment variables
    - _Requirements: 1.4 (unique Short_Code generation)_

  - [ ]* 2.2 Write property test for Snowflake ID uniqueness
    - **Property 1: URL Shortening Completeness**
    - **Validates: Requirements 1.1, 1.3, 1.4**

  - [x] 2.3 Implement Base62 encoding for short codes
    - Convert Snowflake IDs to URL-safe Base62 strings
    - Add validation for short code format
    - Implement reverse decoding for metadata extraction
    - _Requirements: 1.1, 1.3 (short code generation and format)_

  - [ ]* 2.4 Write unit tests for Base62 encoding
    - Test encoding/decoding round trips
    - Test edge cases and invalid inputs
    - _Requirements: 1.1, 1.3_

- [-] 3. Set up PostgreSQL database and migrations
  - [x] 3.1 Create database schema with proper indexes
    - Design urls, url_analytics, and click_events tables
    - Add appropriate indexes for performance
    - Implement foreign key constraints
    - _Requirements: 4.2, 4.3 (database schema and constraints)_

  - [x] 3.2 Implement database migrations system
    - Create migration files for schema creation
    - Add migration runner for development and deployment
    - _Requirements: 4.4 (database migrations)_

  - [ ]* 3.3 Write integration tests for database schema
    - Test table creation and constraints
    - Verify index performance with sample data
    - _Requirements: 4.2, 4.3_

- [x] 4. Implement repository layer
  - [x] 4.1 Create URL repository with PostgreSQL implementation
    - Implement save, findByShortCode, findByLongURL methods
    - Use pgx for efficient database operations
    - Handle database connection pooling
    - _Requirements: 1.1, 1.5, 2.1 (URL storage and retrieval)_

  - [x] 4.2 Create analytics repository for metrics tracking
    - Implement analytics record creation and updates
    - Add click event recording with batch operations
    - Create methods for analytics retrieval
    - _Requirements: 2.3, 3.1, 3.2, 3.3 (analytics tracking)_

  - [ ]* 4.3 Write property test for analytics tracking
    - **Property 5: Analytics Tracking Completeness**
    - **Validates: Requirements 2.3, 3.1, 3.3**

  - [ ]* 4.4 Write unit tests for repository layer
    - Test database operations with test containers
    - Mock database for unit testing business logic
    - _Requirements: 1.1, 1.5, 2.1, 2.3, 3.1, 3.2, 3.3_

- [x] 5. Checkpoint - Database layer validation
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Implement service layer business logic
  - [x] 6.1 Create URL shortening service
    - Implement URL validation and shortening logic
    - Handle duplicate URL detection and idempotency
    - Integrate Snowflake generator with repository
    - _Requirements: 1.1, 1.2, 1.5 (URL shortening and validation)_

  - [ ]* 6.2 Write property test for URL shortening idempotency
    - **Property 2: URL Shortening Idempotency**
    - **Validates: Requirements 1.5**

  - [x] 6.3 Create URL resolution service
    - Implement short code to long URL resolution
    - Add click tracking integration
    - Handle invalid short code errors
    - _Requirements: 2.1, 2.2 (URL resolution and error handling)_

  - [ ]* 6.4 Write property test for URL resolution
    - **Property 4: URL Resolution Correctness**
    - **Validates: Requirements 2.1**

  - [x] 6.5 Implement analytics service
    - Create click recording with metadata extraction
    - Implement analytics retrieval and aggregation
    - Add geographic and time-based analytics
    - _Requirements: 2.3, 3.1, 3.2, 3.3 (analytics functionality)_

  - [ ]* 6.6 Write property test for analytics retrieval
    - **Property 6: Analytics Retrieval Accuracy**
    - **Validates: Requirements 3.2**

- [x] 7. Implement HTTP API layer
  - [x] 7.1 Create REST API endpoints with Gin framework
    - POST /shorten - URL shortening endpoint
    - GET /{shortCode} - URL resolution with redirect
    - GET /analytics/{shortCode} - Analytics retrieval
    - Add proper HTTP status codes and error handling
    - _Requirements: 1.1, 1.2, 2.1, 2.2, 3.2, 3.4 (API endpoints)_

  - [x] 7.2 Add input validation and error handling
    - Validate URL format and length limits
    - Handle malformed requests with appropriate errors
    - Add rate limiting middleware
    - _Requirements: 1.2, 2.2, 3.4 (input validation and error handling)_

  - [ ]* 7.3 Write property test for input validation
    - **Property 3: Input Validation and Error Handling**
    - **Validates: Requirements 1.2, 2.2, 3.4**

  - [ ]* 7.4 Write integration tests for API endpoints
    - Test complete request/response cycles
    - Verify HTTP status codes and response formats
    - Test error scenarios and edge cases
    - _Requirements: 1.1, 1.2, 2.1, 2.2, 3.2, 3.4_

- [x] 8. Add configuration and deployment setup
  - [x] 8.1 Implement configuration management
    - Add environment-based configuration
    - Configure database connection parameters
    - Set up machine ID assignment for Snowflake
    - _Requirements: 5.2, 5.4 (connection pooling and error handling)_

  - [x] 8.2 Create Docker setup for development
    - Add Dockerfile for Go application
    - Create docker-compose.yml with PostgreSQL
    - Add development scripts and documentation
    - _Requirements: 5.1, 5.5 (performance and availability)_

  - [ ]* 8.3 Write performance tests
    - Load test URL creation and resolution
    - Benchmark database query performance
    - Test concurrent request handling
    - _Requirements: 5.1, 5.5_

- [-] 9. Final integration and testing
  - [x] 9.1 Wire all components together
    - Connect HTTP layer to services to repositories
    - Add proper dependency injection
    - Implement graceful shutdown handling
    - _Requirements: All requirements (system integration)_

  - [ ]* 9.2 Write end-to-end integration tests
    - Test complete user workflows
    - Verify analytics data consistency
    - Test system behavior under load
    - _Requirements: All requirements_

- [x] 10. Final checkpoint - Complete system validation
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Property tests validate universal correctness properties with 100+ iterations
- Integration tests use real PostgreSQL with test containers
- The system is designed for easy Redis integration in future phases
- Go's excellent concurrency support handles high-throughput URL operations
- pgx driver provides optimal PostgreSQL performance and connection pooling