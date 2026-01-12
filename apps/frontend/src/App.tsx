import { useState, useEffect } from 'react';
import { Navigation } from './components/Navigation';
import { UrlShortener } from './components/UrlShortener';
import { Analytics } from './components/Analytics';
import { api } from './services/api';
import { AlertCircle, CheckCircle } from 'lucide-react';

function App() {
  const [activeTab, setActiveTab] = useState<'shorten' | 'analytics'>('shorten');
  const [healthStatus, setHealthStatus] = useState<'checking' | 'healthy' | 'error'>('checking');

  useEffect(() => {
    // Check backend health on app load
    const checkHealth = async () => {
      try {
        await api.checkHealth();
        setHealthStatus('healthy');
      } catch (error) {
        setHealthStatus('error');
        console.error('Backend health check failed:', error);
      }
    };

    checkHealth();
  }, []);

  return (
    <div className="min-h-screen bg-gray-50">
      <Navigation activeTab={activeTab} onTabChange={setActiveTab} />
      
      {/* Health Status Banner */}
      {healthStatus === 'error' && (
        <div className="bg-red-50 border-b border-red-200">
          <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-3">
            <div className="flex items-center gap-2 text-red-700">
              <AlertCircle className="w-5 h-5 flex-shrink-0" />
              <span className="text-sm">
                Unable to connect to the backend service. Please make sure the server is running.
              </span>
            </div>
          </div>
        </div>
      )}

      {healthStatus === 'healthy' && (
        <div className="bg-green-50 border-b border-green-200">
          <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-2">
            <div className="flex items-center gap-2 text-green-700">
              <CheckCircle className="w-4 h-4 flex-shrink-0" />
              <span className="text-xs">
                Connected to backend service
              </span>
            </div>
          </div>
        </div>
      )}

      <main className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {activeTab === 'shorten' && <UrlShortener />}
        {activeTab === 'analytics' && <Analytics />}
      </main>

      <footer className="bg-white border-t border-gray-200 mt-16">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <div className="text-center text-sm text-gray-500">
            <p>URL Shortener - Built with React, TypeScript, and Go</p>
          </div>
        </div>
      </footer>
    </div>
  );
}

export default App;