# Aletheia Architecture

> "Unveiling the Truth in your Infrastructure"

## Overview

Aletheia adalah platform Open Source AIOps & Observability yang dirancang untuk performa tinggi dan efisiensi sumber daya. Platform ini dibangun dengan filosofi modern: menggunakan bahasa pemrograman yang tepat untuk setiap komponen, memaksimalkan throughput, dan meminimalkan resource footprint.

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              ALETHEIA PLATFORM                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ┌─────────────┐                                                           │
│   │   App +     │                                                           │
│   │  SDK-Node   │──┐                                                        │
│   └─────────────┘  │                                                        │
│                    │    ┌─────────────┐     ┌─────────────┐                │
│   ┌─────────────┐  │    │             │     │             │                │
│   │   App +     │──┼───▶│  SENTINEL   │────▶│  REDPANDA   │                │
│   │   SDK-Go    │  │    │   (Rust)    │     │   (Kafka)   │                │
│   └─────────────┘  │    │             │     │             │                │
│                    │    │  Port:3000  │     │  Port:9092  │                │
│   ┌─────────────┐  │    └─────────────┘     └──────┬──────┘                │
│   │   App +     │──┘           │                   │                        │
│   │  SDK-xxx    │              │ Health            │                        │
│   └─────────────┘              │ Check             ▼                        │
│                                │           ┌─────────────┐                  │
│                                │           │             │                  │
│                                │           │    CORE     │                  │
│                                │           │  (Golang)   │                  │
│                                │           │             │                  │
│                                │           │  Port:8080  │                  │
│                                │           └──────┬──────┘                  │
│                                │                  │                         │
│                                │                  │ Bulk Insert             │
│                                │                  ▼                         │
│   ┌─────────────┐              │           ┌─────────────┐                  │
│   │             │              │           │             │                  │
│   │   ORACLE    │◀─────────────┼───────────│ CLICKHOUSE  │                  │
│   │  (Next.js)  │   REST API   │           │     DB      │                  │
│   │             │              │           │             │                  │
│   │  Port:3001  │              │           │ Port:8123   │                  │
│   └─────────────┘              │           │ Port:9000   │                  │
│         │                      │           └─────────────┘                  │
│         │ WebSocket            │                                            │
│         └──────────────────────┘                                            │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Data Flow

### Ingestion Flow

```
1. Application sends log via SDK
   └─▶ HTTP POST to Sentinel /ingest endpoint

2. Sentinel validates request
   ├─▶ Check X-API-Key header
   ├─▶ Validate JSON payload
   └─▶ Enrich with metadata (timestamp, trace_id if missing)

3. Sentinel produces to Redpanda
   └─▶ Topic: aletheia.logs

4. Core consumes from Redpanda
   ├─▶ Batch consumption (1000 records or 5s timeout)
   └─▶ Schema validation & transformation

5. Core inserts to ClickHouse
   └─▶ Bulk insert for optimal performance
```

### Query Flow

```
1. Oracle (Frontend) makes API request
   └─▶ GET /api/v1/logs with filters

2. Core processes request
   ├─▶ Validate authentication
   ├─▶ Build ClickHouse query
   └─▶ Execute with pagination

3. ClickHouse returns results
   └─▶ Optimized columnar read

4. Core formats response
   └─▶ JSON with metadata

5. Oracle renders data
   └─▶ Table, charts, or live stream
```

## Component Details

### The Sentinel (Rust Collector)

**Purpose:** High-performance log collection gateway

**Technology:** Rust with Axum + Tokio

**Why Rust?**
- Zero garbage collection pauses
- Predictable low latency
- Memory safety without runtime overhead
- Excellent async I/O with Tokio

**Responsibilities:**
- Receive logs via HTTP POST
- Validate API keys
- Enrich log data with metadata
- Produce messages to Redpanda
- Health check endpoint

**Key Features:**
- Stateless design for horizontal scaling
- In-memory API key cache
- Batch buffering to Kafka
- Graceful shutdown handling

