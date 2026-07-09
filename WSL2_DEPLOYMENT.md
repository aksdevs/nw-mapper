# WSL2 Docker Deployment - Step-by-Step Guide

**Complete walkthrough for deploying Network Mapper on WSL2 Ubuntu**

## Overview

This guide walks you through deploying the Network Mapper application to your WSL2 Ubuntu environment with PostgreSQL persistence using Docker containers.

**Estimated time:** 15-20 minutes  
**Prerequisites:** Windows 10/11 with WSL2, Docker Desktop installed  
**Target:** WSL2 Ubuntu running on DESKTOP-2G7OVO3

---

## Phase 1: Prerequisites Check (5 minutes)

### Step 1.1: Verify Docker Desktop is Running

**On Windows:**
1. Open Docker Desktop application
2. Wait for status to show "Docker is running"
3. In Windows PowerShell:
```powershell
docker version
# Should show both Client and Server information
```

### Step 1.2: Enable WSL2 Backend for Docker

**In Docker Desktop:**
1. Click Settings (gear icon) → Resources
2. Find "WSL Integration" section
3. Toggle "Ubuntu" to enabled
4. Click "Apply & Restart"

### Step 1.3: Verify WSL2 Ubuntu Access

**In PowerShell or WSL2 terminal:**
```bash
wsl --list --verbose
# Output should show Ubuntu with VERSION 2

# Switch to WSL2
wsl -d Ubuntu

# Verify we're in WSL
echo $WSL_DISTRO_NAME
# Output: Ubuntu
```

### Step 1.4: Install prerequisites in WSL2 (First Time Only)

```bash
# Update package lists
sudo apt update

# Install required tools
sudo apt install -y curl wget git

# Verify Docker CLI works in WSL2
docker --version
docker-compose --version
```

✅ **Checkpoint:** Docker and WSL2 are ready

---

## Phase 2: Project Setup (2 minutes)

### Step 2.1: Clone/Navigate to Project

**If first time:**
```bash
# Navigate to project location
cd /mnt/d/gitrepo/nw-mapper

# Or from Windows path
# D:\gitrepo\nw-mapper maps to /mnt/d/gitrepo/nw-mapper in WSL2

# Verify files exist
ls -la | head
# Should show Dockerfile, docker-compose.yml, go.mod, etc.
```

### Step 2.2: Verify Project Structure

```bash
# Check essential files
ls -la | grep -E "Dockerfile|docker-compose|\.env|go\.mod|package\.json"

# Should show:
# - Dockerfile ✓
# - docker-compose.yml ✓
# - go.mod ✓
# - package.json ✓
```

✅ **Checkpoint:** Project files are accessible

---

## Phase 3: Configuration (3 minutes)

### Step 3.1: Create Environment File

```bash
# Create .env in project root
cat > .env << 'EOF'
# Database Settings
DB_HOST=postgres
DB_PORT=5432
DB_NAME=nw_mapper
DB_USER=mapper
DB_PASSWORD=mapper_secure_pass_12345

# Application Settings
SERVER_PORT=:8080
LOG_LEVEL=info
API_TIMEOUT=30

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

# Verify file created
cat .env | head
```

### Step 3.2: Create Logs Directory

```bash
# Create logs directory
mkdir -p logs

# Verify permissions
ls -ld logs
```

✅ **Checkpoint:** Configuration files created

---

## Phase 4: Docker Build (5 minutes)

### Step 4.1: Build Docker Images

```bash
# Build all services (postgres and api)
docker-compose build

# Expected output:
# Building postgres
# Building api
# Successfully tagged nw-mapper:api
# Successfully tagged nw-mapper:postgres
```

**Troubleshooting:**
```bash
# If build fails with "base image not found"
docker pull postgres:15-alpine
docker pull golang:1.21-alpine
docker pull node:18-alpine

# Then retry build
docker-compose build --no-cache
```

### Step 4.2: Verify Images Created

```bash
docker images | grep nw-mapper
# Should show two images:
# - nw-mapper         api          <IMAGE_ID>
# - postgres          15-alpine    <IMAGE_ID>
```

✅ **Checkpoint:** Docker images built successfully

---

## Phase 5: Start PostgreSQL (3 minutes)

### Step 5.1: Start PostgreSQL Container

