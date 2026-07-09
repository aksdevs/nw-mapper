# Network Mapper

Network Mapper is a Go and React application for analyzing a target domain and mapping the discovered network infrastructure. The backend exposes REST and WebSocket endpoints, and the frontend provides an interactive visualization of nodes, edges, and tabular analysis results.

## Features

- DNS, probing, WHOIS, vendor, and confidence analysis modules
- REST API for starting analysis and fetching results
- WebSocket progress updates during analysis
- React and TypeScript frontend for visualization
- Optional PostgreSQL persistence in Docker Compose deployments
- Docker image that builds both the Go API and React frontend assets

## Tech Stack

- Backend: Go 1.21+
- Frontend: React 18, TypeScript, npm
- API server: `net/http`, `gorilla/mux`, `gorilla/websocket`
- Database: PostgreSQL 15 in Docker Compose, with optional SQL Server configuration support
- Container runtime: Docker and Docker Compose

## Repository Layout

```text
cmd/api/main.go                   Backend API entry point
internal/                         Analysis modules and orchestration
pkg/servers/http.go               HTTP and WebSocket routes
pkg/database/db.go                Database connection and health checks
db/migrations/001_init_schema.sql PostgreSQL schema
frontend/                         React frontend application
Dockerfile                        Multi-stage API/frontend image build
docker-compose.yml                PostgreSQL + API local container stack
Makefile                          Linux/WSL-oriented build helpers
scripts/deploy-wsl2.ps1           Windows PowerShell WSL2 deployment helper
scripts/deploy-wsl2.sh            WSL/Linux deployment helper
```

## Prerequisites

For local builds:

- Go 1.21 or newer
- Node.js 18 or newer
- npm
- Git

For Linux or WSL helper targets:

- GNU Make
- Bash-compatible shell

For Docker builds:

- Docker Engine or Docker Desktop
- Docker Compose v2 (`docker compose`) or legacy `docker-compose`

## Environment Setup

Create a local environment file before running the API or Docker Compose stack.

Windows PowerShell:

```powershell
cd C:\Work\gitrepo\nw-mapper
Copy-Item .env.example .env
```

Linux, macOS, or WSL:

```bash
cd /path/to/nw-mapper
cp .env.example .env
```

The defaults are enough for a local start. Review `.env` if you need custom ports, database credentials, DNS resolvers, probe timeouts, or third-party API keys.

Minimum local values:

```env
SERVER_PORT=8080
LOG_LEVEL=info
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_NAME=nw_mapper
DB_USER=mapper
DB_PASSWORD=mapper_secure_pass_12345
DB_SSL_MODE=disable
```

The API can start without a reachable database and will log a warning, but Docker Compose starts PostgreSQL automatically.

## Build on Windows

Run these commands from a PowerShell terminal at the repository root.

Install dependencies:

```powershell
go mod download
Push-Location frontend
npm install
Pop-Location
```

Build the backend:

```powershell
New-Item -ItemType Directory -Force -Path bin | Out-Null
go build -o .\bin\nw-mapper-api.exe .\cmd\api
```

Build the frontend:

```powershell
Push-Location frontend
npm run build
Pop-Location
```

Run backend tests:

```powershell
go test ./...
```

## Build on Linux, macOS, or WSL

You can use the Makefile on Unix-like shells.

```bash
make install-deps
make build
make test-backend
```

Equivalent manual commands:

```bash
go mod download
cd frontend
npm install
npm run build
cd ..
mkdir -p bin
go build -o bin/nw-mapper-api ./cmd/api
go test ./...
```

## Start Locally

Start the backend and frontend in separate terminals.

Windows backend:

```powershell
.\bin\nw-mapper-api.exe
```

Linux, macOS, or WSL backend:

```bash
./bin/nw-mapper-api
```

If you prefer to run without building first:

```bash
go run ./cmd/api
```

Frontend dev server:

```bash
cd frontend
npm start
```

Local URLs:

- API: `http://localhost:8080`
- Health check: `http://localhost:8080/health`
- Frontend: `http://localhost:3000`

Verify the API:

