# Docker Setup Guide

This guide explains how to run the Tilaxi Workspace Engine locally using Docker and Docker Compose.

## Prerequisites

- Docker Engine 20.10+ installed
- Docker Compose V2 (or docker-compose 1.29+)
- At least 2GB of free disk space

## Architecture

The Docker setup consists of:

- **workspace-engine**: Go service built with multi-stage Dockerfile
  - Build stage: Compiles static binary with `CGO_ENABLED=0`
  - Runtime stage: Scratch image (minimal, ~8MB)
- **postgres**: PostgreSQL 16 database with persistent storage
- **Network**: Bridge network for service communication
- **Volumes**: Persistent volume for PostgreSQL data

## Quick Start

### 1. Clone and Navigate

```bash
cd /path/to/tilaxi
```

### 2. Configure Environment

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` if you want to change default values:

```bash
# Application Configuration
APP_PORT=8080
SHUTDOWN_TIMEOUT_SECONDS=30

# PostgreSQL Configuration
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=workspace_engine
POSTGRES_PORT=5432
```

### 3. Start Services

```bash
docker-compose up -d
```

This will:
1. Build the workspace-engine Docker image
2. Pull PostgreSQL image
3. Start both services
4. Create network and volumes
5. Run database initialization

### 4. Check Status

```bash
# View running containers
docker-compose ps

# View logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f workspace-engine
docker-compose logs -f postgres
```

### 5. Access the Service

The workspace-engine API will be available at:
- **HTTP**: http://localhost:8080
- **Health Check**: http://localhost:8080/health (check externally with curl)

## Docker Commands

### Build and Start

```bash
# Build and start in detached mode
docker-compose up -d

# Build with no cache
docker-compose build --no-cache

# Start services
docker-compose start

# Stop services
docker-compose stop

# Restart services
docker-compose restart
```

### Logs and Debugging

```bash
# View logs (all services)
docker-compose logs -f

# View workspace-engine logs
docker-compose logs -f workspace-engine

# View last 100 lines
docker-compose logs --tail=100

# Execute command in container
docker-compose exec workspace-engine sh
docker-compose exec postgres psql -U postgres -d workspace_engine
```

### Cleanup

```bash
# Stop and remove containers
docker-compose down

# Stop, remove containers, and volumes
docker-compose down -v

# Remove all (including images)
docker-compose down -v --rmi all
```

## Image Size Optimization

The workspace-engine image is highly optimized:

- **Multi-stage build**: Separates build and runtime environments
- **Static binary**: Compiled with `CGO_ENABLED=0` (no libc dependency)
- **Scratch base**: Absolutely minimal image (empty filesystem)
- **Final size**: ~8MB (vs 800MB+ with full Go image)

### Build Details

```dockerfile
# Build stage: golang:1.25-alpine (~300MB)
- Compiles Go code
- Downloads dependencies

# Runtime stage: scratch (0MB base)
- Only contains compiled binary (~5-6MB)
- CA certificates copied from builder
- Timezone data copied from builder
- No OS, no shell, no utilities - maximum security
```

## Database Access

### Connect to PostgreSQL

```bash
# Using docker-compose exec
docker-compose exec postgres psql -U postgres -d workspace_engine

# Using local psql client
psql -h localhost -p 5432 -U postgres -d workspace_engine
```

### Database Initialization

The `scripts/init-db.sh` script runs automatically on first startup:
- Creates UUID extension
- Sets up permissions
- Can be customized for schema migrations

## Health Checks

### Workspace Engine
- No internal health check (scratch image has no shell/utilities)
- Check externally: `curl http://localhost:8080/health`
- For production, use external monitoring (load balancer, Kubernetes probes, etc.)

### PostgreSQL
- **Command**: `pg_isready`
- **Interval**: 10 seconds
- **Timeout**: 5 seconds
- **Start period**: 10 seconds
- Health check ensures workspace-engine starts only after database is ready

## Troubleshooting

### Port Already in Use

```bash
# Change port in .env file
APP_PORT=8081
POSTGRES_PORT=5433

# Restart services
docker-compose down && docker-compose up -d
```

### Service Won't Start

```bash
# Check logs
docker-compose logs workspace-engine

# Check if PostgreSQL is ready
docker-compose exec postgres pg_isready -U postgres

# Restart with clean state
docker-compose down -v
docker-compose up -d
```

### Database Connection Issues

```bash
# Verify environment variables
docker-compose exec workspace-engine env | grep POSTGRES

# Check network connectivity
docker-compose exec workspace-engine ping postgres

# Check PostgreSQL is listening
docker-compose exec postgres netstat -tulpn | grep 5432
```

### Rebuild After Code Changes

```bash
# Rebuild workspace-engine image
docker-compose build workspace-engine

# Restart service
docker-compose up -d workspace-engine
```

## Production Considerations

For production deployments:

1. **Security**
   - Change default passwords in `.env`
   - Use secrets management (e.g., Docker secrets, vault)
   - Enable SSL/TLS for PostgreSQL

2. **Performance**
   - Adjust PostgreSQL configuration for production
   - Set appropriate resource limits
   - Use read/write replicas if needed

3. **Monitoring**
   - Add logging aggregation (e.g., ELK, Loki)
   - Set up metrics collection (Prometheus)
   - Configure alerting

4. **Backup**
   - Regular PostgreSQL backups
   - Volume snapshots
   - Disaster recovery plan

## Development Workflow

### Local Development with Live Reload

For development with live reload, mount source code:

```yaml
# Add to docker-compose.override.yml
services:
  workspace-engine:
    volumes:
      - ./workspace-engine:/app
    command: go run cmd/api/main.go
```

### Running Tests

```bash
# Run tests in container
docker-compose exec workspace-engine go test ./...

# Run with coverage
docker-compose exec workspace-engine go test -cover ./...
```

## Environment Variables Reference

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | 8080 | Application HTTP port |
| `SHUTDOWN_TIMEOUT_SECONDS` | 30 | Graceful shutdown timeout |
| `POSTGRES_USER` | postgres | PostgreSQL username |
| `POSTGRES_PASSWORD` | postgres | PostgreSQL password |
| `POSTGRES_DB` | workspace_engine | Database name |
| `POSTGRES_PORT` | 5432 | PostgreSQL port |
| `POSTGRES_DSN_READ` | (auto) | Read database connection string |
| `POSTGRES_DSN_WRITE` | (auto) | Write database connection string |

## Support

For issues or questions:
- Check logs: `docker-compose logs -f`
- Verify configuration: `.env` file
- Review documentation: This file

---

*Tilaxi Platform — Docker Setup Documentation*
