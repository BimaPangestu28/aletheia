# SDK Guide

## Overview

Aletheia SDK menyediakan **distributed tracing**, **automatic logging**, dan **error tracking** untuk aplikasi Anda. SDK didesain mengikuti **OpenTelemetry Semantic Conventions** untuk kompatibilitas dengan ecosystem observability.

### Fitur Utama

| Fitur | Deskripsi |
|-------|-----------|
| **Auto HTTP Logging** | Request/Response logging otomatis dengan Express middleware |
| **Auto DB Logging** | Query logging untuk SQL, Redis, MongoDB |
| **Distributed Tracing** | W3C Traceparent untuk trace propagation antar service |
| **Error Tracking** | Error grouping, fingerprinting, stack trace parsing |
| **Data Masking** | Auto-mask sensitive data (passwords, tokens, PII) |

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              SERVICE A                                       │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ Express Middleware                                                   │   │
│  │ • Extract/Generate trace_id, span_id                                │   │
│  │ • Store in AsyncLocalStorage                                        │   │
│  │ • Log: http.server.request                                          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│                                    ▼                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ Your Code                                                            │   │
│  │                                                                      │   │
│  │   logger.info('Processing order')  ──► Log with trace context       │   │
│  │                                                                      │   │
│  │   await axios.get('/users/123')    ──► http.client.request          │   │
│  │                                        + traceparent propagation    │   │
│  │                                                                      │   │
│  │   await db.query('SELECT...')      ──► db.query log                 │   │
│  │                                                                      │   │
│  │   await redis.get('key')           ──► db.query log (Redis)         │   │
│  │                                                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│                                    ▼                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ Express Middleware                                                   │   │
│  │ • Log: http.server.response                                         │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## OpenTelemetry Semantic Conventions

SDK mengikuti [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/semconv/) untuk attribute naming.

### HTTP Attributes

| Attribute | Type | Description | Example |
|-----------|------|-------------|---------|
| `http.method` | string | HTTP method | `GET`, `POST` |
| `http.url` | string | Full URL | `http://api.example.com/users` |
| `http.target` | string | Path + query | `/users?id=123` |
| `http.host` | string | Host header | `api.example.com` |
| `http.scheme` | string | URL scheme | `http`, `https` |
| `http.status_code` | int | Response status | `200`, `404`, `500` |
| `http.request_content_length` | int | Request body size | `1234` |
| `http.response_content_length` | int | Response body size | `5678` |
| `http.user_agent` | string | User-Agent header | `Mozilla/5.0...` |
| `http.client_ip` | string | Client IP address | `192.168.1.100` |

### Database Attributes

| Attribute | Type | Description | Example |
|-----------|------|-------------|---------|
| `db.system` | string | Database type | `postgresql`, `mysql`, `redis`, `mongodb` |
| `db.name` | string | Database name | `users_db` |
| `db.statement` | string | Query/command | `SELECT * FROM users WHERE id = $1` |
| `db.operation` | string | Operation type | `SELECT`, `INSERT`, `GET`, `SET` |
| `db.sql.table` | string | Table name | `users` |
| `db.redis.database_index` | int | Redis DB index | `0` |

### Error Attributes

| Attribute | Type | Description | Example |
|-----------|------|-------------|---------|
| `error.type` | string | Error class name | `ValidationError` |
| `error.message` | string | Error message | `Invalid email format` |
| `error.stack` | string | Stack trace | `Error: ...\n    at ...` |
| `error.fingerprint` | string | Error grouping hash | `a1b2c3d4e5f6` |

---

## Node.js SDK

### Installation

```bash
npm install @aletheia/sdk-node
```

### Quick Start

