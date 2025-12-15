# Deployment Guide

## Prerequisites

### System Requirements

| Environment | CPU | Memory | Disk |
|-------------|-----|--------|------|
| Development | 2 cores | 4GB | 20GB |
| Production (small) | 4 cores | 8GB | 100GB |
| Production (medium) | 8 cores | 16GB | 500GB |
| Production (large) | 16+ cores | 32GB+ | 1TB+ |

### Software Requirements

- Docker 24.0+
- Docker Compose 2.20+
- Git

### Optional (for Kubernetes)

- kubectl 1.28+
- Helm 3.12+

---

## Quick Start (Development)

### 1. Clone Repository

```bash
git clone https://github.com/your-org/aletheia.git
cd aletheia
```

### 2. Start Services

```bash
# Start all infrastructure services
docker compose -f infra/docker-compose.yml up -d

# Verify services are running
docker compose -f infra/docker-compose.yml ps

# Check logs
docker compose -f infra/docker-compose.yml logs -f
```

### 3. Verify Health

```bash
# Check Sentinel
curl http://localhost:3000/health

# Check Core API
curl http://localhost:8080/api/v1/health

# Check Oracle (Frontend)
curl http://localhost:3001

# Check Redpanda
curl http://localhost:8080/topics

# Check ClickHouse
curl http://localhost:8123/ping
```

### 4. Access Services

| Service | URL | Description |
|---------|-----|-------------|
| Oracle (Dashboard) | http://localhost:3001 | Web UI |
| Core API | http://localhost:8080 | REST API |
| Sentinel | http://localhost:3000 | Log ingestion |
| Redpanda Console | http://localhost:8080 | Kafka UI |
| ClickHouse | http://localhost:8123 | Database (HTTP) |

---

## Docker Compose Configuration

### infra/docker-compose.yml

```yaml
version: '3.8'

services:
  # Message Broker - Redpanda
  redpanda:
    image: redpandadata/redpanda:v23.3.5
    container_name: aletheia-redpanda
    command:
      - redpanda
      - start
      - --smp=1
      - --memory=1G
      - --reserve-memory=0M
      - --overprovisioned
      - --node-id=0
      - --kafka-addr=PLAINTEXT://0.0.0.0:9092
      - --advertise-kafka-addr=PLAINTEXT://redpanda:9092
      - --pandaproxy-addr=PLAINTEXT://0.0.0.0:8082
      - --advertise-pandaproxy-addr=PLAINTEXT://redpanda:8082
    ports:
      - "9092:9092"
      - "8082:8082"
    volumes:
      - redpanda-data:/var/lib/redpanda/data
    healthcheck:
      test: ["CMD", "rpk", "cluster", "health"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - aletheia-network

  # Redpanda Console (Kafka UI)
  redpanda-console:
    image: redpandadata/console:v2.3.8
    container_name: aletheia-redpanda-console
    environment:
      - KAFKA_BROKERS=redpanda:9092
    ports:
      - "8080:8080"
    depends_on:
      redpanda:
        condition: service_healthy
    networks:
      - aletheia-network

  # Database - ClickHouse
  clickhouse:
    image: clickhouse/clickhouse-server:23.12
    container_name: aletheia-clickhouse
    environment:
      - CLICKHOUSE_DB=aletheia
      - CLICKHOUSE_USER=aletheia
      - CLICKHOUSE_PASSWORD=aletheia_secret
      - CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT=1
    ports:
      - "8123:8123"  # HTTP interface
      - "9000:9000"  # Native interface
    volumes:
      - clickhouse-data:/var/lib/clickhouse
      - ./clickhouse/init.sql:/docker-entrypoint-initdb.d/init.sql:ro
      - ./clickhouse/config.xml:/etc/clickhouse-server/config.d/custom.xml:ro
    healthcheck:
      test: ["CMD", "clickhouse-client", "--query", "SELECT 1"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - aletheia-network

  # Collector - Sentinel (Rust)
  sentinel:
    build:
      context: ../apps/sentinel
      dockerfile: Dockerfile
    container_name: aletheia-sentinel
    environment:
      - SENTINEL_PORT=3000
      - KAFKA_BROKERS=redpanda:9092
      - KAFKA_TOPIC=aletheia.logs
      - LOG_LEVEL=info
      - RUST_LOG=info
    ports:
      - "3000:3000"
    depends_on:
      redpanda:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/health"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - aletheia-network

  # Backend - Core (Golang)
  core:
    build:
      context: ../apps/core
      dockerfile: Dockerfile
    container_name: aletheia-core
    environment:
      - CORE_PORT=8080
      - KAFKA_BROKERS=redpanda:9092
      - KAFKA_TOPIC=aletheia.logs
      - KAFKA_GROUP_ID=aletheia-core
      - CLICKHOUSE_HOST=clickhouse
      - CLICKHOUSE_PORT=9000
      - CLICKHOUSE_DATABASE=aletheia
      - CLICKHOUSE_USER=aletheia
      - CLICKHOUSE_PASSWORD=aletheia_secret
      - BATCH_SIZE=1000
      - BATCH_TIMEOUT=5s
      - LOG_LEVEL=info
    ports:
      - "8081:8080"
    depends_on:
      redpanda:
        condition: service_healthy
      clickhouse:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - aletheia-network

  # Frontend - Oracle (Next.js)
  oracle:
    build:
      context: ../apps/oracle
      dockerfile: Dockerfile
    container_name: aletheia-oracle
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8081
      - NEXT_PUBLIC_WS_URL=ws://localhost:8081
    ports:
      - "3001:3000"
    depends_on:
      - core
    networks:
      - aletheia-network

volumes:
  redpanda-data:
  clickhouse-data:

networks:
  aletheia-network:
    driver: bridge
```

