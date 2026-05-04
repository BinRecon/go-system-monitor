# Go System Monitor

A production-ready distributed system monitoring solution written in Go with advanced monitoring capabilities.

## Features

### 🖥️ Agent Service
- **Advanced Monitoring Metrics:**
  - CPU Usage
  - Memory Usage (RAM)
  - Disk Usage
  - Network I/O (bytes in/out)
  - Process Count
  - System Load Average
- Retry logic with exponential backoff
- Graceful shutdown handling
- Comprehensive error handling
- Configuration validation

### 📡 API Service
- RESTful API for metrics collection
- PostgreSQL persistence with optimized indexes
- Redis queue integration
- Health check endpoint
- Metrics retrieval by server ID
- Automatic database schema creation
- Request logging and monitoring
- Graceful shutdown

### 🚨 Worker Service
- Real-time alert processing via Redis Pub/Sub
- Intelligent threshold-based alerting:
  - CPU > 80%
  - Memory > 85%
  - Disk > 90%
  - Load Average > 4.0
- Telegram integration for instant notifications
- Error resilience with proper logging
- Graceful shutdown handling

## Architecture

```
┌──────────────┐     ┌─────────────┐     ┌──────────────┐
│   Agents     │────▶│   API       │────▶│ PostgreSQL   │
│  (Multiple)  │     │  :8080      │     │  Database    │
└──────────────┘     └─────────────┘     └──────────────┘
                            │
                            ▼
                    ┌─────────────────┐
                    │  Redis Queue    │
                    │  (Pub/Sub)      │
                    └─────────────────┘
                            │
                            ▼
                    ┌──────────────────┐
                    │  Worker Service  │
                    │  (Alert Handler) │
                    └──────────────────┘
                            │
                            ▼
                    ┌──────────────────┐
                    │  Telegram Bot    │
                    │  (Notifications) │
                    └──────────────────┘
```

## Prerequisites

- Go 1.22+
- Docker & Docker Compose
- PostgreSQL 13+
- Redis 6+
- Telegram Bot Token (for alerts)

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/shuvo-halder/go-system-monitor.git
cd go-system-monitor
```

### 2. Start services with Docker Compose

```bash
docker-compose up -d
```

This will start:
- PostgreSQL (port 5432)
- Redis (port 6379)
- API Service (port 8080)
- Agent Service
- Worker Service

### 3. Environment Variables

Create a `.env` file or configure these variables:

```bash
# Database
DB_URL=postgres://postgres:password@localhost:5432/monitoring

# Redis
REDIS_ADDR=localhost:6379

# Agent
SERVER_ID=server-1
API_URL=http://api:8080

# Telegram (optional, for alerts)
TELEGRAM_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here
```

## API Endpoints

### POST /metrics
Submit system metrics

```bash
curl -X POST http://localhost:8080/metrics \
  -H "Content-Type: application/json" \
  -d '{
    "server_id": "server-1",
    "timestamp": "2026-05-04T10:30:00Z",
    "cpu": 45.2,
    "memory": 62.8,
    "disk": 72.1,
    "network_in": 1024000,
    "network_out": 512000,
    "processes": 156,
    "load_avg": 2.5
  }'
```

### GET /metrics?server_id=server-1&limit=100
Retrieve metrics for a specific server

```bash
curl http://localhost:8080/metrics?server_id=server-1&limit=50
```

### GET /health
Health check endpoint

```bash
curl http://localhost:8080/health
```

## Local Development

### Build Agent

```bash
cd agent
go build -o agent .
```

### Build API

```bash
cd api
go build -o api .
```

### Build Worker

```bash
cd worker
go build -o worker .
```

### Run with environment variables

```bash
# Agent
export SERVER_ID=my-server
export API_URL=http://localhost:8080
cd agent && ./agent

# API (in separate terminal)
export DB_URL=postgres://postgres:password@localhost:5432/monitoring
export REDIS_ADDR=localhost:6379
cd api && ./api

# Worker (in separate terminal)
export DB_URL=postgres://postgres:password@localhost:5432/monitoring
export REDIS_ADDR=localhost:6379
export TELEGRAM_TOKEN=your_bot_token
export TELEGRAM_CHAT_ID=your_chat_id
cd worker && ./worker
```

## Database Schema

The metrics table is automatically created with:

```sql
CREATE TABLE metrics (
    id SERIAL PRIMARY KEY,
    server_id VARCHAR(255) NOT NULL,
    cpu FLOAT8,
    memory FLOAT8,
    disk FLOAT8,
    network_in BIGINT,
    network_out BIGINT,
    processes INT,
    load_avg FLOAT8,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_server_id_created_at ON metrics(server_id, created_at DESC);
```

## Error Handling

All services include:
- Comprehensive error logging
- Graceful degradation
- Retry logic with exponential backoff
- Signal handling for clean shutdown
- Environment variable validation
- Connection health checks

## Monitoring Thresholds

The worker service triggers alerts when:
- **CPU Usage** > 80%
- **Memory Usage** > 85%
- **Disk Usage** > 90%
- **Load Average** > 4.0

Thresholds can be modified in `worker/main.go`

## Docker Compose Configuration

The included `docker-compose.yml` provides:
- PostgreSQL with persistent volume
- Redis with persistent volume
- API service
- Agent service
- Worker service

## Performance Considerations

- **Metric Collection Interval**: 10 seconds (configurable in agent)
- **Database**: Optimized indexes for fast queries
- **Redis**: Used for real-time pub/sub messaging
- **Retention**: Configure with PostgreSQL retention policies

## Troubleshooting

### Connection errors
```bash
# Test PostgreSQL connection
psql -h localhost -U postgres -d monitoring

# Test Redis connection
redis-cli ping
```

### Agent not sending metrics
- Check `SERVER_ID` and `API_URL` environment variables
- Verify API service is running: `curl http://localhost:8080/health`
- Check logs: `docker-compose logs agent`

### Alerts not sending
- Verify Telegram credentials are set
- Check worker logs: `docker-compose logs worker`
- Ensure Redis is connected: `docker-compose logs worker`

## License

MIT

## Contributing

Contributions welcome! Please submit pull requests to the repository.
