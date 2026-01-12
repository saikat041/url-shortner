import React, { useState } from 'react';
import { BarChart3, Calendar, Users, MousePointer, AlertCircle, Search } from 'lucide-react';
import { api, ApiError } from '../services/api';
import { AnalyticsResponse } from '../types/api';

export function Analytics() {
  const [shortCode, setShortCode] = useState('');
  const [analytics, setAnalytics] = useState<AnalyticsResponse | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!shortCode.trim()) return;

    setIsLoading(true);
    setError(null);

    try {
      const response = await api.getAnalytics(shortCode.trim());
      setAnalytics(response);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('An unexpected error occurred. Please try again.');
      }
      setAnalytics(null);
    } finally {
      setIsLoading(false);
    }
  };

  const formatDate = (dateString: string | null) => {
    if (!dateString) return 'Never';
    return new Date(dateString).toLocaleString();
  };

  const formatRelativeTime = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInHours = Math.floor((now.getTime() - date.getTime()) / (1000 * 60 * 60));
    
    if (diffInHours < 1) return 'Less than an hour ago';
    if (diffInHours < 24) return `${diffInHours} hour${diffInHours > 1 ? 's' : ''} ago`;
    
    const diffInDays = Math.floor(diffInHours / 24);
    if (diffInDays < 7) return `${diffInDays} day${diffInDays > 1 ? 's' : ''} ago`;
    
    return date.toLocaleDateString();
  };

  return (
    <div className="max-w-4xl mx-auto">
      <div className="card">
        <div className="flex items-center gap-3 mb-6">
          <div className="p-2 bg-primary-100 rounded-lg">
            <BarChart3 className="w-6 h-6 text-primary-600" />
          </div>
          <h1 className="text-2xl font-bold text-gray-900">Analytics</h1>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label htmlFor="shortCode" className="block text-sm font-medium text-gray-700 mb-2">
              Enter short code to view analytics
            </label>
            <div className="flex gap-3">
              <input
                type="text"
                id="shortCode"
                value={shortCode}
                onChange={(e) => setShortCode(e.target.value)}
                placeholder="e.g., abc123"
                className="input flex-1"
                required
              />
              <button
                type="submit"
                disabled={isLoading || !shortCode.trim()}
                className="btn-primary disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
              >
                <Search className="w-4 h-4" />
                {isLoading ? 'Loading...' : 'Get Analytics'}
              </button>
            </div>
          </div>

          {error && (
            <div className="flex items-center gap-2 p-3 bg-red-50 border border-red-200 rounded-lg text-red-700">
              <AlertCircle className="w-5 h-5 flex-shrink-0" />
              <span className="text-sm">{error}</span>
            </div>
          )}
        </form>
      </div>

      {analytics && (
        <div className="space-y-6 mt-6">
          {/* URL Info */}
          <div className="card">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">URL Information</h2>
            <div className="space-y-3">
              <div>
                <span className="text-sm font-medium text-gray-500">Short URL:</span>
                <p className="text-primary-600 font-medium">
                  {window.location.origin}/{analytics.url.short_code}
                </p>
              </div>
              <div>
                <span className="text-sm font-medium text-gray-500">Original URL:</span>
                <p className="text-gray-900 break-all">{analytics.url.long_url}</p>
              </div>
              <div>
                <span className="text-sm font-medium text-gray-500">Created:</span>
                <p className="text-gray-900">{formatDate(analytics.url.created_at)}</p>
              </div>
            </div>
          </div>

          {/* Analytics Stats */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="card">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-blue-100 rounded-lg">
                  <MousePointer className="w-5 h-5 text-blue-600" />
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Total Clicks</p>
                  <p className="text-2xl font-bold text-gray-900">{analytics.analytics.click_count}</p>
                </div>
              </div>
            </div>

            <div className="card">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-green-100 rounded-lg">
                  <Users className="w-5 h-5 text-green-600" />
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Unique Visitors</p>
                  <p className="text-2xl font-bold text-gray-900">{analytics.analytics.total_unique_visitors}</p>
                </div>
              </div>
            </div>

            <div className="card">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-purple-100 rounded-lg">
                  <Calendar className="w-5 h-5 text-purple-600" />
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Last Accessed</p>
                  <p className="text-sm font-bold text-gray-900">
                    {analytics.analytics.last_accessed_at 
                      ? formatRelativeTime(analytics.analytics.last_accessed_at)
                      : 'Never'
                    }
                  </p>
                </div>
              </div>
            </div>
          </div>

          {/* Recent Clicks */}
          {analytics.recent_clicks.length > 0 && (
            <div className="card">
              <h2 className="text-lg font-semibold text-gray-900 mb-4">Recent Clicks</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b border-gray-200">
                      <th className="text-left py-2 font-medium text-gray-500">Time</th>
                      <th className="text-left py-2 font-medium text-gray-500">User Agent</th>
                      <th className="text-left py-2 font-medium text-gray-500">IP Address</th>
                      <th className="text-left py-2 font-medium text-gray-500">Referrer</th>
                    </tr>
                  </thead>
                  <tbody>
                    {analytics.recent_clicks.map((click) => (
                      <tr key={click.id} className="border-b border-gray-100">
                        <td className="py-3 text-gray-900">
                          {formatDate(click.clicked_at)}
                        </td>
                        <td className="py-3 text-gray-600 max-w-xs truncate" title={click.user_agent}>
                          {click.user_agent}
                        </td>
                        <td className="py-3 text-gray-600">{click.ip_address}</td>
                        <td className="py-3 text-gray-600">
                          {click.referrer || 'Direct'}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {analytics.recent_clicks.length === 0 && analytics.analytics.click_count === 0 && (
            <div className="card text-center py-8">
              <MousePointer className="w-12 h-12 text-gray-400 mx-auto mb-3" />
              <h3 className="text-lg font-medium text-gray-900 mb-2">No clicks yet</h3>
              <p className="text-gray-500">Share your shortened URL to start tracking clicks!</p>
            </div>
          )}
        </div>
      )}
    </div>
  );
}