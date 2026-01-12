import { ShortenRequest, ShortenResponse, AnalyticsResponse, ErrorResponse } from '../types/api';

const API_BASE_URL = '/api';

class ApiError extends Error {
  constructor(public status: number, public error: ErrorResponse) {
    super(error.message);
    this.name = 'ApiError';
  }
}

async function handleResponse<T>(response: Response): Promise<T> {
  const data = await response.json();
  
  if (!response.ok) {
    throw new ApiError(response.status, data as ErrorResponse);
  }
  
  return data as T;
}

export const api = {
  async shortenUrl(request: ShortenRequest): Promise<ShortenResponse> {
    const response = await fetch(`${API_BASE_URL}/shorten`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(request),
    });
    
    return handleResponse<ShortenResponse>(response);
  },

  async getAnalytics(shortCode: string): Promise<AnalyticsResponse> {
    const response = await fetch(`${API_BASE_URL}/analytics/${shortCode}`);
    return handleResponse<AnalyticsResponse>(response);
  },

  async checkHealth(): Promise<{ status: string; service: string; timestamp: string }> {
    const response = await fetch('/health');
    return handleResponse(response);
  },
};

export { ApiError };