---

## Environment Variables

### Sentinel (Rust)

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `SENTINEL_PORT` | `3000` | No | HTTP server port |
| `KAFKA_BROKERS` | `localhost:9092` | Yes | Kafka/Redpanda brokers |
| `KAFKA_TOPIC` | `aletheia.logs` | No | Topic for logs |
| `LOG_LEVEL` | `info` | No | Logging level |
| `RUST_LOG` | `info` | No | Rust logging filter |
| `API_KEY_CACHE_TTL` | `300` | No | API key cache TTL (seconds) |

### Core (Golang)

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `CORE_PORT` | `8080` | No | HTTP server port |
| `KAFKA_BROKERS` | `localhost:9092` | Yes | Kafka/Redpanda brokers |
| `KAFKA_TOPIC` | `aletheia.logs` | No | Topic to consume |
| `KAFKA_GROUP_ID` | `aletheia-core` | No | Consumer group ID |
| `CLICKHOUSE_HOST` | `localhost` | Yes | ClickHouse host |
| `CLICKHOUSE_PORT` | `9000` | No | ClickHouse native port |
| `CLICKHOUSE_DATABASE` | `aletheia` | No | Database name |
| `CLICKHOUSE_USER` | `default` | No | Database user |
| `CLICKHOUSE_PASSWORD` | `` | No | Database password |
| `BATCH_SIZE` | `1000` | No | Batch size for inserts |
| `BATCH_TIMEOUT` | `5s` | No | Batch timeout |
| `LOG_LEVEL` | `info` | No | Logging level |

### Oracle (Next.js)

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | Yes | Core API URL |
| `NEXT_PUBLIC_WS_URL` | `ws://localhost:8080` | Yes | WebSocket URL |

---

## Dockerfiles

### Sentinel Dockerfile

```dockerfile
# apps/sentinel/Dockerfile
FROM rust:1.74-slim as builder

WORKDIR /app

# Install dependencies
RUN apt-get update && apt-get install -y \
    pkg-config \
    libssl-dev \
    && rm -rf /var/lib/apt/lists/*

# Copy manifests
COPY Cargo.toml Cargo.lock ./

# Build dependencies (caching layer)
RUN mkdir src && \
    echo "fn main() {}" > src/main.rs && \
    cargo build --release && \
    rm -rf src

# Copy source code
COPY src ./src

# Build application
RUN cargo build --release

# Runtime stage
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    ca-certificates \
    libssl3 \
    curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/target/release/sentinel /usr/local/bin/

EXPOSE 3000

CMD ["sentinel"]
```

### Core Dockerfile

```dockerfile
# apps/core/Dockerfile
FROM golang:1.21-alpine as builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /core ./cmd/server

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates curl

COPY --from=builder /core /usr/local/bin/

EXPOSE 8080

CMD ["core"]
```

### Oracle Dockerfile

