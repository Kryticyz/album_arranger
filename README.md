# Album Arranger

A full-stack web application for arranging songs into custom album orders. Upload songs, create multiple arrangements, and preview them with built-in audio playback.

## Features

- **Album Management**: Create and manage multiple albums with cover images
- **Song Upload**: Upload audio files (MP3, WAV, FLAC, M4A) with automatic metadata extraction
- **Arrangement Editor**: Drag-and-drop interface for creating custom song orders
- **Audio Player**: Built-in player with seek controls and caching for offline playback
- **Responsive Design**: Clean, minimalist UI that works on desktop and mobile

## Technology Stack

### Backend
- **Go** - Minimalist REST API
- **Chi** - HTTP router
- **SQLite** - Embedded database
- **Local filesystem** - File storage

### Frontend
- **React** - UI framework
- **TypeScript** - Type safety
- **Redux Toolkit** - State management
- **@dnd-kit** - Drag-and-drop functionality
- **Vite** - Build tool
- **SASS** - Styling

## Prerequisites

- **Go** 1.21 or higher
- **Node.js** 18 or higher
- **npm** or **yarn**

## Quick Start

### 1. Clone the repository

```bash
git clone <repository-url>
cd album_arranger
```

### 2. Install dependencies

**Backend:**
```bash
cd backend
go mod download
cd ..
```

**Frontend:**
```bash
cd frontend
npm install
cd ..
```

### 3. Run development servers

```bash
./scripts/dev.sh
```

This will start:
- Backend API on `http://localhost:8080`
- Frontend dev server on `http://localhost:5173`

Open `http://localhost:5173` in your browser to use the application.

## Development

### Backend Development

The backend follows a clean architecture pattern:

```
backend/
├── cmd/server/          # Application entry point
├── internal/
│   ├── api/            # HTTP handlers and routing
│   ├── models/         # Data models
│   ├── repository/     # Database layer
│   ├── service/        # Business logic
│   └── config/         # Configuration
├── migrations/         # Database migrations
└── storage/           # Uploaded files
```

**Run backend only:**
```bash
cd backend
go run cmd/server/main.go
```

**Run tests:**
```bash
cd backend
go test ./...
```

### Frontend Development

The frontend uses React with TypeScript:

```
frontend/src/
├── components/         # React components
├── store/             # Redux store and slices
├── services/          # API client and cache
├── types/             # TypeScript definitions
├── styles/            # SASS stylesheets
└── utils/             # Utility functions
```

**Run frontend only:**
```bash
cd frontend
npm run dev
```

**Run tests:**
```bash
cd frontend
npm test
```

**Build for production:**
```bash
cd frontend
npm run build
```

## Production Build

Build the entire application for production:

```bash
./scripts/build.sh
```

This creates a `dist/` directory with:
- Compiled Go binary
- Frontend static files
- Database migrations
- Storage directories

**Run the production build:**
```bash
cd dist
ENV=prod ./album_arranger
```

The server will serve both the API and frontend on `http://localhost:8080`.

## API Endpoints

### Albums
- `GET /api/albums` - List all albums
- `POST /api/albums` - Create album
- `GET /api/albums/:id` - Get album details
- `PUT /api/albums/:id` - Update album
- `DELETE /api/albums/:id` - Delete album
- `POST /api/albums/:id/cover` - Upload cover image

### Songs
- `POST /api/albums/:albumId/songs` - Upload songs
- `GET /api/albums/:albumId/songs` - List songs
- `GET /api/songs/:id` - Get song metadata
- `GET /api/songs/:id/stream` - Stream song (supports range requests)
- `DELETE /api/songs/:id` - Delete song

### Arrangements
- `GET /api/albums/:albumId/arrangements` - List arrangements
- `POST /api/albums/:albumId/arrangements` - Create arrangement
- `GET /api/arrangements/:id` - Get arrangement
- `PUT /api/arrangements/:id` - Update arrangement
- `DELETE /api/arrangements/:id` - Delete arrangement

## Configuration

Environment variables:

- `PORT` - Server port (default: 8080)
- `DB_PATH` - SQLite database path (default: ./data/albums.db)
- `STORAGE_PATH` - File storage path (default: ./storage)
- `STATIC_PATH` - Frontend static files (default: ./static)
- `ENV` - Environment (dev/prod, default: dev)

## Features in Detail

### Client-Side Caching

Songs are automatically cached in IndexedDB after upload or first playback for:
- Faster playback
- Offline support
- Reduced server load

### Drag-and-Drop Arrangements

Create custom song orders by dragging songs in the arrangement editor. Multiple arrangements can be saved for each album.

### Audio Streaming

The backend supports HTTP range requests, allowing:
- Seeking within songs
- Progressive loading
- Bandwidth optimization

## Browser Support

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

Requires support for:
- IndexedDB
- ES2020
- CSS Grid

## Project Structure

```
album_arranger/
├── backend/           # Go backend
├── frontend/          # React frontend
├── scripts/           # Build and dev scripts
└── README.md         # This file
```

## License

MIT

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests
5. Submit a pull request

## Troubleshooting

**Backend won't start:**
- Ensure Go 1.21+ is installed
- Check that port 8080 is available
- Verify database migrations exist in `backend/migrations/`

**Frontend won't start:**
- Run `npm install` in the frontend directory
- Clear node_modules and reinstall if needed
- Check that port 5173 is available

**Songs won't upload:**
- Check file format (MP3, WAV, FLAC, M4A only)
- Ensure file size is under 100MB
- Verify storage directory has write permissions

**Audio won't play:**
- Check browser console for errors
- Verify song was uploaded successfully
- Clear IndexedDB cache and retry

## Future Enhancements

- Multi-user support with authentication
- Collaborative arrangements
- Export arrangements to playlist formats
- Advanced audio visualization
- Batch song editing
- Cloud storage integration