```bash
curl http://localhost:8080/health
```

Expected response shape:

```json
{
  "status": "healthy",
  "time": "2026-07-09T00:00:00-04:00"
}
```

## Stop Local Services

For foreground processes, press `Ctrl+C` in each terminal running the backend or frontend.

Windows PowerShell alternatives:

```powershell
Stop-Process -Name nw-mapper-api -ErrorAction SilentlyContinue
Stop-Process -Name node -ErrorAction SilentlyContinue
```

Linux, macOS, or WSL alternatives:

```bash
pkill -f nw-mapper-api || true
pkill -f "react-scripts start" || true
```

## Docker Build and Run

The Docker setup builds the React frontend, builds the Go API, starts PostgreSQL, and exposes the API on port `8080`.

With Docker Compose v2:

```bash
docker compose build
docker compose up -d
```

With legacy Docker Compose:

```bash
docker-compose build
docker-compose up -d
```

Check service status:

```bash
docker compose ps
```

View logs:

```bash
docker compose logs -f api
docker compose logs -f postgres
```

Verify the containerized API:

```bash
curl http://localhost:8080/health
```

Build only the image without Compose:

```bash
docker build -t nw-mapper-api .
```

Run only the image without Compose:

```bash
docker run --rm -p 8080:8080 --env-file .env nw-mapper-api
```

When running the image directly, the container will not start PostgreSQL. Use Docker Compose when you want the database container as well.

## Stop Docker Services

Stop the Compose stack while keeping the PostgreSQL volume:

```bash
docker compose down
```

Stop and remove the PostgreSQL volume data:

```bash
docker compose down -v
```

Stop a direct `docker run` container by pressing `Ctrl+C`, or find and stop it:

```bash
docker ps --filter ancestor=nw-mapper-api
docker stop <container-id>
```

## WSL2 Deployment from Windows

The repository includes helper scripts for a Docker-based WSL2 deployment.

PowerShell:

```powershell
cd C:\Work\gitrepo\nw-mapper
.\scripts\deploy-wsl2.ps1
```

WSL or Linux shell:

```bash
cd /mnt/c/Work/gitrepo/nw-mapper
bash scripts/deploy-wsl2.sh
```

For a longer walkthrough, see `WSL2_DEPLOYMENT.md`.

## API Quick Reference

Health check:

```http
GET /health
```

Start analysis:

```http
POST /api/analyze
Content-Type: application/json

{
  "url": "example.com"
}
```

Progress stream:

```http
GET /ws/progress/{analysis_id}
```

Fetch results:

```http
GET /api/results/{analysis_id}
```

## Common Commands

Linux/WSL Make targets:

```bash
make help
make install-deps
make build
make build-backend
make build-frontend
make run-backend
make run-frontend
make test-backend
make fmt
make lint
make clean
make docker-build
make docker-up
make docker-down
```

Windows equivalents:

```powershell
go fmt ./...
go test ./...
go build -o .\bin\nw-mapper-api.exe .\cmd\api
Push-Location frontend; npm run build; Pop-Location
docker compose up -d --build
docker compose down
```

## Troubleshooting

Port `8080` is already in use:

- Change `SERVER_PORT` in `.env`, or stop the process using the port.
- On Windows: `Get-NetTCPConnection -LocalPort 8080 | Select-Object LocalAddress,LocalPort,OwningProcess`
- On Linux/WSL: `lsof -i :8080` or `ss -ltnp | grep 8080`

Docker database is not healthy:

- Check `docker compose logs postgres`.
- Confirm `.env` exists and `DB_PASSWORD` is set.
- Recreate the database volume only when you are comfortable deleting local data: `docker compose down -v`.

Frontend cannot reach the API:

- Confirm the backend is running on `http://localhost:8080`.
- The frontend development server proxies API requests to `http://localhost:8080` via `frontend/package.json`.

Docker Compose command is not found:

- Try `docker-compose` if your environment uses the legacy command.
- Upgrade Docker Desktop or install the Compose plugin if neither command exists.

## License

This project is licensed under the Apache License 2.0. See `LICENSE`.