```typescript
import express from 'express';
import axios from 'axios';
import { Pool } from 'pg';
import Redis from 'ioredis';
import {
  Aletheia,
  createExpressMiddleware,
  createAxiosInterceptor,
  createPgInstrumentation,
  createRedisInstrumentation,
} from '@aletheia/sdk-node';

// 1. Initialize Aletheia
const aletheia = new Aletheia({
  endpoint: 'http://localhost:3000',
  apiKey: 'ak_your_api_key',
  serviceName: 'order-service',
  environment: 'production',
  version: '1.0.0',
});

// 2. Setup Express
const app = express();
app.use(express.json());
app.use(createExpressMiddleware(aletheia));

// 3. Setup Axios with trace propagation
const httpClient = axios.create({ baseURL: 'http://user-service:8080' });
createAxiosInterceptor(httpClient, aletheia);

// 4. Setup Database instrumentation
const pgPool = new Pool({ connectionString: process.env.DATABASE_URL });
createPgInstrumentation(pgPool, aletheia);

const redis = new Redis(process.env.REDIS_URL);
createRedisInstrumentation(redis, aletheia);

// 5. Your routes
app.post('/api/orders', async (req, res) => {
  const logger = aletheia.logger;

  try {
    logger.info('Creating order', { userId: req.body.userId });

    // HTTP call - auto-logged with trace propagation
    const user = await httpClient.get(`/api/users/${req.body.userId}`);

    // DB query - auto-logged
    const result = await pgPool.query(
      'INSERT INTO orders (user_id, total) VALUES ($1, $2) RETURNING id',
      [req.body.userId, req.body.total]
    );

    // Redis - auto-logged
    await redis.set(`order:${result.rows[0].id}`, JSON.stringify(req.body));

    logger.info('Order created', { orderId: result.rows[0].id });
    res.json({ orderId: result.rows[0].id });

  } catch (error) {
    // Error auto-tracked with grouping
    logger.error('Failed to create order', { error });
    res.status(500).json({ error: 'Internal error' });
  }
});

app.listen(3000);
```

---

## Configuration

### Aletheia Options

```typescript
interface AletheiaConfig {
  // Required
  endpoint: string;              // Sentinel URL
  apiKey: string;                // Project API key
  serviceName: string;           // Service name (OTel: service.name)

  // Service Info
  environment?: string;          // deployment.environment (default: 'development')
  version?: string;              // service.version (from package.json)

  // Batching
  batchSize?: number;            // Logs per batch (default: 100)
  flushInterval?: number;        // Flush interval ms (default: 5000)

  // Reliability
  maxRetries?: number;           // Max retry attempts (default: 3)
  timeout?: number;              // Request timeout ms (default: 5000)
  maxQueueSize?: number;         // Max queued logs (default: 10000)

  // Error Tracking
  enableErrorTracking?: boolean; // Enable advanced error tracking (default: true)
  captureUnhandled?: boolean;    // Capture unhandled exceptions (default: true)

  // Sampling
  sampleRate?: number;           // 0-1, trace sampling rate (default: 1)

  // Callbacks
  onError?: (error: Error) => void;
  beforeSend?: (log: LogEntry) => LogEntry | null;  // Transform or filter logs

  // Debug
  debug?: boolean;               // Enable debug logging (default: false)
}
```

### Express Middleware Options

```typescript
interface ExpressMiddlewareOptions {
  // Request Logging
  logRequestHeaders?: boolean;      // Default: true
  logRequestBody?: boolean;         // Default: true
  maxBodySize?: number;             // Default: 10KB

  // Response Logging
  logResponseHeaders?: boolean;     // Default: false
  logResponseBody?: boolean;        // Default: true

  // Privacy & Security
  maskFields?: string[];            // Fields to mask in body
  maskHeaders?: string[];           // Headers to mask

  // Filtering
  excludePaths?: string[];          // Paths to skip (e.g., ['/health'])
  excludeMethods?: string[];        // Methods to skip (e.g., ['OPTIONS'])

  // Sampling
  sampleRate?: number;              // Override global sample rate
}
```

---

## Auto Logging

### HTTP Server (Incoming Requests)

Setiap request yang masuk akan menghasilkan 2 log:

**1. http.server.request** (saat request diterima)

```json
{
  "timestamp": "2024-01-15T10:30:00.123Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "b7ad6b7169203331",
  "parent_span_id": null,
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "http.server.request",
  "body": "POST /api/orders",
  "attributes": {
    "http.method": "POST",
    "http.url": "/api/orders",
    "http.target": "/api/orders",
    "http.host": "localhost:3000",
    "http.scheme": "http",
    "http.user_agent": "Mozilla/5.0...",
    "http.client_ip": "192.168.1.100",
    "http.request_content_length": 256,
    "http.request.body": {
      "userId": "USR-123",
      "items": [{"sku": "PROD-1", "qty": 2}],
      "payment": {
        "method": "credit_card",
        "card_number": "[MASKED]"
      }
    },
    "http.request.headers": {
      "content-type": "application/json",
      "authorization": "[MASKED]"
    }
  }
}
```

