# Aletheia

> "Unveiling the Truth in your Infrastructure"

**Aletheia** adalah platform Open Source AIOps & Observability yang dirancang untuk performa tinggi dan efisiensi sumber daya. Dibangun di atas teknologi modern (Rust, Golang, ClickHouse), Aletheia bertujuan menggantikan solusi tradisional yang berat dan memberikan alternatif self-hosted untuk solusi SaaS mahal.

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://go.dev/)
[![Rust Version](https://img.shields.io/badge/rust-1.74+-B7410E.svg)](https://www.rust-lang.org/)
[![Node Version](https://img.shields.io/badge/node-20+-339933.svg)](https://nodejs.org/)

## Overview

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   App +     │────▶│  Sentinel   │────▶│  Redpanda   │────▶│    Core     │
│    SDK      │     │   (Rust)    │     │   (Kafka)   │     │  (Golang)   │
└─────────────┘     └─────────────┘     └─────────────┘     └──────┬──────┘
                                                                   │
                    ┌─────────────┐                                │
                    │   Oracle    │◀───────────────────────────────┤
                    │  (Next.js)  │                                │
                    └─────────────┘     ┌─────────────┐            │
                                        │ ClickHouse  │◀───────────┘
                                        │     DB      │
                                        └─────────────┘
```

## Features

- **High-Performance Ingestion**: Rust-based collector (Sentinel) dengan throughput 100k+ logs/second
- **Efficient Storage**: ClickHouse columnar database dengan kompresi 10-20x
- **Real-time Streaming**: WebSocket-based live tail untuk monitoring real-time
- **Powerful Search**: Full-text search dan filtering dengan response time < 50ms
- **Modern Dashboard**: Next.js dashboard dengan dark mode dan responsive design
- **Multi-language SDKs**: Node.js dan Golang SDK dengan auto-batching
- **AIOps Intelligence** (Phase 3): Anomaly detection dan alerting system

## Tech Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| Collector | Rust (Axum + Tokio) | High-performance log ingestion |
| Backend | Golang (Fiber) | API server & data processing |
| Frontend | Next.js + TypeScript | Dashboard & visualization |
| Message Broker | Redpanda | Kafka-compatible message queue |
| Database | ClickHouse | Columnar OLAP database |

## Quick Start

### Prerequisites

- Docker 24.0+
- Docker Compose 2.20+
- Git

### Installation

```bash
# Clone repository
git clone https://github.com/your-org/aletheia.git
cd aletheia

# Start all services
docker compose -f infra/docker-compose.yml up -d

# Verify services
docker compose -f infra/docker-compose.yml ps
```

### Access Services

| Service | URL | Description |
|---------|-----|-------------|
| Dashboard | http://localhost:3001 | Web UI (Oracle) |
| API | http://localhost:8081 | REST API (Core) |
| Ingest | http://localhost:3000 | Log ingestion (Sentinel) |
| Redpanda Console | http://localhost:8080 | Kafka UI |
| ClickHouse HTTP | http://localhost:8123 | Database HTTP interface |

### Send Your First Log

```bash
# Using default test API key
curl -X POST http://localhost:3000/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ak_test_key" \
  -d '{
    "level": "INFO",
    "body": "Hello from Aletheia!",
    "service_name": "test-service"
  }'

# With trace context (distributed tracing)
curl -X POST http://localhost:3000/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ak_test_key" \
  -d '{
    "level": "INFO",
    "body": "Order created successfully",
    "service_name": "order-service",
    "trace_id": "0af7651916cd43dd8448eb211c80319c",
    "span_id": "b7ad6b7169203331",
    "attributes": {
      "order_id": "ORD-123",
      "user_id": "USR-456"
    }
  }'
```

## Project Structure

```
aletheia/
├── apps/
│   ├── sentinel/          # Rust Collector
│   ├── core/              # Golang Backend
│   └── oracle/            # Next.js Dashboard
├── packages/
│   ├── sdk-node/          # Node.js SDK
│   └── sdk-go/            # Golang SDK
├── infra/
│   ├── docker-compose.yml
│   └── clickhouse/
├── docs/
│   ├── architecture.md
│   ├── api-spec.md
│   ├── database-schema.md
│   ├── frontend-design.md
│   ├── deployment.md
│   └── sdk-guide.md
├── turbo.json
├── package.json
├── Makefile
└── README.md
```

## Documentation

- [Architecture](docs/architecture.md) - System design & component details
- [API Specification](docs/api-spec.md) - REST API documentation
- [Database Schema](docs/database-schema.md) - ClickHouse schema & queries
- [Frontend Design](docs/frontend-design.md) - UI/UX design system
- [Deployment Guide](docs/deployment.md) - Docker & Kubernetes deployment
- [SDK Guide](docs/sdk-guide.md) - SDK usage & integration

## SDK Usage

### Node.js

```typescript
import { Aletheia } from '@aletheia/sdk-node';

const logger = new Aletheia({
  endpoint: 'http://localhost:3000',
  apiKey: 'ak_your_api_key',
  serviceName: 'my-service',
});

logger.info('User logged in', { userId: 'USR-123' });
logger.error('Payment failed', { error: 'Insufficient funds' });
```

### Golang

```go
import "github.com/aletheia/sdk-go"

logger := aletheia.NewLogger(aletheia.Config{
    Endpoint:    "http://localhost:3000",
    APIKey:      "ak_your_api_key",
    ServiceName: "my-service",
})

logger.Info("Order created", aletheia.Fields{
    "orderId": "ORD-456",
})
```

## Development

### Prerequisites

- Node.js 20+
- Go 1.21+
- Rust 1.74+
- pnpm 9+
- Docker 24.0+

### Setup Development Environment

```bash
# Install Node.js dependencies
pnpm install

# Install development tools (optional)
make setup-tools

# Start infrastructure (Redpanda, ClickHouse)
make infra-up

# Start all services in development mode (3 terminals)
# Terminal 1: Sentinel (Rust)
cd apps/sentinel && cargo run

# Terminal 2: Core (Golang)
cd apps/core && go run ./cmd/server

# Terminal 3: Oracle (Next.js)
cd apps/oracle && pnpm dev
```

### Using Makefile

```bash
# Show all available commands
make help

# Start infrastructure only
make infra-up

# Build all components
make build

# Run all tests
make test

# Lint all code
make lint

# Format all code
make fmt

# Send test log
make logs-send

# Open ClickHouse shell
make db-shell

# View Kafka topics
make kafka-topics

# Stop all infrastructure
make infra-down
```

### Build

```bash
# Build all (using Makefile)
make build

# Build specific components
make sentinel-build  # Rust
make core-build      # Golang
make oracle-build    # Next.js

# Or using Turborepo
pnpm build
pnpm --filter oracle build
```

### Test

```bash
# Run all tests
make test

# Run specific tests
make sentinel-test
make core-test
make oracle-test
```

## Roadmap

### Phase 1: MVP ✅
- [x] Project documentation
- [x] Monorepo setup (Turborepo)
- [x] Infrastructure (Docker Compose + ClickHouse + Redpanda)
- [x] Sentinel (Rust Collector with Axum + rdkafka)
- [x] Core (Golang Backend with Fiber + ClickHouse)
- [x] Oracle (Next.js Dashboard with TailwindCSS)

### Phase 2: SDK & Usability (Next)
- [ ] Node.js SDK with auto-instrumentation
- [ ] Golang SDK with context propagation
- [ ] W3C Trace Context (OpenTelemetry compatible)
- [ ] Database instrumentation (PostgreSQL, Redis, MongoDB)
- [ ] Advanced error tracking (Sentry-like)

### Phase 3: AIOps Intelligence
- [ ] Anomaly detection
- [ ] Alerting system (Slack, Discord, Webhook)
- [ ] Alert dashboard

## Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

### Development Guidelines

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Philosophy

> **Aletheia** (Greek: ἀλήθεια) means "truth" or "disclosure" - the state of not being hidden.
>
> Our mission is to unveil the truth hidden in your infrastructure logs, helping you understand what's really happening in your systems.

## Support

- **Issues**: [GitHub Issues](https://github.com/your-org/aletheia/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/aletheia/discussions)
- **Documentation**: [docs/](docs/)

---

Built with passion by the Aletheia Team
