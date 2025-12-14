#!/bin/bash
set -e

echo "Starting Album Arranger development servers..."

# Start backend in background
echo "Starting Go backend on port 8080..."
(cd backend && go run cmd/server/main.go) &
BACKEND_PID=$!

# Wait for backend to start
sleep 2

# Start frontend
echo "Starting Vite frontend on port 5173..."
(cd frontend && npm run dev) &
FRONTEND_PID=$!

echo ""
echo "Development servers started!"
echo "- Backend: http://localhost:8080"
echo "- Frontend: http://localhost:5173"
echo ""
echo "Press Ctrl+C to stop both servers"

# Cleanup on exit
trap "kill $BACKEND_PID $FRONTEND_PID 2>/dev/null" EXIT

# Wait for user interrupt
wait
