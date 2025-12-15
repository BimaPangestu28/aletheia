# API Specification

## Overview

Aletheia menyediakan dua set API:
1. **Ingest API** (Sentinel) - Untuk mengirim log dari aplikasi
2. **Query API** (Core) - Untuk mengakses dan menganalisis log

## Base URLs

| Service | Development | Production |
|---------|-------------|------------|
| Sentinel (Ingest) | `http://localhost:3000` | `https://ingest.aletheia.io` |
| Core (Query) | `http://localhost:8080` | `https://api.aletheia.io` |

## Authentication

Semua API request memerlukan authentication menggunakan API Key.

### Header

```http
X-API-Key: ak_your_api_key_here
```

### Error Response (401 Unauthorized)

```json
{
  "error": {
    "code": "INVALID_API_KEY",
    "message": "The provided API key is invalid or missing"
  }
}
```

---

# Ingest API (Sentinel)

## POST /ingest

Mengirim log entries ke Aletheia.

### Request

```http
POST /ingest HTTP/1.1
Host: localhost:3000
Content-Type: application/json
X-API-Key: ak_your_api_key_here
```

### Request Body

**Single Log Entry:**

```json
{
  "timestamp": "2024-01-15T10:30:00.123Z",
  "level": "ERROR",
  "body": "Payment failed: insufficient funds",
  "service_name": "payment-service",
  "trace_id": "550e8400-e29b-41d4-a716-446655440000",
  "attributes": {
    "order_id": "ORD-123",
    "user_id": "USR-456",
    "amount": "100.00"
  },
  "host": "server-01",
  "environment": "production"
}
```

**Batch Log Entries:**

```json
{
  "logs": [
    {
      "timestamp": "2024-01-15T10:30:00.123Z",
      "level": "INFO",
      "body": "Request received",
      "service_name": "api-gateway"
    },
    {
      "timestamp": "2024-01-15T10:30:00.456Z",
      "level": "ERROR",
      "body": "Database connection failed",
      "service_name": "user-service"
    }
  ]
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `timestamp` | string (ISO 8601) | No | Log timestamp. Defaults to current time if not provided |
| `level` | string | Yes | Log level: `DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL` |
| `body` | string | Yes | Log message content |
| `service_name` | string | Yes | Name of the service sending the log |
| `trace_id` | string | No | Correlation ID for distributed tracing. Auto-generated if not provided |
| `attributes` | object | No | Additional metadata as key-value pairs |
| `host` | string | No | Hostname or container name |
| `environment` | string | No | Environment name (development, staging, production) |

### Response (200 OK)

```json
{
  "success": true,
  "message": "Log(s) accepted",
  "trace_id": "550e8400-e29b-41d4-a716-446655440000",
  "count": 1
}
```

### Response (Batch)

```json
{
  "success": true,
  "message": "Logs accepted",
  "count": 2,
  "failed": 0
}
```

### Error Responses

**400 Bad Request:**

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid log format",
    "details": [
      {
        "field": "level",
        "message": "Invalid log level. Must be one of: DEBUG, INFO, WARN, ERROR, FATAL"
      }
    ]
  }
}
```

