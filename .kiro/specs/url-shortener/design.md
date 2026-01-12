# Design Document: URL Shortener

## Overview

The URL Shortener is a web service that converts long URLs into short, memorable links while providing analytics and management capabilities. The system uses PostgreSQL as the primary database and is designed with clean architecture patterns to support future Redis caching integration.

**Key Design Principles:**
- **Simplicity**: Clean, maintainable code with clear separation of concerns
- **Performance**: Optimized database design with proper indexing
- **Reliability**: ACID compliance and proper error handling
- **Extensibility**: Repository pattern to support future caching layer
- **Learning Focus**: Demonstrate PostgreSQL best practices and performance optimization

## Architecture

The system follows a layered architecture pattern:

```mermaid
graph TB
    Client[Web Client] --> API[REST API Layer]
    API --> Service[Service Layer]
    Service --> Repo[Repository Layer]
    Repo --> DB[(PostgreSQL Database)]
    
    Service --> Analytics[Analytics Service]
    Analytics --> Repo
    
    API --> Validation[Input Validation]
    Service --> ShortCode[Short Code Generator]
```

**Layer Responsibilities:**
- **REST API Layer**: HTTP request handling, input validation, response formatting
- **Service Layer**: Business logic, URL processing, analytics coordination
- **Repository Layer**: Data access abstraction, database operations
- **Database Layer**: PostgreSQL with optimized schema and indexes

## Components and Interfaces

### 1. URL Shortening Service

**Interface:**
```typescript
interface URLShorteningService {
  shortenURL(longURL: string): Promise<ShortenResult>
  resolveURL(shortCode: string): Promise<ResolveResult>
  getAnalytics(shortCode: string): Promise<AnalyticsResult>
}

interface ShortenResult {
  shortCode: string
  shortURL: string
  longURL: string
  createdAt: Date
}

interface ResolveResult {
  longURL: string
  found: boolean
}
```

**Responsibilities:**
- Validate input URLs
- Generate unique short codes
- Coordinate with repository for data persistence
- Handle duplicate URL detection

### 2. Short Code Generator (Snowflake-based)

**Interface:**
```typescript
interface ShortCodeGenerator {
  generate(): string
  isValid(code: string): boolean
  extractTimestamp(shortCode: string): Date
  extractMachineId(shortCode: string): number
}
```

**Implementation Strategy: Snowflake Algorithm**
- **64-bit Unique IDs**: Distributed generation without coordination
- **Structure**: [1 unused][41 timestamp][10 machine][12 sequence] bits
- **Base62 Encoding**: Convert Snowflake IDs to URL-safe short codes
- **Capacity**: 4096 IDs/ms per machine, 1024 machines max
- **Time-Ordered**: Newer URLs get larger IDs (useful for analytics)

**Snowflake ID Structure:**
```
┌─────────────────────────────────────────────────────────────────┐
│ 1 bit │    41 bits     │  10 bits  │      12 bits      │
│unused │   timestamp    │machine ID │   sequence number │
└─────────────────────────────────────────────────────────────────┘
```

**Benefits:**
- **No Database Dependency**: Generate IDs without database calls
- **High Performance**: Millions of IDs per second per machine
- **Globally Unique**: No coordination needed between servers
- **Collision-Free**: Mathematical guarantee of uniqueness
- **Extractable Metadata**: Can derive creation time and machine from ID

### 3. Repository Layer

**Interface:**
```typescript
interface URLRepository {
  save(urlMapping: URLMapping): Promise<URLMapping>
  findByShortCode(shortCode: string): Promise<URLMapping | null>
  findByLongURL(longURL: string): Promise<URLMapping | null>
}

interface AnalyticsRepository {
  createAnalyticsRecord(urlId: bigint): Promise<URLAnalytics>
  incrementClickCount(urlId: bigint): Promise<void>
  recordClickEvent(clickEvent: ClickEvent): Promise<void>
  getAnalytics(urlId: bigint): Promise<URLAnalytics | null>
  getClickEvents(urlId: bigint, limit?: number): Promise<ClickEvent[]>
  getAnalyticsByShortCode(shortCode: string): Promise<URLWithAnalytics | null>
}
```