**Directory Structure:**
```
apps/sentinel/
├── Cargo.toml
├── Dockerfile
└── src/
    ├── main.rs           # Entry point
    ├── config.rs         # Configuration
    ├── server.rs         # HTTP server setup
    ├── routes/
    │   ├── mod.rs
    │   ├── ingest.rs     # POST /ingest
    │   └── health.rs     # GET /health
    ├── middleware/
    │   ├── mod.rs
    │   └── auth.rs       # API key validation
    ├── producer.rs       # Kafka producer
    └── models.rs         # Data structures
```

### The Core (Golang Backend)

**Purpose:** Processing engine, API server, and data orchestrator

**Technology:** Golang with Fiber framework

**Why Golang?**
- Excellent concurrency with goroutines
- Strong standard library
- Fast compilation and deployment
- Great ecosystem for backend services

**Responsibilities:**
- Consume logs from Redpanda
- Batch insert to ClickHouse
- REST API for queries
- WebSocket for live tail
- Metrics aggregation
- Project management

**Key Features:**
- Batch processing for efficiency
- Connection pooling
- Query optimization
- Real-time streaming

**Directory Structure:**
```
apps/core/
├── go.mod
├── go.sum
├── Dockerfile
├── cmd/
│   └── server/
│       └── main.go       # Entry point
├── internal/
│   ├── config/
│   │   └── config.go     # Configuration
│   ├── api/
│   │   ├── router.go     # Route definitions
│   │   ├── handlers/
│   │   │   ├── logs.go
│   │   │   ├── projects.go
│   │   │   ├── metrics.go
│   │   │   └── websocket.go
│   │   └── middleware/
│   │       ├── auth.go
│   │       ├── cors.go
│   │       └── logger.go
│   ├── consumer/
│   │   └── consumer.go   # Kafka consumer
│   ├── ingester/
│   │   └── ingester.go   # ClickHouse writer
│   ├── models/
│   │   ├── log.go
│   │   ├── project.go
│   │   └── query.go
│   └── repository/
│       ├── logs.go
│       └── projects.go
└── pkg/
    └── logger/
        └── logger.go     # Zap logger setup
```

### The Oracle (Next.js Frontend)

**Purpose:** Visualization dashboard and user interface

**Technology:** Next.js with TypeScript

**Why Next.js?**
- Server-side rendering for SEO
- React ecosystem
- Built-in routing
- Excellent developer experience

**Responsibilities:**
- Dashboard visualization
- Log exploration interface
- Live tail streaming
- Project settings management
- Alert configuration (Phase 3)

**Key Features:**
- Responsive design
- Dark/Light mode
- Real-time updates via WebSocket
- Powerful filtering

**Directory Structure:**
```
apps/oracle/
├── package.json
├── next.config.js
├── tailwind.config.js
├── tsconfig.json
├── Dockerfile
└── src/
    ├── app/
    │   ├── layout.tsx
    │   ├── page.tsx          # Dashboard
    │   ├── logs/
    │   │   └── page.tsx      # Log explorer
    │   ├── live/
    │   │   └── page.tsx      # Live tail
    │   ├── alerts/
    │   │   └── page.tsx      # Alerts (Phase 3)
    │   └── settings/
    │       └── page.tsx      # Settings
    ├── components/
    │   ├── ui/               # shadcn/ui components
    │   ├── layout/
    │   │   ├── sidebar.tsx
    │   │   └── header.tsx
    │   ├── dashboard/
    │   │   ├── metric-card.tsx
    │   │   └── charts/
    │   └── logs/
    │       ├── log-table.tsx
    │       ├── log-row.tsx
    │       └── filters.tsx
    ├── lib/
    │   ├── api.ts            # API client
    │   ├── utils.ts
    │   └── websocket.ts
    ├── hooks/
    │   ├── use-logs.ts
    │   └── use-metrics.ts
    └── stores/
        └── app-store.ts      # Zustand store
```

### Infrastructure Components

#### Redpanda (Message Broker)

**Purpose:** Buffer and decouple log ingestion from processing

**Why Redpanda?**
- Kafka API compatible
- No Zookeeper dependency
- Lower resource usage
- Simpler operations

**Configuration:**
- Single node for development
- 3 nodes for production
- Topic: `aletheia.logs`
- Retention: 24 hours (configurable)

#### ClickHouse (Database)

**Purpose:** Store and query log data at scale

**Why ClickHouse?**
- Columnar storage for analytics
- Extreme compression (10-20x)
- Fast aggregation queries
- Built-in data lifecycle (TTL)

