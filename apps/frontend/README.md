# URL Shortener Frontend

A modern, responsive web interface for the URL Shortener service built with React, TypeScript, and Tailwind CSS.

## Features

- **URL Shortening**: Clean, intuitive interface for shortening long URLs
- **Analytics Dashboard**: View detailed analytics for shortened URLs including:
  - Total clicks
  - Unique visitors
  - Recent click history
  - Creation timestamps
- **Recent URLs**: Local storage of recently shortened URLs
- **Responsive Design**: Works seamlessly on desktop and mobile devices
- **Real-time Feedback**: Instant error handling and success notifications
- **Copy to Clipboard**: One-click copying of shortened URLs

## Technology Stack

- **React 18** - Modern React with hooks
- **TypeScript** - Type-safe development
- **Vite** - Fast build tool and development server
- **Tailwind CSS** - Utility-first CSS framework
- **Lucide React** - Beautiful, customizable icons

## Development

### Prerequisites

- Node.js 18 or higher
- npm or yarn

### Local Development

```bash
# From apps/frontend directory
cd apps/frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

The application will be available at `http://localhost:3000`.

### Building for Production

```bash
npm run build
```

The built files will be in the `dist` directory.

### Docker Development

```bash
# From project root
docker-compose up frontend
```

## API Integration

The frontend communicates with the backend API through:

- `POST /api/shorten` - Create shortened URLs
- `GET /api/analytics/:shortCode` - Get analytics data
- `GET /health` - Health check

The API base URL is configurable through the Vite proxy configuration.

## Project Structure

```
src/
├── components/          # React components
│   ├── Analytics.tsx    # Analytics dashboard
│   ├── Navigation.tsx   # Navigation bar
│   └── UrlShortener.tsx # URL shortening form
├── hooks/              # Custom React hooks
│   └── useLocalStorage.ts
├── services/           # API services
│   └── api.ts
├── types/              # TypeScript type definitions
│   └── api.ts
├── App.tsx             # Main application component
├── main.tsx            # Application entry point
└── index.css           # Global styles
```

## Environment Variables

- `VITE_API_URL` - Backend API URL (default: proxied through Vite)

## Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)