**Design Benefits:**
- **Separation of Concerns**: Operational data separate from analytical data
- **Performance**: Analytics queries don't impact URL resolution performance
- **Scalability**: Analytics tables can be partitioned, archived, or moved to separate databases
- **Testability**: Easy to mock for unit testing
- **Future Caching**: Can be extended to include cache-aside pattern
- **Data Integrity**: Foreign key constraints maintain referential integrity

### 4. Analytics Service

**Interface:**
```typescript
interface AnalyticsService {
  recordClick(urlId: bigint, metadata: ClickMetadata): Promise<void>
  getURLAnalytics(shortCode: string): Promise<URLWithAnalytics | null>
  getTopURLs(limit: number, timeRange?: TimeRange): Promise<URLWithAnalytics[]>
  getClickTrends(urlId: bigint, timeRange: TimeRange): Promise<ClickTrend[]>
  getGeographicStats(urlId: bigint): Promise<GeographicStats[]>
}

interface ClickMetadata {
  timestamp: Date
  userAgent?: string
  ipAddress?: string
  referrer?: string
  userSessionId?: string
}

interface TimeRange {
  startDate: Date
  endDate: Date
}

interface ClickTrend {
  date: Date
  clickCount: number
  uniqueVisitors: number
}

interface GeographicStats {
  countryCode: string
  clickCount: number
  percentage: number
}
```

**Analytics Processing Strategy:**
- **Real-time Updates**: Increment counters immediately on click
- **Batch Processing**: Aggregate detailed analytics periodically
- **Unique Visitor Tracking**: Use session IDs to count unique visitors
- **Geographic Analysis**: Derive country from IP address
- **Time-Series Analysis**: Support various time ranges for trend analysis

## Data Models

### Database Schema

**URLs Table (Operational Data):**
```sql
CREATE TABLE urls (
    id BIGINT PRIMARY KEY,              -- Snowflake ID (not auto-generated)
    short_code VARCHAR(15) UNIQUE NOT NULL, -- Base62 encoded Snowflake ID
    long_url TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    machine_id INTEGER,                 -- Extracted from Snowflake ID
    
    -- Constraints
    CONSTRAINT urls_short_code_unique UNIQUE (short_code),
    CONSTRAINT urls_id_positive CHECK (id > 0)
);

-- Indexes for operational queries
CREATE INDEX idx_urls_short_code ON urls(short_code);
CREATE INDEX idx_urls_long_url_hash ON urls USING hash(long_url);
CREATE INDEX idx_urls_machine_id ON urls(machine_id);
```

**URL Analytics Table (Analytical Data):**
```sql
CREATE TABLE url_analytics (
    url_id BIGINT PRIMARY KEY,          -- One-to-one with urls table
    click_count BIGINT DEFAULT 0,
    first_accessed_at TIMESTAMP WITH TIME ZONE,
    last_accessed_at TIMESTAMP WITH TIME ZONE,
    total_unique_visitors BIGINT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Foreign key relationship
    CONSTRAINT fk_url_analytics_url_id 
        FOREIGN KEY (url_id) REFERENCES urls(id) ON DELETE CASCADE
);

-- Indexes for analytics queries
CREATE INDEX idx_url_analytics_click_count ON url_analytics(click_count);
CREATE INDEX idx_url_analytics_last_accessed ON url_analytics(last_accessed_at);
CREATE INDEX idx_url_analytics_created_at ON url_analytics(created_at);
```

