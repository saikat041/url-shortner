export interface ShortenRequest {
  url: string;
}

export interface ShortenResponse {
  short_code: string;
  short_url: string;
  long_url: string;
  created_at: string;
}

export interface AnalyticsResponse {
  url: {
    id: number;
    short_code: string;
    long_url: string;
    created_at: string;
    machine_id: number;
  };
  analytics: {
    url_id: number;
    click_count: number;
    first_accessed_at: string | null;
    last_accessed_at: string | null;
    total_unique_visitors: number;
    created_at: string;
    updated_at: string;
  };
  recent_clicks: Array<{
    id: number;
    url_id: number;
    clicked_at: string;
    user_agent: string;
    ip_address: string;
    referrer: string | null;
    country_code: string | null;
    user_session_id: string;
  }>;
}

export interface ErrorResponse {
  error: string;
  message: string;
}