**2. http.server.response** (saat response dikirim)

```json
{
  "timestamp": "2024-01-15T10:30:00.456Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "http.server.response",
  "body": "POST /api/orders -> 201",
  "attributes": {
    "http.method": "POST",
    "http.url": "/api/orders",
    "http.status_code": 201,
    "http.duration_ms": 333,
    "http.response_content_length": 45,
    "http.response.body": {
      "orderId": "ORD-123",
      "status": "created"
    }
  }
}
```

### HTTP Client (Outgoing Requests)

Setiap request ke service lain akan menghasilkan log:

```json
{
  "timestamp": "2024-01-15T10:30:00.200Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "c8be6c8279314442",
  "parent_span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "http.client.request",
  "body": "GET http://user-service:8080/api/users/USR-123 -> 200",
  "attributes": {
    "http.method": "GET",
    "http.url": "http://user-service:8080/api/users/USR-123",
    "http.host": "user-service:8080",
    "http.status_code": 200,
    "http.duration_ms": 45
  }
}
```

### Database Queries

**PostgreSQL / MySQL:**

```json
{
  "timestamp": "2024-01-15T10:30:00.250Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "d9cf7d9389425553",
  "parent_span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "db.query",
  "body": "INSERT INTO orders",
  "attributes": {
    "db.system": "postgresql",
    "db.name": "ecommerce",
    "db.operation": "INSERT",
    "db.sql.table": "orders",
    "db.statement": "INSERT INTO orders (user_id, total) VALUES ($1, $2) RETURNING id",
    "db.duration_ms": 12,
    "db.rows_affected": 1
  }
}
```

**Redis:**

```json
{
  "timestamp": "2024-01-15T10:30:00.280Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "e0d08e0490536664",
  "parent_span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "db.query",
  "body": "SET order:ORD-123",
  "attributes": {
    "db.system": "redis",
    "db.operation": "SET",
    "db.statement": "SET order:ORD-123 {...}",
    "db.redis.database_index": 0,
    "db.duration_ms": 2
  }
}
```

**MongoDB:**

```json
{
  "timestamp": "2024-01-15T10:30:00.300Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "f1e19f1501647775",
  "parent_span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "INFO",
  "log_type": "db.query",
  "body": "orders.insertOne",
  "attributes": {
    "db.system": "mongodb",
    "db.name": "ecommerce",
    "db.mongodb.collection": "orders",
    "db.operation": "insertOne",
    "db.statement": "{\"user_id\": \"USR-123\", \"total\": 150}",
    "db.duration_ms": 8
  }
}
```

---

## Error Tracking

### Automatic Error Capture

SDK otomatis capture errors dengan grouping dan fingerprinting.

```typescript
try {
  await processPayment(order);
} catch (error) {
  // Automatically captured with:
  // - Stack trace parsing
  // - Error fingerprinting for grouping
  // - Context from current trace
  logger.error('Payment failed', { error });
}
```

### Error Log Format

```json
{
  "timestamp": "2024-01-15T10:30:00.350Z",
  "trace_id": "0af7651916cd43dd8448eb211c80319c",
  "span_id": "b7ad6b7169203331",
  "service_name": "order-service",
  "level": "ERROR",
  "log_type": "error",
  "body": "Payment failed",
  "attributes": {
    "error.type": "PaymentError",
    "error.message": "Insufficient funds",
    "error.stack": "PaymentError: Insufficient funds\n    at processPayment (/app/src/payment.ts:45:11)\n    at OrderService.create (/app/src/order.ts:23:5)",
    "error.fingerprint": "a1b2c3d4e5f6g7h8",
    "error.parsed_stack": [
      {
        "function": "processPayment",
        "file": "/app/src/payment.ts",
        "line": 45,
        "column": 11
      },
      {
        "function": "OrderService.create",
        "file": "/app/src/order.ts",
        "line": 23,
        "column": 5
      }
    ],
    "error.context": {
      "orderId": "ORD-123",
      "userId": "USR-456",
      "amount": 150.00
    }
  }
}
```

