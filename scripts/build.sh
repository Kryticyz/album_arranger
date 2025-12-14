#!/bin/bash
set -e

echo "Building Album Arranger for production..."

# Clean previous builds
echo "Cleaning previous builds..."
rm -rf dist
mkdir -p dist/static

# Build frontend
echo "Building frontend..."
cd frontend
npm run build
cd ..

# Copy frontend build to dist
echo "Copying frontend build..."
cp -r frontend/dist/* dist/static/

# Build backend
echo "Building backend..."
cd backend
go build -o ../dist/album_arranger cmd/server/main.go
cd ..

# Copy necessary backend files
echo "Copying backend files..."
cp -r backend/migrations dist/
mkdir -p dist/storage/songs dist/storage/covers
mkdir -p dist/data

echo ""
echo "Build complete!"
echo ""
echo "To run the production build:"
echo "  cd dist"
echo "  ENV=prod ./album_arranger"
echo ""
echo "The server will start on http://localhost:8080"