**Click Events Table (Detailed Analytics):**
```sql
CREATE TABLE click_events (
    id BIGSERIAL PRIMARY KEY,
    url_id BIGINT NOT NULL,             -- Reference to Snowflake ID
    clicked_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    user_agent TEXT,
    ip_address INET,
    referrer TEXT,
    country_code CHAR(2),               -- Derived from IP
    user_session_id UUID,               -- For unique visitor tracking
    
    -- Foreign key relationship
    CONSTRAINT fk_click_events_url_id 
        FOREIGN KEY (url_id) REFERENCES urls(id) ON DELETE CASCADE
);

-- Indexes for detailed analytics queries
CREATE INDEX idx_click_events_url_id ON click_events(url_id);
CREATE INDEX idx_click_events_clicked_at ON click_events(clicked_at);
CREATE INDEX idx_click_events_composite ON click_events(url_id, clicked_at);
CREATE INDEX idx_click_events_country ON click_events(country_code);
CREATE INDEX idx_click_events_session ON click_events(user_session_id);

-- Partitioning for large-scale analytics (optional)
-- CREATE TABLE click_events_2024_01 PARTITION OF click_events 
-- FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

**Index Strategy:**
- **Operational Queries**: Fast lookups on `short_code` for URL resolution
- **Analytics Aggregation**: Efficient counting and grouping on `url_id`
- **Time-Series Analysis**: Composite indexes for time-based queries
- **Geographic Analytics**: Index on `country_code` for location-based insights
- **User Analytics**: Index on `user_session_id` for unique visitor tracking

### Application Models

**TypeScript Interfaces:**
```typescript
interface URLMapping {
  id: bigint                    // Snowflake ID
  shortCode: string            // Base62 encoded Snowflake ID
  longURL: string
  createdAt: Date
  machineId: number            // Extracted from Snowflake ID
}

interface URLAnalytics {
  urlId: bigint                // Reference to URL
  clickCount: number
  firstAccessedAt?: Date
  lastAccessedAt?: Date
  totalUniqueVisitors: number
  createdAt: Date
  updatedAt: Date
}

interface ClickEvent {
  id: number
  urlId: bigint                // Reference to Snowflake ID
  clickedAt: Date
  userAgent?: string
  ipAddress?: string
  referrer?: string
  countryCode?: string
  userSessionId?: string
}

interface URLWithAnalytics {
  url: URLMapping
  analytics: URLAnalytics
  recentClicks?: ClickEvent[]
}

interface SnowflakeMetadata {
  timestamp: Date              // When the ID was generated
  machineId: number           // Which machine generated it
  sequence: number            // Sequence number within that millisecond
}
```

## Snowflake ID Generation Details

### Snowflake Generator Implementation

**Core Algorithm:**
```typescript
class SnowflakeGenerator {
  private readonly EPOCH = 1640995200000;        // Jan 1, 2022 (custom epoch)
  private readonly MACHINE_ID_BITS = 10;         // 1024 machines max
  private readonly SEQUENCE_BITS = 12;           // 4096 IDs per millisecond
  
  private readonly MAX_MACHINE_ID = (1 << this.MACHINE_ID_BITS) - 1;
  private readonly MAX_SEQUENCE = (1 << this.SEQUENCE_BITS) - 1;
  
  private readonly MACHINE_ID_SHIFT = this.SEQUENCE_BITS;
  private readonly TIMESTAMP_SHIFT = this.SEQUENCE_BITS + this.MACHINE_ID_BITS;
  
  private machineId: number;
  private sequence: number = 0;
  private lastTimestamp: number = -1;
  
  constructor(machineId: number) {
    if (machineId > this.MAX_MACHINE_ID || machineId < 0) {
      throw new Error(`Machine ID must be between 0 and ${this.MAX_MACHINE_ID}`);
    }
    this.machineId = machineId;
  }
  
  generateId(): bigint {
    let timestamp = Date.now();
    
    if (timestamp < this.lastTimestamp) {
      throw new Error('Clock moved backwards!');
    }
    
    if (timestamp === this.lastTimestamp) {
      this.sequence = (this.sequence + 1) & this.MAX_SEQUENCE;
      if (this.sequence === 0) {
        timestamp = this.waitNextMillis(this.lastTimestamp);
      }
    } else {
      this.sequence = 0;
    }
    
    this.lastTimestamp = timestamp;
    
    return BigInt(
      ((timestamp - this.EPOCH) << BigInt(this.TIMESTAMP_SHIFT)) |
      (BigInt(this.machineId) << BigInt(this.MACHINE_ID_SHIFT)) |
      BigInt(this.sequence)
    );
  }
  
  generateShortCode(): string {
    const snowflakeId = this.generateId();
    return this.encodeBase62(Number(snowflakeId));
  }
  
