package model

import (
	"net"
	"time"
)

// URLMapping represents a URL mapping stored in the database
type URLMapping struct {
	ID        int64     `json:"id" db:"id"`
	ShortCode string    `json:"short_code" db:"short_code"`
	LongURL   string    `json:"long_url" db:"long_url"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	MachineID int       `json:"machine_id" db:"machine_id"`
}

// URLAnalytics represents analytics data for a URL
type URLAnalytics struct {
	URLID               int64      `json:"url_id" db:"url_id"`
	ClickCount          int64      `json:"click_count" db:"click_count"`
	FirstAccessedAt     *time.Time `json:"first_accessed_at" db:"first_accessed_at"`
	LastAccessedAt      *time.Time `json:"last_accessed_at" db:"last_accessed_at"`
	TotalUniqueVisitors int64      `json:"total_unique_visitors" db:"total_unique_visitors"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
}

// ClickEvent represents a single click event
type ClickEvent struct {
	ID            int64      `json:"id" db:"id"`
	URLID         int64      `json:"url_id" db:"url_id"`
	ClickedAt     time.Time  `json:"clicked_at" db:"clicked_at"`
	UserAgent     *string    `json:"user_agent" db:"user_agent"`
	IPAddress     *net.IP    `json:"ip_address" db:"ip_address"`
	Referrer      *string    `json:"referrer" db:"referrer"`
	CountryCode   *string    `json:"country_code" db:"country_code"`
	UserSessionID *string    `json:"user_session_id" db:"user_session_id"`
}

// URLWithAnalytics combines URL mapping with its analytics
type URLWithAnalytics struct {
	URL          URLMapping    `json:"url"`
	Analytics    URLAnalytics  `json:"analytics"`
	RecentClicks []ClickEvent  `json:"recent_clicks,omitempty"`
}

// ClickMetadata represents metadata for a click event
type ClickMetadata struct {
	Timestamp     time.Time `json:"timestamp"`
	UserAgent     *string   `json:"user_agent,omitempty"`
	IPAddress     *string   `json:"ip_address,omitempty"`
	Referrer      *string   `json:"referrer,omitempty"`
	UserSessionID *string   `json:"user_session_id,omitempty"`
}