```bash
# Start only PostgreSQL first
docker-compose up -d postgres

# Expected output:
# Creating nw-mapper-postgres ... done

# Verify container is running
docker-compose ps postgres
# Should show postgres container as Up
```

### Step 5.2: Wait for PostgreSQL to Be Ready

```bash
# Check if PostgreSQL is healthy
for i in {1..30}; do
  if docker-compose exec -T postgres pg_isready -U mapper &>/dev/null; then
    echo "✓ PostgreSQL is ready"
    break
  fi
  echo "Waiting for PostgreSQL... ($i/30)"
  sleep 1
done
```

### Step 5.3: Initialize Database Schema

```bash
# The schema auto-initializes via docker-entrypoint-initdb.d
# But we can verify tables were created:

docker-compose exec postgres psql -U mapper -d nw_mapper -c "\dt"

# Expected output:
#               List of relations
#  Schema |        Name         | Type  | Owner
# --------+---------------------+-------+-------
#  public | analysis_results    | table | mapper
#  public | analysis_sessions   | table | mapper
#  public | confidence_info     | table | mapper
#  ... (8 total tables)
```

**If tables not created:**
```bash
# Manually initialize
docker-compose exec -T postgres psql -U mapper -d nw_mapper -f /db/migrations/001_init_schema.sql

# Verify again
docker-compose exec postgres psql -U mapper -d nw_mapper -c "\dt"
```

✅ **Checkpoint:** PostgreSQL is running with schema initialized

---

## Phase 6: Start API Server (2 minutes)

### Step 6.1: Start API Container

```bash
# Start API service (depends_on postgres being healthy)
docker-compose up -d api

# Expected output:
# Creating nw-mapper-api ... done

# Verify container is running
docker-compose ps api
# Should show api container as Up
```

### Step 6.2: Wait for API to Start

```bash
# Watch startup logs
docker-compose logs -f api

# Expected output (press Ctrl+C after you see these):
# [INFO] Network Mapper API starting...
# [INFO] Attempting to connect to database...
# [INFO] Database connected successfully: postgres:5432/nw_mapper
# [INFO] API listening on :8080

# Exit log view
# Press Ctrl+C
```

### Step 6.3: Test API Health

```bash
# Simple health check
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","database":"connected","timestamp":"2024-XX-XXT00:00:00Z"}

# Or with verbose output
curl -v http://localhost:8080/health
# Should show 200 OK status
```

✅ **Checkpoint:** API is running and responding

---

## Phase 7: Verification (3 minutes)

### Step 7.1: Check All Services

```bash
# View all running containers
docker-compose ps

# Expected output:
# NAME                  IMAGE               STATUS
# nw-mapper-postgres    postgres:15         Up 5 minutes
# nw-mapper-api         nw-mapper:api       Up 2 minutes
```

### Step 7.2: Test Full API Stack

```bash
# 1. Health check (already done above)
curl http://localhost:8080/health

# 2. Test analysis endpoint
curl -X POST http://localhost:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"url": "google.com"}' \
  | jq .

# Expected response (example):
# {
#   "analysis_id": "550e8400-e29b-41d4-a716-446655440000",
#   "status": "queued",
#   "created_at": "2024-01-15T10:30:00Z"
# }

# 3. Retrieve results (use analysis_id from above)
curl http://localhost:8080/api/results/550e8400-e29b-41d4-a716-446655440000 | jq .

# 4. Monitor progress with WebSocket
# (In separate terminal)
websocat ws://localhost:8080/ws/progress/550e8400-e29b-41d4-a716-446655440000
# Or if websocat not installed, use wscat:
# npm install -g wscat
# wscat -c ws://localhost:8080/ws/progress/550e8400-e29b-41d4-a716-446655440000
```

### Step 7.3: Verify Database Records

```bash
# Check if analysis was stored
docker-compose exec postgres psql -U mapper -d nw_mapper -c "
SELECT COUNT(*) as total_analyses FROM analysis_sessions;
"

# Expected output:
#  total_analyses
# ----------------
#               1

# View analysis details
docker-compose exec postgres psql -U mapper -d nw_mapper -c "
SELECT analysis_id, url, status, created_at FROM analysis_sessions ORDER BY created_at DESC LIMIT 5;
"
```

✅ **Checkpoint:** All systems operational and data persisting

---

## Phase 8: Daily Operations

### Start Services

```bash
cd /mnt/d/gitrepo/nw-mapper
docker-compose up -d
```