**429 Too Many Requests:**

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Rate limit exceeded. Please retry after 60 seconds",
    "retry_after": 60
  }
}
```

---

## GET /health

Health check endpoint untuk Sentinel.

### Request

```http
GET /health HTTP/1.1
Host: localhost:3000
```

### Response (200 OK)

```json
{
  "status": "healthy",
  "version": "1.0.0",
  "uptime_seconds": 3600,
  "kafka_connected": true
}
```

### Response (503 Service Unavailable)

```json
{
  "status": "unhealthy",
  "version": "1.0.0",
  "uptime_seconds": 3600,
  "kafka_connected": false,
  "error": "Cannot connect to Kafka broker"
}
```

---

# Query API (Core)

Base path: `/api/v1`

## Logs Endpoints

### GET /api/v1/logs

Query logs with filters and pagination.

### Request

```http
GET /api/v1/logs?service_name=payment-service&level=ERROR&from=2024-01-15T00:00:00Z&to=2024-01-15T23:59:59Z&limit=100&offset=0 HTTP/1.1
Host: localhost:8080
X-API-Key: ak_your_api_key_here
```

### Query Parameters

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `service_name` | string | No | - | Filter by service name |
| `level` | string | No | - | Filter by level (comma-separated for multiple) |
| `trace_id` | string | No | - | Filter by trace ID |
| `host` | string | No | - | Filter by host |
| `environment` | string | No | - | Filter by environment |
| `search` | string | No | - | Full-text search in log body |
| `from` | datetime | No | 1 hour ago | Start time (ISO 8601) |
| `to` | datetime | No | now | End time (ISO 8601) |
| `limit` | integer | No | 100 | Results per page (max: 1000) |
| `offset` | integer | No | 0 | Pagination offset |
| `order` | string | No | desc | Sort order: `asc` or `desc` |

### Response (200 OK)

```json
{
  "data": [
    {
      "timestamp": "2024-01-15T10:30:00.123Z",
      "trace_id": "550e8400-e29b-41d4-a716-446655440000",
      "service_name": "payment-service",
      "level": "ERROR",
      "body": "Payment failed: insufficient funds",
      "attributes": {
        "order_id": "ORD-123",
        "user_id": "USR-456"
      },
      "host": "server-01",
      "environment": "production"
    },
    {
      "timestamp": "2024-01-15T10:29:55.456Z",
      "trace_id": "660f9500-f30c-52e5-b827-557766551111",
      "service_name": "payment-service",
      "level": "ERROR",
      "body": "Payment gateway timeout",
      "attributes": {
        "gateway": "stripe"
      },
      "host": "server-02",
      "environment": "production"
    }
  ],
  "meta": {
    "total": 1523,
    "limit": 100,
    "offset": 0,
    "has_more": true
  }
}
```

---

### GET /api/v1/logs/:id

Get single log entry by ID.

### Request

```http
GET /api/v1/logs/550e8400-e29b-41d4-a716-446655440000 HTTP/1.1
Host: localhost:8080
X-API-Key: ak_your_api_key_here
```

### Response (200 OK)

```json
{
  "data": {
    "timestamp": "2024-01-15T10:30:00.123Z",
    "trace_id": "550e8400-e29b-41d4-a716-446655440000",
    "service_name": "payment-service",
    "level": "ERROR",
    "body": "Payment failed: insufficient funds",
    "attributes": {
      "order_id": "ORD-123",
      "user_id": "USR-456"
    },
    "host": "server-01",
    "environment": "production"
  }
}
```

---

### GET /api/v1/logs/stream

WebSocket endpoint untuk live tail.

### Connection

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/logs/stream');

ws.onopen = () => {
  // Send authentication and filters
  ws.send(JSON.stringify({
    type: 'subscribe',
    api_key: 'ak_your_api_key_here',
    filters: {
      service_name: 'payment-service',
      level: ['ERROR', 'WARN']
    }
  }));
};

ws.onmessage = (event) => {
  const log = JSON.parse(event.data);
  console.log(log);
};
```

### Message Types

**Subscribe:**

```json
{
  "type": "subscribe",
  "api_key": "ak_your_api_key_here",
  "filters": {
    "service_name": "payment-service",
    "level": ["ERROR", "WARN"],
    "environment": "production"
  }
}
```

**Log Entry:**

```json
{
  "type": "log",
  "data": {
    "timestamp": "2024-01-15T10:30:00.123Z",
    "service_name": "payment-service",
    "level": "ERROR",
    "body": "Payment failed"
  }
}
```

**Heartbeat:**

```json
{
  "type": "heartbeat",
  "timestamp": "2024-01-15T10:30:00.123Z"
}
```

**Error:**

