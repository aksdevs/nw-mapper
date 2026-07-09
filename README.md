# Network Mapper

Network Mapper is a Go + React application that analyzes a target domain, maps discovered network infrastructure, and returns graph-friendly results.

It exposes:
- REST APIs for starting analysis and fetching results
- WebSocket progress updates
- A React frontend for visualization

## Features

- Layered network analysis (DNS, probe, WHOIS, vendor confidence)
- Graph-oriented results (nodes, edges, table rows)
- Modular backend architecture in Go
- React frontend with live progress updates
- Optional Docker-based deployment with PostgreSQL

## Tech Stack

- Backend: Go
- Frontend: React + TypeScript
- API server: net/http + gorilla/mux + WebSocket
- Database (container mode): PostgreSQL 15
- Orchestration: Docker Compose

## Repository Layout

```text
cmd/api/main.go                 Entry point for backend API
internal/                       Analysis modules (probe, dns, whois, etc.)
pkg/servers/http.go             HTTP and WebSocket routes
pkg/database/db.go              Database connection and health checks
frontend/                       React frontend application
db/migrations/001_init_schema.sql PostgreSQL schema
docker-compose.yml              API + PostgreSQL containers
scripts/deploy-wsl2.ps1         Windows PowerShell deployment helper
scripts/deploy-wsl2.sh          WSL/Linux Bash deployment helper
```

## Prerequisites

### For local development

- Go 1.21+
- Node.js 18+
- npm
- Make (optional but recommended)

### For Docker deployment (Windows + WSL2)

- Docker Desktop with WSL2 backend enabled
- WSL2 Ubuntu distribution (if using WSL commands)

## Setup

### 1. Configure environment

PowerShell:

```bash
cd d:\gitrepo\nw-mapper
copy .env.example .env
```

Bash/WSL:

```bash
cd /mnt/d/gitrepo/nw-mapper
cp .env.example .env
```

Edit `.env` as needed. Minimum useful values:

```env
SERVER_PORT=8080
LOG_LEVEL=info
DB_PASSWORD=mapper_secure_pass_12345
```

### 2. Install dependencies

```bash
make install-deps
```

If `make` is unavailable on your shell, run:

```bash
go mod download
cd frontend
npm install
```

### 3. Start backend

```bash
make run-backend
```

Backend URL: `http://localhost:8080`

### 4. Start frontend

Open a second terminal:

```bash
cd d:\gitrepo\nw-mapper\frontend
npm start
```

Frontend URL: `http://localhost:3000`

### 5. Verify setup

```bash
curl http://localhost:8080/health
```

Expected response shape:

```json
{
  "status": "healthy",
  "time": "2026-07-09T00:00:00Z"
}
```

## Run with Docker (API + PostgreSQL)

From project root:

```bash
docker-compose up -d --build
```

Check status:

```bash
docker-compose ps
```

Stop:

```bash
docker-compose down
```

Clean stop (also removes DB volume data):

```bash
docker-compose down -v
```

## WSL2 Deployment (Windows)

You can use the helper scripts:

PowerShell:

```powershell
cd D:\gitrepo\nw-mapper
.\scripts\deploy-wsl2.ps1
```

WSL/Bash:

```bash
cd /mnt/d/gitrepo/nw-mapper
bash scripts/deploy-wsl2.sh
```

After deployment, verify:

```bash
curl http://localhost:8080/health
```

If you prefer a full guided walkthrough, see `WSL2_DEPLOYMENT.md`.

## API Quick Reference

### Health check

`GET /health`

### Start analysis

`POST /api/analyze`

Request:

```json
{
  "url": "example.com"
}
```

Response fields:
- `analysis_id`
- `status`
- `progress_url`
- `results_url`

### Progress stream

`GET /ws/progress/{analysis_id}` (WebSocket)

### Fetch results

`GET /api/results/{analysis_id}`

## Development Commands

```bash
make install-deps      # Go + frontend dependencies
make build             # Build backend + frontend
make build-backend
make build-frontend
make run-backend
make run-frontend
make test-backend
make fmt
make lint
make clean
```

## Troubleshooting

- Port already in use:
  - change app port with `SERVER_PORT` in `.env`
  - or stop conflicting process/container
- Docker database not healthy:
  - run `docker-compose logs postgres`
  - ensure `.env` exists and `DB_PASSWORD` is set
- Frontend cannot reach API:
  - ensure backend is running on `localhost:8080`
  - if needed set `REACT_APP_API_URL` in frontend environment

## License

Apache License 2.0. See `LICENSE`.