### Error Fingerprinting

Errors di-group berdasarkan fingerprint yang dihitung dari:
- Error type/class
- Error message (normalized)
- Stack trace top frames
- Service name

```typescript
// Semua error ini akan di-group bersama:
// - PaymentError: Insufficient funds (user A)
// - PaymentError: Insufficient funds (user B)
// - PaymentError: Insufficient funds (different amount)
```

### Custom Error Context

```typescript
logger.error('Payment failed', {
  error,
  // Custom context untuk debugging
  context: {
    orderId: order.id,
    userId: user.id,
    paymentMethod: order.paymentMethod,
    amount: order.total,
  },
  // Custom fingerprint override
  fingerprint: ['payment-error', order.paymentMethod],
  // Custom tags
  tags: {
    priority: 'high',
    team: 'payments',
  },
});
```

### Unhandled Exception Capture

```typescript
const aletheia = new Aletheia({
  // ...
  captureUnhandled: true,  // Default: true
});

// Automatically captures:
// - uncaughtException
// - unhandledRejection
// - Express error middleware errors
```

---

## Database Instrumentation

### PostgreSQL (pg)

```typescript
import { Pool } from 'pg';
import { createPgInstrumentation } from '@aletheia/sdk-node';

const pool = new Pool({ connectionString: process.env.DATABASE_URL });

createPgInstrumentation(pool, aletheia, {
  // Options
  logQueries: true,           // Log all queries (default: true)
  logQueryParams: false,      // Log query parameters (default: false, privacy)
  slowQueryThreshold: 1000,   // Log slow queries as WARN (ms)
  maskTables: ['users'],      // Mask data from specific tables
});

// Usage - automatically logged
const result = await pool.query('SELECT * FROM orders WHERE id = $1', [123]);
```

### MySQL (mysql2)

```typescript
import mysql from 'mysql2/promise';
import { createMysqlInstrumentation } from '@aletheia/sdk-node';

const pool = mysql.createPool({ uri: process.env.MYSQL_URL });

createMysqlInstrumentation(pool, aletheia, {
  logQueries: true,
  slowQueryThreshold: 1000,
});
```

### Redis (ioredis)

```typescript
import Redis from 'ioredis';
import { createRedisInstrumentation } from '@aletheia/sdk-node';

const redis = new Redis(process.env.REDIS_URL);

createRedisInstrumentation(redis, aletheia, {
  logCommands: true,          // Log all commands (default: true)
  logCommandArgs: false,      // Log command arguments (default: false, privacy)
  excludeCommands: ['AUTH'],  // Commands to exclude
});

// Usage - automatically logged
await redis.set('key', 'value');
await redis.get('key');
```

### MongoDB (mongoose/mongodb)

```typescript
import mongoose from 'mongoose';
import { createMongooseInstrumentation } from '@aletheia/sdk-node';

createMongooseInstrumentation(mongoose, aletheia, {
  logQueries: true,
  slowQueryThreshold: 500,
});

// Or with native MongoDB driver
import { MongoClient } from 'mongodb';
import { createMongoInstrumentation } from '@aletheia/sdk-node';

const client = new MongoClient(process.env.MONGO_URL);
createMongoInstrumentation(client, aletheia);
```

### Prisma

```typescript
import { PrismaClient } from '@prisma/client';
import { createPrismaInstrumentation } from '@aletheia/sdk-node';

const prisma = new PrismaClient();

createPrismaInstrumentation(prisma, aletheia, {
  logQueries: true,
  slowQueryThreshold: 1000,
});

// Usage - automatically logged
const user = await prisma.user.findUnique({ where: { id: 123 } });
```

---

## Manual Logging

### Basic Usage

```typescript
const logger = aletheia.logger;

// Log levels
logger.debug('Debug info', { details: '...' });
logger.info('Operation completed', { duration: 45 });
logger.warn('Rate limit approaching', { usage: '80%' });
logger.error('Operation failed', { error });
logger.fatal('Service crashed', { reason: '...' });
```

### Structured Logging

```typescript
// Good - structured fields
logger.info('Order created', {
  orderId: order.id,
  userId: user.id,
  total: order.total,
  itemCount: order.items.length,
});

// Bad - string concatenation
logger.info(`Order ${order.id} created for user ${user.id}`);
```