  private encodeBase62(num: number): string {
    const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
    if (num === 0) return chars[0];
    
    let result = '';
    while (num > 0) {
      result = chars[num % 62] + result;
      num = Math.floor(num / 62);
    }
    return result;
  }
}
```

### Machine ID Management

**Configuration Strategies:**
1. **Environment Variable**: `MACHINE_ID=1` (simple for development)
2. **IP Address Hash**: Hash last octet of IP address
3. **Service Discovery**: Register with Consul/etcd to get unique ID
4. **Database Assignment**: Query database for next available machine ID

**Example Implementation:**
```typescript
class MachineIdProvider {
  static getMachineId(): number {
    // Strategy 1: Environment variable
    const envMachineId = process.env.MACHINE_ID;
    if (envMachineId) {
      return parseInt(envMachineId, 10);
    }
    
    // Strategy 2: IP address hash (fallback)
    const networkInterfaces = require('os').networkInterfaces();
    const ipAddress = this.getLocalIPAddress(networkInterfaces);
    return this.hashIPToMachineId(ipAddress);
  }
  
  private static hashIPToMachineId(ip: string): number {
    // Simple hash of IP address to machine ID (0-1023)
    const hash = ip.split('.').reduce((acc, octet) => 
      acc + parseInt(octet, 10), 0
    );
    return hash % 1024;
  }
}
```

### Metadata Extraction

**Utility Functions:**
```typescript
class SnowflakeUtils {
  private static readonly EPOCH = 1640995200000;
  private static readonly TIMESTAMP_SHIFT = 22;
  private static readonly MACHINE_ID_SHIFT = 12;
  private static readonly MACHINE_ID_MASK = 0x3FF;    // 10 bits
  private static readonly SEQUENCE_MASK = 0xFFF;      // 12 bits
  
  static extractTimestamp(snowflakeId: bigint): Date {
    const timestamp = Number(snowflakeId >> BigInt(this.TIMESTAMP_SHIFT)) + this.EPOCH;
    return new Date(timestamp);
  }
  
  static extractMachineId(snowflakeId: bigint): number {
    return Number((snowflakeId >> BigInt(this.MACHINE_ID_SHIFT)) & BigInt(this.MACHINE_ID_MASK));
  }
  
  static extractSequence(snowflakeId: bigint): number {
    return Number(snowflakeId & BigInt(this.SEQUENCE_MASK));
  }
  
  static decodeShortCode(shortCode: string): bigint {
    return BigInt(this.decodeBase62(shortCode));
  }
  
