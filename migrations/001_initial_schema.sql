-- Initial database schema for URL Shortener
-- Implements the complete schema as specified in the design document

-- URLs table (operational data)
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

-- URL Analytics table (analytical data)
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

-- Click Events table (detailed analytics)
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

-- Indexes for operational queries (urls table)
CREATE INDEX idx_urls_short_code ON urls(short_code);
CREATE INDEX idx_urls_long_url_hash ON urls USING hash(long_url);
CREATE INDEX idx_urls_machine_id ON urls(machine_id);

-- Indexes for analytics queries (url_analytics table)
CREATE INDEX idx_url_analytics_click_count ON url_analytics(click_count);
CREATE INDEX idx_url_analytics_last_accessed ON url_analytics(last_accessed_at);
CREATE INDEX idx_url_analytics_created_at ON url_analytics(created_at);

-- Indexes for detailed analytics queries (click_events table)
CREATE INDEX idx_click_events_url_id ON click_events(url_id);
CREATE INDEX idx_click_events_clicked_at ON click_events(clicked_at);
CREATE INDEX idx_click_events_composite ON click_events(url_id, clicked_at);
CREATE INDEX idx_click_events_country ON click_events(country_code);
CREATE INDEX idx_click_events_session ON click_events(user_session_id);