```dockerfile
# apps/oracle/Dockerfile
FROM node:20-alpine as builder

WORKDIR /app

# Install dependencies
COPY package.json pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile

# Copy source
COPY . .

# Build
RUN pnpm build

# Runtime stage
FROM node:20-alpine

WORKDIR /app

RUN corepack enable

COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
COPY --from=builder /app/public ./public

EXPOSE 3000

CMD ["node", "server.js"]
```

---

## Production Deployment

### Resource Recommendations

| Service | CPU | Memory | Replicas | Notes |
|---------|-----|--------|----------|-------|
| Sentinel | 0.5-2 | 256MB-1GB | 2-4 | Scale with traffic |
| Core | 1-2 | 512MB-2GB | 2-3 | Scale with traffic |
| Oracle | 0.5-1 | 256MB-512MB | 2 | Static frontend |
| Redpanda | 2-4 | 2GB-8GB | 3 | Minimum 3 for HA |
| ClickHouse | 4-8 | 8GB-32GB | 1-3 | Scale with data |

### High Availability Setup

```
                     ┌─────────────┐
                     │   Traefik   │
                     │     /LB     │
                     └──────┬──────┘
                            │
            ┌───────────────┼───────────────┐
            ▼               ▼               ▼
     ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
     │  Sentinel   │ │  Sentinel   │ │  Sentinel   │
     │  Instance 1 │ │  Instance 2 │ │  Instance 3 │
     └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
            │               │               │
            └───────────────┼───────────────┘
                            ▼
     ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
     │  Redpanda   │ │  Redpanda   │ │  Redpanda   │
     │    Node 1   │─│    Node 2   │─│    Node 3   │
     └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
            │               │               │
            └───────────────┼───────────────┘
                            ▼
     ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
     │    Core     │ │    Core     │ │    Core     │
     │  Instance 1 │ │  Instance 2 │ │  Instance 3 │
     └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
            │               │               │
            └───────────────┼───────────────┘
                            ▼
     ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
     │ ClickHouse  │ │ ClickHouse  │ │ ClickHouse  │
     │    Shard 1  │─│   Replica   │─│    Shard 2  │
     └─────────────┘ └─────────────┘ └─────────────┘
```

---

## Kubernetes Deployment

### Helm Chart Structure

```
helm/aletheia/
├── Chart.yaml
├── values.yaml
├── templates/
│   ├── _helpers.tpl
│   ├── sentinel/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── hpa.yaml
│   ├── core/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── hpa.yaml
│   ├── oracle/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── ingress.yaml
│   └── configmap.yaml
└── charts/
    ├── redpanda/
    └── clickhouse/
```

### values.yaml

```yaml
# Sentinel Configuration
sentinel:
  replicaCount: 2
  image:
    repository: your-registry/aletheia-sentinel
    tag: latest
  resources:
    requests:
      cpu: 500m
      memory: 256Mi
    limits:
      cpu: 2000m
      memory: 1Gi
  autoscaling:
    enabled: true
    minReplicas: 2
    maxReplicas: 10
    targetCPUUtilization: 70

# Core Configuration
core:
  replicaCount: 2
  image:
    repository: your-registry/aletheia-core
    tag: latest
  resources:
    requests:
      cpu: 500m
      memory: 512Mi
    limits:
      cpu: 2000m
      memory: 2Gi
  autoscaling:
    enabled: true
    minReplicas: 2
    maxReplicas: 8
    targetCPUUtilization: 70

# Oracle Configuration
oracle:
  replicaCount: 2
  image:
    repository: your-registry/aletheia-oracle
    tag: latest
  resources:
    requests:
      cpu: 250m
      memory: 256Mi
    limits:
      cpu: 1000m
      memory: 512Mi

# Ingress Configuration
ingress:
  enabled: true
  className: nginx
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
  hosts:
    - host: aletheia.yourdomain.com
      paths:
        - path: /
          service: oracle
        - path: /api
          service: core
    - host: ingest.aletheia.yourdomain.com
      paths:
        - path: /
          service: sentinel
  tls:
    - secretName: aletheia-tls
      hosts:
        - aletheia.yourdomain.com
        - ingest.aletheia.yourdomain.com

# Redpanda Configuration
redpanda:
  enabled: true
  storage:
    size: 100Gi
  resources:
    requests:
      cpu: 2
      memory: 4Gi

# ClickHouse Configuration
clickhouse:
  enabled: true
  storage:
    size: 500Gi
  resources:
    requests:
      cpu: 4
      memory: 8Gi
```

