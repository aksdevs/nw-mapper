#!/bin/bash

# Network Mapper - WSL2 Docker Deployment Script
# This script sets up and runs the application on WSL2 Ubuntu

set -e

echo "========================================="
echo "Network Mapper - WSL2 Docker Setup"
echo "========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check prerequisites
echo -e "${BLUE}Checking prerequisites...${NC}"

if ! command -v docker &> /dev/null; then
    echo -e "${YELLOW}Docker not found. Installing Docker...${NC}"
    curl -fsSL https://get.docker.com -o get-docker.sh
    sudo sh get-docker.sh
    sudo usermod -aG docker $USER
    echo -e "${GREEN}Docker installed. You may need to restart your shell.${NC}"
fi

if ! command -v docker-compose &> /dev/null; then
    echo -e "${YELLOW}Docker Compose not found. Installing Docker Compose...${NC}"
    sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
    sudo chmod +x /usr/local/bin/docker-compose
    echo -e "${GREEN}Docker Compose installed.${NC}"
fi

# Check PostgreSQL (should be running on host or we'll use Docker)
echo -e "${BLUE}Checking PostgreSQL...${NC}"
if command -v psql &> /dev/null; then
    if pg_isready -h localhost &> /dev/null; then
        echo -e "${GREEN}PostgreSQL is running on the host.${NC}"
        read -p "Do you want to use host PostgreSQL or Docker PostgreSQL? (host/docker) [docker]: " PG_CHOICE
        PG_CHOICE=${PG_CHOICE:-docker}
    else
        echo -e "${YELLOW}PostgreSQL not running. Will use Docker PostgreSQL.${NC}"
        PG_CHOICE="docker"
    fi
else
    echo -e "${YELLOW}PostgreSQL CLI tools not found. Will use Docker PostgreSQL.${NC}"
    PG_CHOICE="docker"
fi

# Set up environment
echo -e "${BLUE}Setting up environment...${NC}"

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "Creating .env file..."
    cat > .env << 'EOF'
# Database Settings
DB_PASSWORD=mapper_secure_pass_12345

# Application Settings
SERVER_PORT=8080
LOG_LEVEL=info

# Probe Settings
PROBE_TIMEOUT=10
PROBE_MAX_HOPS=30
PROBE_CONCURRENT_WORKERS=5

# DNS Settings
DNS_TIMEOUT=5
DNS_NAMESERVERS=8.8.8.8,8.8.4.4,1.1.1.1

# WHOIS Settings
WHOIS_TIMEOUT=5

# Cache Settings
CACHE_TTL_SECONDS=3600
CACHE_MAX_ENTRIES=10000
EOF
    echo -e "${GREEN}.env file created${NC}"
fi

# Create logs directory
mkdir -p logs
chmod 777 logs

# Build and start services
echo -e "${BLUE}Building and starting services...${NC}"

if [ "$PG_CHOICE" = "docker" ]; then
    echo "Using Docker PostgreSQL..."
    docker-compose up -d postgres
    echo -e "${GREEN}PostgreSQL container started${NC}"
    
    # Wait for PostgreSQL to be ready
    echo "Waiting for PostgreSQL to be ready..."
    sleep 10
    
    # Initialize database
    echo -e "${BLUE}Initializing database schema...${NC}"
    docker-compose exec -T postgres psql -U mapper -d nw_mapper -a -f /docker-entrypoint-initdb.d/001_init_schema.sql
    
    echo -e "${GREEN}Database initialized${NC}"
else
    echo "Using host PostgreSQL..."
    psql -U postgres -c "CREATE DATABASE nw_mapper;" || true
    psql -U postgres -d nw_mapper -a -f db/migrations/001_init_schema.sql
fi

# Build backend
echo -e "${BLUE}Building application...${NC}"
docker-compose build api

# Start all services
echo -e "${BLUE}Starting application...${NC}"
docker-compose up -d api

echo ""
echo -e "${GREEN}=========================================${NC}"
echo -e "${GREEN}Setup Complete!${NC}"
echo -e "${GREEN}=========================================${NC}"
echo ""

# Get container info
echo -e "${BLUE}Service Status:${NC}"
docker-compose ps

echo ""
echo -e "${BLUE}Access Information:${NC}"
echo "API URL: http://localhost:8080"
echo "Health Check: http://localhost:8080/health"
echo ""

if [ "$PG_CHOICE" = "docker" ]; then
    echo -e "${BLUE}PostgreSQL Connection:${NC}"
    echo "Host: localhost"
    echo "Port: 5432"
    echo "Database: nw_mapper"
    echo "User: mapper"
    echo ""
    echo "Connect with:"
    echo "  psql -h localhost -U mapper -d nw_mapper"
fi

echo -e "${BLUE}View Logs:${NC}"
echo "API logs: docker-compose logs -f api"
echo "PostgreSQL logs: docker-compose logs -f postgres"
echo ""

echo -e "${BLUE}Stop Services:${NC}"
echo "docker-compose down"
echo ""

echo -e "${BLUE}Note: Full stop + cleanup volumes:${NC}"
echo "docker-compose down -v"
echo ""
