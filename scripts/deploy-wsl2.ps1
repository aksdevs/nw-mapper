# Network Mapper - WSL2 Docker Deployment Script (PowerShell)
# This script sets up and runs the application on WSL2 Ubuntu from Windows

param(
    [switch]$Force = $false
)

$ErrorActionPreference = "Stop"

Write-Host "=========================================" -ForegroundColor Green
Write-Host "Network Mapper - WSL2 Docker Setup      " -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green
Write-Host ""

# Check if we're running in WSL or Windows
$isWSL = (Get-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment" -Name "WSLENV" -ErrorAction SilentlyContinue) -ne $null

if ($isWSL) {
    Write-Host "Running in WSL2" -ForegroundColor Cyan
} else {
    Write-Host "Running in Windows. Switching to WSL2..." -ForegroundColor Cyan
    # This would need to be adapted to call wsl.exe
}

# Check prerequisites
Write-Host "Checking prerequisites..." -ForegroundColor Blue

# Check Docker
try {
    $dockerVersion = (docker --version) 2>$null
    Write-Host "✓ Docker found: $dockerVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker not found. Please install Docker Desktop for Windows with WSL2 support." -ForegroundColor Red
    Write-Host "  Download: https://www.docker.com/products/docker-desktop" -ForegroundColor Yellow
    exit 1
}

# Check Docker Compose
try {
    $composeVersion = (docker-compose --version) 2>$null
    Write-Host "✓ Docker Compose found: $composeVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker Compose not found. Please ensure Docker Desktop includes Docker Compose." -ForegroundColor Red
    exit 1
}

# Set up environment
Write-Host ""
Write-Host "Setting up environment..." -ForegroundColor Blue

# Create .env file if it doesn't exist
if (-not (Test-Path ".env")) {
    Write-Host "Creating .env file..." -ForegroundColor Cyan
    
    $envContent = @"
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
"@
    
    Set-Content -Path ".env" -Value $envContent
    Write-Host "✓ .env file created" -ForegroundColor Green
}

# Create logs directory
New-Item -ItemType Directory -Force -Path "logs" | Out-Null
Write-Host "✓ Logs directory ready" -ForegroundColor Green

# Build and start services
Write-Host ""
Write-Host "Building and starting services..." -ForegroundColor Blue

Write-Host "Starting PostgreSQL container..." -ForegroundColor Cyan
docker-compose up -d postgres
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ PostgreSQL container started" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to start PostgreSQL" -ForegroundColor Red
    exit 1
}

# Wait for PostgreSQL to be ready
Write-Host "Waiting for PostgreSQL to be ready..." -ForegroundColor Yellow
Start-Sleep -Seconds 15

# Initialize database
Write-Host ""
Write-Host "Initializing database schema..." -ForegroundColor Blue

try {
    docker-compose exec -T postgres psql -U mapper -d nw_mapper -a -f /docker-entrypoint-initdb.d/001_init_schema.sql | Out-Null
    Write-Host "✓ Database initialized" -ForegroundColor Green
} catch {
    Write-Host "⚠ Database initialization warning: $_" -ForegroundColor Yellow
}

# Build backend
Write-Host ""
Write-Host "Building application..." -ForegroundColor Blue
docker-compose build api
if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ Build failed" -ForegroundColor Red
    exit 1
}

# Start all services
Write-Host ""
Write-Host "Starting application..." -ForegroundColor Blue
docker-compose up -d api
if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ Failed to start application" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "=========================================" -ForegroundColor Green
Write-Host "Setup Complete!" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green
Write-Host ""

# Get container info
Write-Host "Service Status:" -ForegroundColor Blue
docker-compose ps
Write-Host ""

Write-Host "Access Information:" -ForegroundColor Blue
Write-Host "API URL: http://localhost:8080" -ForegroundColor Cyan
Write-Host "Health Check: http://localhost:8080/health" -ForegroundColor Cyan
Write-Host ""

Write-Host "PostgreSQL Connection:" -ForegroundColor Blue
Write-Host "Host: localhost" -ForegroundColor Cyan
Write-Host "Port: 5432" -ForegroundColor Cyan
Write-Host "Database: nw_mapper" -ForegroundColor Cyan
Write-Host "User: mapper" -ForegroundColor Cyan
Write-Host ""

Write-Host "View Logs:" -ForegroundColor Blue
Write-Host "  API logs: docker-compose logs -f api" -ForegroundColor Cyan
Write-Host "  PostgreSQL logs: docker-compose logs -f postgres" -ForegroundColor Cyan
Write-Host ""

Write-Host "Stop Services:" -ForegroundColor Blue
Write-Host "  docker-compose down" -ForegroundColor Cyan
Write-Host "  docker-compose down -v  # with cleanup" -ForegroundColor Cyan
Write-Host ""