  static getMetadata(shortCode: string): SnowflakeMetadata {
    const snowflakeId = this.decodeShortCode(shortCode);
    return {
      timestamp: this.extractTimestamp(snowflakeId),
      machineId: this.extractMachineId(snowflakeId),
      sequence: this.extractSequence(snowflakeId)
    };
  }
}
```

### Performance Characteristics

**Capacity:**
- **Per Machine**: 4,096 IDs per millisecond = ~4.1 million IDs per second
- **Global**: 1,024 machines × 4.1M IDs/sec = ~4.2 billion IDs per second
- **Duration**: 41-bit timestamp = ~69.7 years from custom epoch

**Advantages for URL Shortener:**
- **No Database Bottleneck**: ID generation is pure computation
- **High Throughput**: Can handle millions of URL creations per second
- **Distributed**: Multiple servers can run independently
- **Time-Ordered**: Useful for analytics and debugging
- **Extractable Metadata**: Can analyze creation patterns by machine/time

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: URL Shortening Completeness
*For any* valid URL, when submitted to the URL shortener, the system should generate a unique short code, store the mapping in the database, and return a complete shortened URL in the expected format.
**Validates: Requirements 1.1, 1.3, 1.4**

### Property 2: URL Shortening Idempotency
*For any* valid URL, submitting it multiple times should always return the same short code rather than creating duplicate entries.
**Validates: Requirements 1.5**

### Property 3: Input Validation and Error Handling
*For any* invalid input (invalid URLs, non-existent short codes, malformed requests), the system should return appropriate error messages and reject the request without creating database entries.
**Validates: Requirements 1.2, 2.2, 3.4**

### Property 4: URL Resolution Correctness
*For any* valid short code that exists in the system, accessing it should redirect to the correct corresponding long URL.
**Validates: Requirements 2.1**

### Property 5: Analytics Tracking Completeness
*For any* successful URL access, the system should increment the click count by exactly 1, create a timestamped analytics record, and store all tracking data in the database.
**Validates: Requirements 2.3, 3.1, 3.3**

### Property 6: Analytics Retrieval Accuracy
*For any* valid short code, requesting analytics should return data that exactly matches what is stored in the database (click count, creation date, click history).
**Validates: Requirements 3.2**

## Error Handling

### Input Validation Errors
- **Invalid URL Format**: Return 400 Bad Request with descriptive error message
- **Empty/Null Input**: Return 400 Bad Request with validation error
- **URL Too Long**: Return 413 Payload Too Large if URL exceeds reasonable limits

### Database Errors
- **Connection Failures**: Return 503 Service Unavailable with retry-after header
- **Constraint Violations**: Handle unique constraint violations gracefully with retry logic
- **Transaction Failures**: Rollback and return appropriate error response

### Not Found Errors
- **Invalid Short Code**: Return 404 Not Found with user-friendly error page
- **Expired URLs**: Return 410 Gone if URL expiration is implemented

### Rate Limiting
- **Too Many Requests**: Return 429 Too Many Requests with rate limit headers
- **Abuse Detection**: Implement basic abuse detection for excessive URL creation

## Testing Strategy

### Dual Testing Approach

The system will use both **unit tests** and **property-based tests** for comprehensive coverage:

**Unit Tests:**
- Specific examples demonstrating correct behavior
- Edge cases and boundary conditions
- Integration points between components
- Error conditions and exception handling
- Database schema validation
- API endpoint behavior

**Property-Based Tests:**
- Universal properties that hold for all inputs
- Comprehensive input coverage through randomization
- Minimum 100 iterations per property test
- Each test tagged with: **Feature: url-shortener, Property {number}: {property_text}**

### Property-Based Testing Configuration

**Testing Framework**: Use **fast-check** (JavaScript/TypeScript) for property-based testing
- **Iterations**: Minimum 100 iterations per property test
- **Generators**: Smart generators that create realistic test data
- **Shrinking**: Automatic reduction of failing test cases to minimal examples

**Test Data Generators:**
- **Valid URLs**: Generate realistic HTTP/HTTPS URLs with various domains and paths
- **Invalid URLs**: Generate malformed URLs, non-HTTP protocols, invalid characters
- **Short Codes**: Generate valid base62 codes and invalid formats
- **Analytics Data**: Generate realistic click patterns and metadata

### Integration Testing

**Database Integration:**
- Test with real PostgreSQL instance using test containers
- Verify schema migrations and constraints
- Test connection pooling and error recovery
- Validate index performance with realistic data volumes

**API Integration:**
- End-to-end API testing with real HTTP requests
- Test request/response formats and status codes
- Validate error handling and edge cases
- Performance testing under load

### Performance Testing

**Database Performance:**
- Benchmark short code lookup times with various data volumes
- Test index effectiveness with realistic query patterns
- Validate connection pool behavior under load
- Monitor query execution plans

**API Performance:**
- Load testing with concurrent requests
- Response time validation (target: <200ms for 95th percentile)
- Memory usage and garbage collection monitoring
- Rate limiting effectiveness testing

## Future Redis Integration Points

### Repository Layer Extension
The repository interfaces are designed to support cache-aside pattern:

```typescript
interface CachedURLRepository extends URLRepository {
  // Cache-specific methods
  cacheURL(shortCode: string, urlMapping: URLMapping): Promise<void>
  getCachedURL(shortCode: string): Promise<URLMapping | null>
  invalidateCache(shortCode: string): Promise<void>
}
```

### Service Layer Modifications
Services can be extended to include caching logic:

```typescript
class CachedURLShorteningService extends URLShorteningService {
  async resolveURL(shortCode: string): Promise<ResolveResult> {
    // 1. Check Redis cache first
    // 2. Fall back to database if cache miss
    // 3. Populate cache with result
    // 4. Return result
  }
}
```

### Analytics Enhancements
Redis can be used for real-time analytics:
- **Counters**: Use Redis INCR for real-time click counting
- **Rate Limiting**: Use Redis with expiration for rate limiting
- **Hot URLs**: Track frequently accessed URLs in Redis sorted sets
- **Batch Processing**: Buffer analytics data in Redis before batch writing to PostgreSQL