### Child Logger with Context

```typescript
// Create child logger with fixed context
const orderLogger = logger.child({
  orderId: order.id,
  userId: user.id,
});

orderLogger.info('Processing order');        // Includes orderId, userId
orderLogger.info('Validating items');        // Includes orderId, userId
orderLogger.info('Calculating total');       // Includes orderId, userId
```

---

## Data Masking

### Default Masked Fields

```typescript
const DEFAULT_MASK_FIELDS = [
  // Authentication
  'password', 'passwd', 'secret', 'token', 'api_key', 'apikey',
  'authorization', 'auth', 'credential', 'bearer',

  // Financial
  'credit_card', 'creditcard', 'card_number', 'cardnumber',
  'cvv', 'cvc', 'expiry', 'account_number',

  // PII
  'ssn', 'social_security', 'tax_id', 'national_id',

  // Security
  'private_key', 'privatekey', 'secret_key', 'secretkey',
];

const DEFAULT_MASK_HEADERS = [
  'authorization', 'x-api-key', 'x-auth-token',
  'cookie', 'set-cookie', 'x-csrf-token',
];
```

### Custom Masking

```typescript
const aletheia = new Aletheia({
  // ...
  masking: {
    fields: [
      ...DEFAULT_MASK_FIELDS,
      'phone_number',
      'email',
      'address',
      'date_of_birth',
    ],
    headers: [
      ...DEFAULT_MASK_HEADERS,
      'x-custom-secret',
    ],
    // Custom masking function
    maskValue: (key, value) => {
      if (key === 'email') {
        // Partial mask: j***@example.com
        const [local, domain] = value.split('@');
        return `${local[0]}***@${domain}`;
      }
      return '[MASKED]';
    },
  },
});
```

---

## Sampling

### Trace Sampling

```typescript
const aletheia = new Aletheia({
  // Sample 10% of traces
  sampleRate: 0.1,

  // Or use a sampler function
  sampler: (context) => {
    // Always sample errors
    if (context.hasError) return true;

    // Always sample slow requests
    if (context.duration > 1000) return true;

    // Sample 10% of normal requests
    return Math.random() < 0.1;
  },
});
```

### Per-Route Sampling

```typescript
app.use(createExpressMiddleware(aletheia, {
  // Override sample rate per path
  sampleRateByPath: {
    '/api/health': 0,      // Never sample health checks
    '/api/orders': 1,      // Always sample orders
    '/api/search': 0.1,    // Sample 10% of search
  },
}));
```

---

## Trace Context Propagation

### W3C Traceparent Format

```
traceparent: 00-{trace_id}-{span_id}-{flags}
             │   │          │         │
             │   │          │         └─ 01 = sampled
             │   │          └─ 16 hex chars (64-bit)
             │   └─ 32 hex chars (128-bit)
             └─ version (always 00)

Example: 00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01
```

### Accessing Trace Context

```typescript
import { getTraceContext, createTraceparent } from '@aletheia/sdk-node';

app.get('/api/orders', (req, res) => {
  const context = getTraceContext();

  // {
  //   traceId: '0af7651916cd43dd8448eb211c80319c',
  //   spanId: 'b7ad6b7169203331',
  //   parentSpanId: null,
  //   sampled: true
  // }

  // Add to response header for debugging
  res.setHeader('X-Trace-ID', context.traceId);

  res.json({ orders: [] });
});
```

### Manual Propagation

```typescript
import { getTraceContext, createTraceparent } from '@aletheia/sdk-node';

// For HTTP clients without interceptor
const context = getTraceContext();
const response = await fetch('http://other-service/api', {
  headers: {
    'traceparent': createTraceparent(context),
  },
});

// For message queues
await queue.send({
  data: payload,
  headers: {
    'traceparent': createTraceparent(context),
  },
});
```

---

## Golang SDK

### Installation

```bash
go get github.com/aletheia/sdk-go
```

### Quick Start

