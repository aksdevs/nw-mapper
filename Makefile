.PHONY: build build-backend build-frontend run run-backend run-frontend test clean docker-build docker-up docker-down help install-deps fmt lint

# Variables
BACKEND_BINARY=nw-mapper-api
FRONTEND_DIR=frontend
GO_VERSION=$(shell go version | awk '{print $$3}')

help:
	@echo "Network Mapper - Build Targets"
	@echo ""
	@echo "Backend:"
	@echo "  make build-backend    - Build Go backend binary"
	@echo "  make run-backend      - Run Go backend locally"
	@echo "  make test-backend     - Run Go backend tests"
	@echo ""
	@echo "Frontend:"
	@echo "  make build-frontend   - Build React frontend"
	@echo "  make run-frontend     - Run React dev server"
	@echo ""
	@echo "Combined:"
	@echo "  make build            - Build both backend and frontend"
	@echo "  make run              - Run backend + frontend (requires two terminals)"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build     - Build Docker image"
	@echo "  make docker-up        - Start Docker container"
	@echo "  make docker-down      - Stop Docker container"
	@echo ""
	@echo "Development:"
	@echo "  make fmt              - Format Go code with gofmt"
	@echo "  make lint             - Run Go linter"
	@echo "  make clean            - Remove build artifacts"
	@echo "  make install-deps     - Install Go dependencies"

# Backend targets
build-backend:
	@echo "Building Go backend..."
	go build -o bin/$(BACKEND_BINARY) ./cmd/api

run-backend: build-backend
	@echo "Running backend on http://localhost:8080"
	./bin/$(BACKEND_BINARY)

test-backend:
	@echo "Running backend tests..."
	go test -v ./...

# Frontend targets
install-deps:
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Installing Node dependencies..."
	cd $(FRONTEND_DIR) && npm install

build-frontend:
	@echo "Building React frontend..."
	cd $(FRONTEND_DIR) && npm run build

run-frontend:
	@echo "Running React dev server on http://localhost:3000"
	cd $(FRONTEND_DIR) && npm start

# Combined targets
build: build-backend build-frontend
	@echo "Build complete!"

run: run-backend
	@echo "Backend running. In another terminal, run: make run-frontend"

# Docker targets
docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-up: docker-build
	@echo "Starting Docker containers..."
	docker-compose up

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

# Code quality
fmt:
	@echo "Formatting Go code..."
	go fmt ./...

lint:
	@echo "Running Go linter..."
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@latest run ./...

# Cleanup
clean:
	@echo "Cleaning up..."
	rm -f bin/$(BACKEND_BINARY)
	go clean
	cd $(FRONTEND_DIR) && npm run build:clean || true
	find . -name "*.out" -type f -delete

version:
	@echo "Go Version: $(GO_VERSION)"
	@echo "App Binary: $(BACKEND_BINARY)"