### Deploy with Helm

```bash
# Add Helm repositories
helm repo add redpanda https://charts.redpanda.com
helm repo add bitnami https://charts.bitnami.com/bitnami

# Install Aletheia
helm install aletheia ./helm/aletheia \
  --namespace aletheia \
  --create-namespace \
  --values values-production.yaml
```

---

## Monitoring

### Health Check Endpoints

| Service | Endpoint | Expected Response |
|---------|----------|-------------------|
| Sentinel | `GET /health` | `{"status": "healthy"}` |
| Core | `GET /health` | `{"status": "healthy"}` |
| Oracle | `GET /` | HTTP 200 |
| Redpanda | `rpk cluster health` | Healthy cluster |
| ClickHouse | `SELECT 1` | Returns 1 |

### Prometheus Metrics

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'aletheia-sentinel'
    static_configs:
      - targets: ['sentinel:3000']
    metrics_path: /metrics

  - job_name: 'aletheia-core'
    static_configs:
      - targets: ['core:8080']
    metrics_path: /metrics
```

### Grafana Dashboard

Import dashboard ID: `TBD` (akan dibuat)

---

## Backup & Recovery

### ClickHouse Backup

```bash
# Install clickhouse-backup
docker exec -it aletheia-clickhouse \
  clickhouse-backup create aletheia_backup_$(date +%Y%m%d)

# List backups
docker exec -it aletheia-clickhouse \
  clickhouse-backup list

# Restore backup
docker exec -it aletheia-clickhouse \
  clickhouse-backup restore aletheia_backup_20240115
```

### Redpanda Backup

```bash
# Export topic data
rpk topic consume aletheia.logs \
  --offset start \
  --format json > backup_logs.json

# Create snapshot
rpk cluster maintenance enable
rpk cluster snapshot
rpk cluster maintenance disable
```

---

## Troubleshooting

### Common Issues

#### Sentinel not connecting to Redpanda

```bash
# Check Redpanda health
docker exec -it aletheia-redpanda rpk cluster health

# Check network connectivity
docker exec -it aletheia-sentinel nc -zv redpanda 9092

# Check logs
docker logs aletheia-sentinel
```

#### Core not receiving messages

```bash
# Check consumer group
docker exec -it aletheia-redpanda \
  rpk group describe aletheia-core

# Check topic
docker exec -it aletheia-redpanda \
  rpk topic consume aletheia.logs --offset end -n 10
```

#### ClickHouse slow queries

```sql
-- Check running queries
SELECT * FROM system.processes;

-- Check query log
SELECT * FROM system.query_log
WHERE type = 'QueryFinish'
ORDER BY event_time DESC
LIMIT 10;

-- Analyze table
OPTIMIZE TABLE aletheia.logs FINAL;
```

### Log Locations

| Service | Log Location |
|---------|--------------|
| Sentinel | stdout (Docker logs) |
| Core | stdout (Docker logs) |
| Oracle | stdout (Docker logs) |
| Redpanda | `/var/lib/redpanda/data` |
| ClickHouse | `/var/log/clickhouse-server/` |

---

## Security Considerations

### Network Security

- Use internal Docker network for service communication
- Expose only necessary ports to host
- Use TLS for production traffic

### Secrets Management

```bash
# Use Docker secrets
docker secret create clickhouse_password ./secrets/clickhouse_password.txt

# Or use environment files
echo "CLICKHOUSE_PASSWORD=secure_password" > .env.production
```

### API Key Security

- Generate strong API keys (32+ characters)
- Hash API keys before storing
- Rotate keys periodically
- Use rate limiting

---

## Performance Tuning

### ClickHouse

```xml
<!-- /etc/clickhouse-server/config.d/performance.xml -->
<clickhouse>
    <max_concurrent_queries>100</max_concurrent_queries>
    <max_memory_usage>10000000000</max_memory_usage>
    <max_threads>8</max_threads>
</clickhouse>
```

### Redpanda

```bash
# Tune for throughput
rpk cluster config set log_segment_size 1073741824
rpk cluster config set log_retention_ms 86400000
```

### Sentinel

```bash
# Increase batch size for high throughput
KAFKA_BATCH_SIZE=100000
KAFKA_LINGER_MS=10
```
