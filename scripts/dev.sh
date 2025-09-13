#!/bin/bash

# JitoFlow Development Script
# Starts both backend and frontend services with proper process management

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Function to print colored output
print_color() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# Function to cleanup processes on exit
cleanup() {
    print_color $YELLOW "\n🛑 Shutting down services..."
    
    if [ ! -z "$BACKEND_PID" ]; then
        print_color $CYAN "Stopping backend (PID: $BACKEND_PID)..."
        kill $BACKEND_PID 2>/dev/null || true
    fi
    
    if [ ! -z "$FRONTEND_PID" ]; then
        print_color $CYAN "Stopping frontend (PID: $FRONTEND_PID)..."
        kill $FRONTEND_PID 2>/dev/null || true
    fi
    
    # Kill any remaining processes
    pkill -f "go run ./cmd/server" 2>/dev/null || true
    pkill -f "next dev" 2>/dev/null || true
    
    print_color $GREEN "✅ All services stopped"
    exit 0
}

# Set up signal handlers
trap cleanup SIGINT SIGTERM

print_color $PURPLE "🚀 JitoFlow Development Environment"
print_color $PURPLE "=================================="

# Check if backend .env exists
if [ ! -f ".env" ]; then
    print_color $YELLOW "⚠️  Backend .env file not found, creating from example..."
    cp env.example .env
    print_color $GREEN "✅ Backend .env created. Please edit with your configuration."
fi

# Check if frontend .env.local exists
if [ ! -f "jitoflow-frontend/.env.local" ]; then
    print_color $YELLOW "⚠️  Frontend .env.local file not found, creating from example..."
    cd jitoflow-frontend && cp env.example .env.local && cd ..
    print_color $GREEN "✅ Frontend .env.local created."
fi

# Check if frontend dependencies are installed
if [ ! -d "jitoflow-frontend/node_modules" ]; then
    print_color $YELLOW "📦 Installing frontend dependencies..."
    cd jitoflow-frontend && npm install && cd ..
    print_color $GREEN "✅ Frontend dependencies installed"
fi

print_color $BLUE "\n🔧 Starting services..."

# Start backend
print_color $CYAN "Starting backend server on http://localhost:8080..."
go run ./cmd/server &
BACKEND_PID=$!

# Wait a moment for backend to start
sleep 2

# Start frontend
print_color $CYAN "Starting frontend server on http://localhost:3000..."
cd jitoflow-frontend && npm run dev &
FRONTEND_PID=$!
cd ..

# Wait a moment for both to start
sleep 3

print_color $GREEN "\n✅ Services started successfully!"
print_color $BLUE "📍 Backend:  http://localhost:8080"
print_color $BLUE "📍 Frontend: http://localhost:3000"
print_color $BLUE "📍 Health:   http://localhost:8080/api/health"

print_color $YELLOW "\n💡 Tips:"
print_color $NC "• Open http://localhost:3000 to use the DEX"
print_color $NC "• Backend API is available at http://localhost:8080/api"
print_color $NC "• Press Ctrl+C to stop both services"

# Wait for user to stop
wait