```json
{
  "type": "error",
  "code": "INVALID_FILTERS",
  "message": "Invalid filter parameters"
}
```

---

## Metrics Endpoints

### GET /api/v1/metrics

Get aggregated metrics for dashboard.

### Request

```http
GET /api/v1/metrics?from=2024-01-15T00:00:00Z&to=2024-01-15T23:59:59Z&interval=1h HTTP/1.1
Host: localhost:8080
X-API-Key: ak_your_api_key_here
```

### Query Parameters

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `from` | datetime | Yes | - | Start time (ISO 8601) |
| `to` | datetime | Yes | - | End time (ISO 8601) |
| `interval` | string | No | auto | Aggregation interval: `1m`, `5m`, `15m`, `1h`, `1d` |
| `service_name` | string | No | - | Filter by service |

### Response (200 OK)

```json
{
  "data": {
    "summary": {
      "total_logs": 152340,
      "error_rate": 0.023,
      "unique_services": 12,
      "unique_hosts": 8
    },
    "by_level": {
      "DEBUG": 5000,
      "INFO": 120000,
      "WARN": 25000,
      "ERROR": 2300,
      "FATAL": 40
    },
    "by_service": [
      {
        "service_name": "api-gateway",
        "count": 50000,
        "error_count": 500
      },
      {
        "service_name": "payment-service",
        "count": 30000,
        "error_count": 800
      }
    ],
    "timeseries": [
      {
        "timestamp": "2024-01-15T00:00:00Z",
        "total": 6000,
        "errors": 120,
        "error_rate": 0.02
      },
      {
        "timestamp": "2024-01-15T01:00:00Z",
        "total": 5500,
        "errors": 150,
        "error_rate": 0.027
      }
    ]
  }
}
```

---

### GET /api/v1/metrics/services

Get list of services with their metrics.

### Response (200 OK)

```json
{
  "data": [
    {
      "service_name": "api-gateway",
      "last_seen": "2024-01-15T10:30:00Z",
      "log_count_24h": 50000,
      "error_rate_24h": 0.01,
      "status": "healthy"
    },
    {
      "service_name": "payment-service",
      "last_seen": "2024-01-15T10:29:00Z",
      "log_count_24h": 30000,
      "error_rate_24h": 0.027,
      "status": "warning"
    }
  ]
}
```

---

## Projects Endpoints

### GET /api/v1/projects

List all projects.

### Response (200 OK)

