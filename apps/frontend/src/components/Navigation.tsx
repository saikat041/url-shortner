import { clsx } from 'clsx';
import { Link, BarChart3 } from 'lucide-react';

interface NavigationProps {
  activeTab: 'shorten' | 'analytics';
  onTabChange: (tab: 'shorten' | 'analytics') => void;
}

export function Navigation({ activeTab, onTabChange }: NavigationProps) {
  return (
    <nav className="bg-white border-b border-gray-200 sticky top-0 z-10">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between items-center h-16">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-primary-600 rounded-lg">
              <Link className="w-6 h-6 text-white" />
            </div>
            <span className="text-xl font-bold text-gray-900">URL Shortener</span>
          </div>

          <div className="flex space-x-1">
            <button
              onClick={() => onTabChange('shorten')}
              className={clsx(
                'px-4 py-2 rounded-lg font-medium transition-colors duration-200 flex items-center gap-2',
                activeTab === 'shorten'
                  ? 'bg-primary-100 text-primary-700'
                  : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
              )}
            >
              <Link className="w-4 h-4" />
              Shorten
            </button>
            <button
              onClick={() => onTabChange('analytics')}
              className={clsx(
                'px-4 py-2 rounded-lg font-medium transition-colors duration-200 flex items-center gap-2',
                activeTab === 'analytics'
                  ? 'bg-primary-100 text-primary-700'
                  : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
              )}
            >
              <BarChart3 className="w-4 h-4" />
              Analytics
            </button>
          </div>
        </div>
      </div>
    </nav>
  );
}