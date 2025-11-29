# MégaCoinche Monorepo Makefile
.PHONY: build test clean dev

# Build targets
build:
	@echo "Building backend..."
	cd backend && go build -o ../bin/backend .
	@echo "Building frontend..."
	cd frontend && npm install && npm run build

# Test targets
test:
	@echo "Running backend tests..."
	cd backend && go test ./...
	@echo "Running frontend tests..."
	cd frontend && npm run test

# Development targets
dev: dev-backend dev-frontend

dev-backend:
	@echo "Starting backend in development mode..."
	cd backend && go run main.go &

dev-frontend:
	@echo "Starting frontend in development mode..."
	cd frontend && npm run dev

# Clean targets
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	cd backend && go clean
	cd frontend && rm -rf dist/

# Install dependencies
install:
	@echo "Installing backend dependencies..."
	cd backend && go mod tidy
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

# Run both services
run: install
	@echo "Running both services..."
	cd backend && go run main.go &
	cd frontend && npm run dev &

# Initialize the project
init: install
	@echo "Project initialized successfully!"
	@echo "To run the development servers, use: make dev"