```json
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "E-Commerce Platform",
      "description": "Production logging",
      "api_key_prefix": "ak_xK9m2...",
      "retention_days": 30,
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

### POST /api/v1/projects

Create a new project.

### Request

```http
POST /api/v1/projects HTTP/1.1
Host: localhost:8080
Content-Type: application/json
X-API-Key: ak_admin_key_here
```

```json
{
  "name": "My New Project",
  "description": "Project description",
  "retention_days": 30
}
```

### Response (201 Created)

```json
{
  "data": {
    "id": "660f9500-f30c-52e5-b827-557766551111",
    "name": "My New Project",
    "description": "Project description",
    "api_key": "ak_xK9m2n8p4Q7r1T6u",
    "api_key_prefix": "ak_xK9m2...",
    "retention_days": 30,
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**Note:** The `api_key` is only returned once during creation. Store it securely.

---

### GET /api/v1/projects/:id

Get project details.

### Response (200 OK)

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "E-Commerce Platform",
    "description": "Production logging",
    "api_key_prefix": "ak_xK9m2...",
    "retention_days": 30,
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "stats": {
      "total_logs": 1523400,
      "logs_today": 52340,
      "storage_bytes": 1073741824
    }
  }
}
```

---

### PATCH /api/v1/projects/:id

Update project settings.

### Request

```json
{
  "name": "Updated Project Name",
  "description": "Updated description",
  "retention_days": 60
}
```

### Response (200 OK)

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Updated Project Name",
    "description": "Updated description",
    "retention_days": 60,
    "status": "active",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

---

### DELETE /api/v1/projects/:id

Delete a project (soft delete).

### Response (200 OK)

```json
{
  "message": "Project deleted successfully"
}
```

---

### POST /api/v1/projects/:id/regenerate-key

Regenerate API key for a project.

### Response (200 OK)

```json
{
  "data": {
    "api_key": "ak_newKey123456789",
    "api_key_prefix": "ak_newKe..."
  }
}
```

---

## Alerts Endpoints (Phase 3)

### GET /api/v1/alerts

List all alert configurations.

### Response (200 OK)

```json
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "High Error Rate",
      "condition": "error_rate > 0.05",
      "channels": ["slack", "email"],
      "enabled": true,
      "severity": "high",
      "cooldown_minutes": 15,
      "last_triggered_at": "2024-01-15T09:00:00Z",
      "trigger_count": 5
    }
  ]
}
```

---

### POST /api/v1/alerts

Create new alert.

### Request

```json
{
  "name": "High Error Rate",
  "description": "Alert when error rate exceeds 5%",
  "condition": "error_rate > 0.05",
  "channels": ["slack", "email"],
  "channel_config": {
    "slack": {
      "webhook_url": "https://hooks.slack.com/services/xxx"
    },
    "email": {
      "recipients": ["ops@company.com"]
    }
  },
  "severity": "high",
  "cooldown_minutes": 15
}
```

### Response (201 Created)

```json
{
  "data": {
    "id": "660f9500-f30c-52e5-b827-557766551111",
    "name": "High Error Rate",
    "condition": "error_rate > 0.05",
    "enabled": true,
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

---

## Error Responses

### Standard Error Format

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable message",
    "details": {}
  }
}
```

### Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_API_KEY` | 401 | Invalid or missing API key |
| `FORBIDDEN` | 403 | API key doesn't have permission |
| `NOT_FOUND` | 404 | Resource not found |
| `VALIDATION_ERROR` | 400 | Invalid request parameters |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Internal server error |
| `SERVICE_UNAVAILABLE` | 503 | Service temporarily unavailable |

---

## Rate Limiting

### Limits

| Endpoint | Rate Limit |
|----------|------------|
| POST /ingest | 10,000 requests/minute |
| GET /logs | 100 requests/minute |
| GET /metrics | 60 requests/minute |
| Other endpoints | 100 requests/minute |

### Headers

Rate limit information is included in response headers:

```http
X-RateLimit-Limit: 10000
X-RateLimit-Remaining: 9500
X-RateLimit-Reset: 1705312200
```

---

## Versioning

API versioning menggunakan URL path prefix: `/api/v1/`

Breaking changes akan diperkenalkan di versi baru (e.g., `/api/v2/`).

---

## SDK Examples

### Node.js

```typescript
import { Aletheia } from '@aletheia/sdk-node';

const client = new Aletheia({
  endpoint: 'http://localhost:3000',
  apiKey: 'ak_your_api_key'
});

// Send log
await client.info('User logged in', {
  userId: 'USR-123'
});

// Query logs (using Core API)
const logs = await client.query({
  serviceName: 'auth-service',
  level: 'ERROR',
  from: new Date(Date.now() - 3600000)
});
```

### cURL

```bash
# Send log
curl -X POST http://localhost:3000/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ak_your_api_key" \
  -d '{
    "level": "INFO",
    "body": "Test log message",
    "service_name": "test-service"
  }'

# Query logs
curl "http://localhost:8080/api/v1/logs?level=ERROR&limit=10" \
  -H "X-API-Key: ak_your_api_key"
```

### Go

```go
package main

import "github.com/aletheia/sdk-go"

func main() {
    client := aletheia.NewClient(aletheia.Config{
        Endpoint: "http://localhost:3000",
        APIKey:   "ak_your_api_key",
    })

    client.Info("User logged in", aletheia.Fields{
        "userId": "USR-123",
    })
}
```