**Configuration:**
- Partitioned by day
- 30-day TTL (configurable)
- Optimized for time-series queries

## Technology Decisions

### Why This Stack?

| Component | Technology | Alternative Considered | Decision Rationale |
|-----------|------------|----------------------|-------------------|
| Collector | Rust | Go, Node.js | Lowest latency, zero GC |
| Backend | Golang | Rust, Java | Best balance of performance & productivity |
| Frontend | Next.js | SvelteKit, Vue | Mature ecosystem, team familiarity |
| Message Broker | Redpanda | Kafka, NATS | Kafka-compatible, simpler ops |
| Database | ClickHouse | TimescaleDB, Elasticsearch | Best for log analytics at scale |

### Performance Characteristics

**Sentinel (Rust)**
- Target: 100k+ logs/second per instance
- Memory: ~50-100MB under load
- Latency: <1ms p99

**Core (Golang)**
- Target: 50k+ logs/second ingestion
- Memory: ~200-500MB
- API Latency: <50ms p95

**ClickHouse**
- Query: Millions of rows in seconds
- Compression: 10-20x
- Storage: ~1TB per billion logs

## Scaling Strategy

### Horizontal Scaling

```
                    ┌─────────────┐
                    │    Load     │
                    │  Balancer   │
                    └──────┬──────┘
                           │
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
    ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
    │  Sentinel   │ │  Sentinel   │ │  Sentinel   │
    │  Instance 1 │ │  Instance 2 │ │  Instance N │
    └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
           │               │               │
           └───────────────┼───────────────┘
                           ▼
                    ┌─────────────┐
                    │  Redpanda   │
                    │   Cluster   │
                    └──────┬──────┘
                           │
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
    ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
    │    Core     │ │    Core     │ │    Core     │
    │  Instance 1 │ │  Instance 2 │ │  Instance N │
    └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
           │               │               │
           └───────────────┼───────────────┘
                           ▼
                    ┌─────────────┐
                    │ ClickHouse  │
                    │   Cluster   │
                    └─────────────┘
```

### Scaling Guidelines

| Load | Sentinel | Core | Redpanda | ClickHouse |
|------|----------|------|----------|------------|
| 10k logs/s | 1 | 1 | 1 node | 1 node |
| 100k logs/s | 2-4 | 2-3 | 3 nodes | 1 node |
| 1M logs/s | 10+ | 5-10 | 3 nodes | 3+ nodes |

## Security Architecture

### Authentication Flow

```
┌──────────┐     ┌──────────┐     ┌──────────┐
│   SDK    │────▶│ Sentinel │────▶│   Core   │
└──────────┘     └──────────┘     └──────────┘
     │                │                │
     │ X-API-Key      │ Validate       │ API Key
     │                │ API Key        │ from DB
     ▼                ▼                ▼
┌─────────────────────────────────────────────┐
│         Project-based Authentication         │
│  - Each project has unique API key          │
│  - Keys stored in ClickHouse                │
│  - Cached in Sentinel for performance       │
└─────────────────────────────────────────────┘
```

### Data Security

- API keys hashed before storage
- HTTPS required in production
- No PII logging by default
- Environment-based configuration

## Deployment Architecture

### Development (Docker Compose)

```yaml
services:
  sentinel:
    build: ./apps/sentinel
    ports: ["3000:3000"]

  core:
    build: ./apps/core
    ports: ["8080:8080"]

  oracle:
    build: ./apps/oracle
    ports: ["3001:3000"]

  redpanda:
    image: redpandadata/redpanda
    ports: ["9092:9092"]

  clickhouse:
    image: clickhouse/clickhouse-server
    ports: ["8123:8123", "9000:9000"]
```

### Production (Kubernetes)

- Helm charts for each component
- Horizontal Pod Autoscaler
- PersistentVolumeClaims for data
- Ingress for external access
- Service mesh optional

## Future Considerations

### Phase 2: SDK & Tracing
- Distributed tracing support
- OpenTelemetry compatibility
- Additional SDK languages

### Phase 3: AIOps
- Anomaly detection engine
- Alert management system
- ML-based pattern recognition

### Phase 4: Enterprise
- Multi-tenancy
- RBAC
- Audit logging
- SSO integration