### Stop Services

```bash
docker-compose down
# Data persists in volumes
```

### View Logs

```bash
# API logs
docker-compose logs -f api

# Database logs
docker-compose logs -f postgres

# All logs
docker-compose logs -f
```

### Access Database

```bash
# Interactive psql session
docker-compose exec postgres psql -U mapper -d nw_mapper

# Run query
docker-compose exec postgres psql -U mapper -d nw_mapper -c "SELECT COUNT(*) FROM network_nodes;"
```

---

## Phase 9: Backup & Maintenance

### Backup Database

```bash
# Backup to SQL file
docker-compose exec postgres pg_dump -U mapper nw_mapper > nw_mapper_backup.sql

# Verify backup
ls -lh nw_mapper_backup.sql
```

### Restore from Backup

```bash
# Restore from backup file
docker-compose exec -T postgres psql -U mapper -d nw_mapper < nw_mapper_backup.sql
```

### Clean Up Old Data

```bash
# Remove analyses older than 30 days
docker-compose exec postgres psql -U mapper -d nw_mapper << 'EOF'
DELETE FROM analysis_results WHERE created_at < NOW() - INTERVAL '30 days';
DELETE FROM analysis_sessions WHERE created_at < NOW() - INTERVAL '30 days';
VACUUM; -- Reclaim space
EOF
```

---

## Troubleshooting Guide

### Problem: Port 8080 Already in Use

```bash
# Find what's using port 8080
sudo lsof -i :8080

# Option 1: Stop the process
sudo kill -9 <PID>

# Option 2: Use different port in docker-compose.yml
# Change: ports: ["8080:8080"]
# To:     ports: ["8081:8080"]
# Then rebuild and restart
```

### Problem: PostgreSQL Won't Connect

```bash
# Check PostgreSQL is running
docker-compose ps postgres

# Check logs
docker-compose logs postgres

# Test connection manually
docker-compose exec postgres psql -U mapper -d nw_mapper -c "SELECT 1"

# If still fails, restart
docker-compose down postgres
docker-compose up -d postgres
sleep 15
```

### Problem: API Container Crashes on Start

```bash
# Check logs
docker-compose logs api

# Common causes:
# 1. Database not ready - wait longer
# 2. Database connection string wrong - check .env
# 3. Database doesn't exist - run schema init

# Restart
docker-compose restart api
```

### Problem: "Cannot find application/nw-mapper"

```bash
# Rebuild images
docker-compose build --no-cache

# Verify build succeeded
docker images | grep nw-mapper
```

### Problem: WebSocket Connection Refused

```bash
# Verify API is responding
curl http://localhost:8080/health

# Check firewall (if WSL2 issues)
# In Windows, verify no firewall blocking port 8080

# Try direct WebSocket test with separate container
docker-compose exec api curl ws://localhost:8080/ws/progress/test
```

---

## Next Steps

### After Successful Deployment

1. **Frontend Access**
   - Navigate to `http://localhost:8080` in browser
   - Frontend will be served by API container
   - Can submit URLs for analysis

2. **Scale Operations**
   - Run analyses on various domains
   - Monitor database growth
   - Backup regularly

3. **Production Deployment**
   - Change DB_PASSWORD to strong password
   - Enable TLS/SSL
   - Configure proper logging
   - Set up monitoring

4. **Development**
   - See [DEVELOPMENT.md](../docs/DEVELOPMENT.md) for code changes
   - See [API.md](../docs/API.md) for API details

---

## Quick Reference

```bash
# Status
docker-compose ps

# Logs
docker-compose logs -f

# Restart
docker-compose restart

# Stop
docker-compose down

# Database access
docker-compose exec postgres psql -U mapper -d nw_mapper

# Health check
curl http://localhost:8080/health

# Full start from stopped state
docker-compose up -d
```

---

## Support

For detailed troubleshooting, see:
- [DEPLOYMENT.md](../DEPLOYMENT.md) - Comprehensive deployment guide
- [QUICK_REFERENCE.md](../QUICK_REFERENCE.md) - Command reference
- [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md) - Technical architecture
- [docs/API.md](../docs/API.md) - API endpoints

## Need Help?

1. Check logs: `docker-compose logs api`
2. Check configuration: `cat .env`
3. Run health check: `curl http://localhost:8080/health`
4. Verify containers: `docker-compose ps`