```go
package main

import (
    "github.com/gofiber/fiber/v2"
    "github.com/aletheia/sdk-go"
    "github.com/aletheia/sdk-go/fiber"
    "github.com/aletheia/sdk-go/http"
    "github.com/aletheia/sdk-go/pgx"
    "github.com/aletheia/sdk-go/redis"
)

func main() {
    // 1. Initialize
    ale := aletheia.New(aletheia.Config{
        Endpoint:    "http://localhost:3000",
        APIKey:      "ak_your_api_key",
        ServiceName: "order-service",
        Environment: "production",
    })
    defer ale.Close()

    // 2. HTTP Client
    httpClient := aletheiahttp.NewClient(ale, &http.Client{})

    // 3. Database
    pgPool := aletheiapgx.NewPool(ale, pgxConfig)
    redisClient := aletheiaredis.NewClient(ale, redisConfig)

    // 4. Fiber app
    app := fiber.New()
    app.Use(aletheiafiber.Middleware(ale))

    app.Post("/api/orders", func(c *fiber.Ctx) error {
        logger := ale.Logger(c.Context())

        // All auto-logged with trace context
        user, _ := httpClient.Get(c.Context(), "/api/users/123")
        pgPool.Query(c.Context(), "INSERT INTO orders...")
        redisClient.Set(c.Context(), "key", "value", 0)

        logger.Info("Order created", aletheia.Fields{"orderId": "123"})
        return c.JSON(fiber.Map{"status": "ok"})
    })

    app.Listen(":3000")
}
```

---

## Dashboard Integration

### Trace View

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ Trace: 0af7651916cd43dd8448eb211c80319c                                     │
│ Duration: 333ms | Services: 3 | Spans: 8 | Errors: 1                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│ Timeline                                                                    │
│ ──────────────────────────────────────────────────────────────────────────  │
│ │                                                                           │
│ ├─ order-service                                                            │
│ │  ├─ POST /api/orders                                          [333ms]    │
│ │  │  ├─ http.server.request                              10:30:00.123     │
│ │  │  ├─ INFO: Creating order                             10:30:00.125     │
│ │  │  │                                                                     │
│ │  │  ├─ http.client.request GET user-service/users/123        [45ms]     │
│ │  │  ├─ db.query SELECT FROM users                            [12ms]     │
│ │  │  ├─ db.query INSERT INTO orders                           [8ms]      │
│ │  │  ├─ db.query SET order:123 (redis)                        [2ms]      │
│ │  │  │                                                                     │
│ │  │  ├─ INFO: Order created                              10:30:00.400     │
│ │  │  └─ http.server.response 201                         10:30:00.456     │
│                                                                             │
│ ├─ user-service                                                             │
│ │  └─ GET /api/users/123                                        [42ms]     │
│ │     ├─ http.server.request                              10:30:00.150     │
│ │     ├─ db.query SELECT FROM users                            [15ms]     │
│ │     └─ http.server.response 200                         10:30:00.192     │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Error Grouping View

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ Errors                                                    Last 24 hours     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│ PaymentError: Insufficient funds                                            │
│ ├─ Occurrences: 156                                                        │
│ ├─ Affected users: 89                                                      │
│ ├─ First seen: 2 hours ago                                                 │
│ ├─ Last seen: 5 minutes ago                                                │
│ ├─ Services: payment-service                                               │
│ └─ Stack: processPayment (payment.ts:45)                                   │
│                                                                             │
│ DatabaseError: Connection timeout                                           │
│ ├─ Occurrences: 23                                                         │
│ ├─ Affected users: 18                                                      │
│ ├─ First seen: 1 hour ago                                                  │
│ ├─ Last seen: 30 minutes ago                                               │
│ ├─ Services: order-service, user-service                                   │
│ └─ Stack: Pool.query (pg/pool.ts:123)                                      │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Best Practices Summary

| Practice | Recommendation |
|----------|----------------|
| **Service Naming** | Use kebab-case: `order-service`, `user-service` |
| **Log Levels** | DEBUG for dev, INFO for operations, ERROR for failures |
| **Structured Logging** | Always use structured fields, not string concat |
| **Error Context** | Include business context (orderId, userId, etc) |
| **Sensitive Data** | Configure masking for PII, passwords, tokens |
| **Health Checks** | Exclude from sampling: `/health`, `/metrics` |
| **Graceful Shutdown** | Always call `aletheia.flush()` before exit |
| **Sampling** | Use 100% for errors, lower for high-volume endpoints |
