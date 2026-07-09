# Multi-stage build for Network Mapper

# Stage 1: Build frontend
FROM node:18-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build backend with CGO for PostgreSQL driver
FROM golang:1.21-alpine AS backend-builder
RUN apk add --no-cache gcc musl-dev postgresql-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o bin/nw-mapper-api ./cmd/api

# Stage 3: Runtime
FROM alpine:latest
WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    net-tools \
    iputils \
    bind-tools \
    whois \
    mtr \
    curl \
    postgresql-client \
    traceroute \
    bash

# Copy backend binary
COPY --from=backend-builder /app/bin/nw-mapper-api ./

# Copy frontend build (if built)
COPY --from=frontend-builder /app/frontend/build ./frontend/build 2>/dev/null || true

# Expose ports
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# Run the application
CMD ["./nw-mapper-api"]
