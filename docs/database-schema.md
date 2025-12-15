# Database Schema

## Overview

Aletheia menggunakan ClickHouse sebagai database utama untuk menyimpan dan menganalisis log. ClickHouse dipilih karena:

- **Columnar Storage**: Optimal untuk query analitik
- **High Compression**: Kompresi 10-20x untuk menghemat storage
- **Fast Aggregations**: Query jutaan row dalam hitungan detik
- **Built-in TTL**: Automatic data lifecycle management

## Database Structure

```
aletheia (database)
├── logs              # Primary log storage (with distributed tracing & error tracking)
├── projects          # Project & API key management
├── error_groups      # Grouped errors for Sentry-like tracking (Phase 2)
├── alerts            # Alert configurations (Phase 3)
├── anomalies         # Detected anomalies (Phase 3)
└── metrics_hourly    # Pre-aggregated metrics (optional)
```

## Tables

### aletheia.logs

Primary table untuk menyimpan semua log entries.

```sql
CREATE TABLE IF NOT EXISTS aletheia.logs
(
    -- Timestamp dengan presisi millisecond
    `timestamp` DateTime64(3),

    -- W3C Trace Context fields (OpenTelemetry compatible)
    `trace_id` String,              -- 32 hex chars (128-bit)
    `span_id` String,               -- 16 hex chars (64-bit)
    `parent_span_id` Nullable(String), -- 16 hex chars, null for root span

    -- Nama service yang mengirim log
    `service_name` LowCardinality(String),

    -- Log level: DEBUG, INFO, WARN, ERROR, FATAL
    `level` LowCardinality(String),

    -- Log type (OpenTelemetry-aligned)
    -- http.server.request, http.server.response, http.client.request
    -- db.query, error, manual
    `log_type` LowCardinality(String) DEFAULT 'manual',

    -- Pesan log asli
    `body` String,

    -- Metadata tambahan dalam format key-value
    `attributes` Map(String, String),

    -- HTTP-specific fields (for auto-logged requests)
    `http_method` LowCardinality(Nullable(String)),
    `http_url` Nullable(String),
    `http_status_code` Nullable(UInt16),
    `http_duration_ms` Nullable(UInt32),
    `http_request_body` Nullable(String),    -- Masked request body
    `http_response_body` Nullable(String),   -- Masked response body

    -- Database instrumentation fields (OTel Semantic Conventions)
    `db_system` LowCardinality(Nullable(String)),    -- postgresql, mysql, redis, mongodb
    `db_name` Nullable(String),                       -- Database name
    `db_operation` LowCardinality(Nullable(String)), -- SELECT, INSERT, GET, SET
    `db_statement` Nullable(String),                  -- SQL query (sanitized)
    `db_duration_ms` Nullable(UInt32),               -- Query duration

    -- Error tracking fields (Sentry-like)
    `error_type` Nullable(String),           -- Error class name (e.g., TypeError)
    `error_message` Nullable(String),        -- Error message
    `error_stack` Nullable(String),          -- Full stack trace
    `error_fingerprint` Nullable(String),    -- MD5 hash for grouping
    `error_handled` Nullable(Bool),          -- Caught vs uncaught

    -- Hostname mesin pengirim
    `host` LowCardinality(String),

    -- Environment: development, staging, production
    `environment` LowCardinality(String),

    -- Project identifier untuk multi-tenancy
    `project_id` String,

    -- Ingestion timestamp (when received by system)
    `ingested_at` DateTime64(3) DEFAULT now64(3)
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (project_id, service_name, timestamp, trace_id)
TTL timestamp + INTERVAL 30 DAY
SETTINGS index_granularity = 8192;

-- Index for trace lookups (critical for distributed tracing)
ALTER TABLE aletheia.logs ADD INDEX idx_trace_id trace_id TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for span lookups
ALTER TABLE aletheia.logs ADD INDEX idx_span_id span_id TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for error fingerprint lookups (critical for error grouping)
ALTER TABLE aletheia.logs ADD INDEX idx_error_fingerprint error_fingerprint TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for DB system filtering
ALTER TABLE aletheia.logs ADD INDEX idx_db_system db_system TYPE bloom_filter(0.1) GRANULARITY 1;
```

#### Column Details

##### Core Fields

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `timestamp` | DateTime64(3) | Waktu kejadian log (millisecond precision) | `2024-01-15 10:30:00.123` |
| `trace_id` | String | W3C Trace ID (32 hex chars, 128-bit) | `0af7651916cd43dd8448eb211c80319c` |
| `span_id` | String | W3C Span ID (16 hex chars, 64-bit) | `b7ad6b7169203331` |
| `parent_span_id` | Nullable(String) | Parent span ID (null for root span) | `a1b2c3d4e5f67890` |
| `service_name` | LowCardinality(String) | Identifier service pengirim | `payment-service` |
| `level` | LowCardinality(String) | Severity level | `ERROR` |
| `log_type` | LowCardinality(String) | Tipe log (OTel-aligned) | `http.server.request`, `db.query`, `error` |
| `body` | String | Pesan log lengkap | `Payment failed: insufficient funds` |
| `attributes` | Map(String, String) | Custom metadata | `{'orderId': 'ORD-123', 'userId': 'U-456'}` |
| `host` | LowCardinality(String) | Hostname/container name | `server-01` |
| `environment` | LowCardinality(String) | Deployment environment | `production` |
| `project_id` | String | Project UUID | `proj_abc123` |
| `ingested_at` | DateTime64(3) | System ingestion time | `2024-01-15 10:30:00.456` |

##### HTTP Instrumentation Fields (OTel Semantic Conventions)

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `http_method` | Nullable(String) | HTTP method | `POST`, `GET` |
| `http_url` | Nullable(String) | Request URL | `/api/orders` |
| `http_status_code` | Nullable(UInt16) | HTTP status code | `200`, `500` |
| `http_duration_ms` | Nullable(UInt32) | Request duration in ms | `45` |
| `http_request_body` | Nullable(String) | Masked request body | `{"email":"[MASKED]"}` |
| `http_response_body` | Nullable(String) | Masked response body | `{"token":"[MASKED]"}` |

##### Database Instrumentation Fields (OTel Semantic Conventions)

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `db_system` | Nullable(String) | Database system | `postgresql`, `mysql`, `redis`, `mongodb` |
| `db_name` | Nullable(String) | Database name | `orders_db` |
| `db_operation` | Nullable(String) | Operation type | `SELECT`, `INSERT`, `GET`, `HSET` |
| `db_statement` | Nullable(String) | SQL query (parameterized) | `SELECT * FROM users WHERE id = $1` |
| `db_duration_ms` | Nullable(UInt32) | Query duration in ms | `12` |

##### Error Tracking Fields (Sentry-like)

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `error_type` | Nullable(String) | Error class name | `TypeError`, `ValidationError` |
| `error_message` | Nullable(String) | Error message | `Cannot read property 'x' of undefined` |
| `error_stack` | Nullable(String) | Full stack trace | `Error: ...\n    at Function.x (...)` |
| `error_fingerprint` | Nullable(String) | MD5 hash for grouping | `a1b2c3d4e5f6...` |
| `error_handled` | Nullable(Bool) | Caught vs uncaught | `true` |

##### Log Type Values (OTel-aligned)

| Log Type | Description | Auto-Generated |
|----------|-------------|----------------|
| `http.server.request` | Incoming HTTP request received | Yes (Express middleware) |
| `http.server.response` | Outgoing HTTP response sent | Yes (Express middleware) |
| `http.client.request` | Outgoing HTTP call to external service | Yes (Axios interceptor) |
| `http.client.response` | Response received from external service | Yes (Axios interceptor) |
| `db.query` | Database query execution | Yes (DB instrumentation) |
| `error` | Error/exception occurred | Yes (error tracking) |
| `manual` | Manual log from application code | No (user code) |

#### Indexes & Optimization

**Primary Key / ORDER BY:**
```sql
ORDER BY (project_id, service_name, timestamp, level)
```

Urutan ini optimal untuk query pattern yang paling umum:
1. Filter by project (multi-tenant isolation)
2. Filter by service name
3. Filter by time range
4. Filter by log level

**Partition Strategy:**
```sql
PARTITION BY toYYYYMMDD(timestamp)
```

Partisi per hari memungkinkan:
- Efficient deletion of old data
- Paralel query execution
- Easy backup per partition

**TTL (Time To Live):**
```sql
TTL timestamp + INTERVAL 30 DAY
```

Data otomatis dihapus setelah 30 hari. Dapat dikonfigurasi per kebutuhan.

---

### aletheia.projects

Menyimpan project dan API key untuk authentication.

```sql
CREATE TABLE IF NOT EXISTS aletheia.projects
(
    -- UUID primary key
    `id` UUID DEFAULT generateUUIDv4(),

    -- Human-readable project name
    `name` String,

    -- API key untuk authentication (hashed)
    `api_key` String,

    -- API key prefix untuk display (first 8 chars)
    `api_key_prefix` String,

    -- Project description
    `description` String DEFAULT '',

    -- Data retention in days (override global TTL)
    `retention_days` UInt16 DEFAULT 30,

    -- Project status: active, suspended, deleted
    `status` LowCardinality(String) DEFAULT 'active',

    -- Timestamps
    `created_at` DateTime DEFAULT now(),
    `updated_at` DateTime DEFAULT now()
)
ENGINE = MergeTree
ORDER BY (id)
SETTINGS index_granularity = 8192;
```

#### Column Details

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `id` | UUID | Unique project identifier | `550e8400-e29b-41d4-a716-446655440000` |
| `name` | String | Project display name | `E-Commerce Platform` |
| `api_key` | String | SHA-256 hashed API key | `a1b2c3d4...` (hashed) |
| `api_key_prefix` | String | First 8 chars for identification | `ak_xK9m2...` |
| `description` | String | Optional project description | `Production logging for e-commerce` |
| `retention_days` | UInt16 | Custom data retention | `30` |
| `status` | LowCardinality(String) | Project status | `active` |
| `created_at` | DateTime | Creation timestamp | `2024-01-15 10:30:00` |
| `updated_at` | DateTime | Last update timestamp | `2024-01-15 10:30:00` |

---

### aletheia.alerts (Phase 3)

Menyimpan alert configurations.

```sql
CREATE TABLE IF NOT EXISTS aletheia.alerts
(
    -- UUID primary key
    `id` UUID DEFAULT generateUUIDv4(),

    -- Reference to project
    `project_id` UUID,

    -- Alert name
    `name` String,

    -- Alert description
    `description` String DEFAULT '',

    -- Condition expression (e.g., "error_rate > 0.05")
    `condition` String,

    -- Notification channels
    `channels` Array(String),

    -- Channel configurations (JSON)
    `channel_config` String DEFAULT '{}',

    -- Alert enabled/disabled
    `enabled` Bool DEFAULT true,

    -- Cooldown period in minutes
    `cooldown_minutes` UInt16 DEFAULT 15,

    -- Severity: low, medium, high, critical
    `severity` LowCardinality(String) DEFAULT 'medium',

    -- Last triggered timestamp
    `last_triggered_at` Nullable(DateTime),

    -- Trigger count
    `trigger_count` UInt64 DEFAULT 0,

    -- Timestamps
    `created_at` DateTime DEFAULT now(),
    `updated_at` DateTime DEFAULT now()
)
ENGINE = MergeTree
ORDER BY (project_id, id)
SETTINGS index_granularity = 8192;
```

#### Column Details

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `id` | UUID | Unique alert identifier | UUID |
| `project_id` | UUID | Associated project | UUID |
| `name` | String | Alert name | `High Error Rate` |
| `condition` | String | Trigger condition | `error_rate > 0.05` |
| `channels` | Array(String) | Notification channels | `['slack', 'email']` |
| `channel_config` | String | Channel-specific config (JSON) | `{"slack": {"webhook": "..."}}` |
| `enabled` | Bool | Is alert active | `true` |
| `cooldown_minutes` | UInt16 | Min time between alerts | `15` |
| `severity` | LowCardinality(String) | Alert severity | `high` |

---

### aletheia.anomalies (Phase 3)

Menyimpan detected anomalies history.

```sql
CREATE TABLE IF NOT EXISTS aletheia.anomalies
(
    -- UUID primary key
    `id` UUID DEFAULT generateUUIDv4(),

    -- Reference to project
    `project_id` UUID,

    -- When anomaly was detected
    `detected_at` DateTime64(3),

    -- Type of anomaly
    `type` LowCardinality(String),

    -- Severity: low, medium, high, critical
    `severity` LowCardinality(String),

    -- Affected service
    `service_name` String,

    -- Anomaly description
    `description` String,

    -- Expected baseline value
    `baseline_value` Float64,

    -- Actual observed value
    `actual_value` Float64,

    -- Deviation percentage
    `deviation_percent` Float64,

    -- Time window analyzed (in minutes)
    `window_minutes` UInt16,

    -- Resolution status
    `status` LowCardinality(String) DEFAULT 'open',

    -- Resolution notes
    `resolution_notes` String DEFAULT '',

    -- Resolved timestamp
    `resolved_at` Nullable(DateTime)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(detected_at)
ORDER BY (project_id, detected_at, type)
TTL detected_at + INTERVAL 90 DAY
SETTINGS index_granularity = 8192;
```

#### Anomaly Types

| Type | Description | Detection Method |
|------|-------------|-----------------|
| `error_rate_spike` | Sudden increase in error rate | Compare with 1h rolling average |
| `volume_spike` | Unusual log volume increase | Compare with 1h rolling average |
| `volume_drop` | Unusual log volume decrease | Compare with 1h rolling average |
| `new_error_pattern` | Previously unseen error message | Pattern matching |
| `latency_degradation` | Increased response times | P95 comparison |

---

### aletheia.error_groups (Phase 2)

Menyimpan grouped errors untuk Sentry-like error tracking. Errors dikelompokkan berdasarkan fingerprint.

```sql
CREATE TABLE IF NOT EXISTS aletheia.error_groups
(
    -- Error fingerprint (MD5 hash) - primary identifier
    `fingerprint` String,

    -- Reference to project
    `project_id` UUID,

    -- Error classification
    `error_type` String,                -- Error class (TypeError, ValidationError)
    `error_message` String,             -- Representative error message

    -- Affected service(s)
    `service_name` LowCardinality(String),

    -- First and last occurrence
    `first_seen` DateTime64(3),
    `last_seen` DateTime64(3),

    -- Occurrence count
    `occurrence_count` UInt64 DEFAULT 1,

    -- Affected users/traces count
    `affected_traces` UInt32 DEFAULT 1,

    -- Status: unresolved, resolved, ignored
    `status` LowCardinality(String) DEFAULT 'unresolved',

    -- Resolution notes
    `resolution_notes` String DEFAULT '',

    -- Assigned to (optional user/team)
    `assigned_to` Nullable(String),

    -- Sample stack trace (from first occurrence)
    `sample_stack` String,

    -- Sample trace_id for investigation
    `sample_trace_id` String,

    -- Environment (most recent)
    `environment` LowCardinality(String),

    -- Timestamps
    `created_at` DateTime DEFAULT now(),
    `updated_at` DateTime DEFAULT now()
)
ENGINE = ReplacingMergeTree(updated_at)
ORDER BY (project_id, fingerprint)
SETTINGS index_granularity = 8192;
```

#### Column Details

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `fingerprint` | String | MD5 hash for grouping | `a1b2c3d4e5f67890...` |
| `project_id` | UUID | Associated project | UUID |
| `error_type` | String | Error class name | `TypeError` |
| `error_message` | String | Representative message | `Cannot read property 'x'...` |
| `service_name` | String | Service where error occurred | `payment-service` |
| `first_seen` | DateTime64(3) | First occurrence | `2024-01-01 10:00:00.000` |
| `last_seen` | DateTime64(3) | Most recent occurrence | `2024-01-15 15:30:00.123` |
| `occurrence_count` | UInt64 | Total occurrences | `1523` |
| `affected_traces` | UInt32 | Unique traces affected | `892` |
| `status` | String | Resolution status | `unresolved`, `resolved`, `ignored` |
| `sample_stack` | String | Full stack trace sample | `Error: ...\n    at ...` |
| `sample_trace_id` | String | Trace ID for investigation | `0af7651916cd43dd...` |

#### Error Fingerprint Generation

Fingerprint dihasilkan dari kombinasi:
```
MD5(error_type + ':' + normalized_stack_first_frame + ':' + normalized_message)
```

Normalisasi:
- Hapus line numbers dan column numbers dari stack frames
- Hapus variabel dinamis dari message (ID, timestamps)
- Lowercase semua karakter

---

### aletheia.metrics_hourly (Optional)

Pre-aggregated metrics untuk dashboard performance.

```sql
CREATE TABLE IF NOT EXISTS aletheia.metrics_hourly
(
    -- Hour bucket
    `hour` DateTime,

    -- Project reference
    `project_id` UUID,

    -- Service name
    `service_name` LowCardinality(String),

    -- Metrics
    `total_logs` UInt64,
    `debug_count` UInt64,
    `info_count` UInt64,
    `warn_count` UInt64,
    `error_count` UInt64,
    `fatal_count` UInt64,

    -- Error rate (error + fatal) / total
    `error_rate` Float64,

    -- Unique hosts
    `unique_hosts` UInt32,

    -- Unique trace IDs
    `unique_traces` UInt32
)
ENGINE = SummingMergeTree
PARTITION BY toYYYYMM(hour)
ORDER BY (project_id, service_name, hour)
TTL hour + INTERVAL 365 DAY
SETTINGS index_granularity = 8192;
```

---

## Query Patterns & Optimization

### Common Query Patterns

#### 1. Get Recent Logs with Filters

```sql
SELECT
    timestamp,
    service_name,
    level,
    body,
    attributes
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND timestamp >= now() - INTERVAL 1 HOUR
    AND service_name = {service_name:String}
    AND level IN ('ERROR', 'FATAL')
ORDER BY timestamp DESC
LIMIT 100;
```

**Optimization Notes:**
- Uses primary key efficiently (project_id, service_name, timestamp)
- LIMIT helps reduce data transfer

#### 2. Error Rate Over Time

```sql
SELECT
    toStartOfMinute(timestamp) AS minute,
    countIf(level IN ('ERROR', 'FATAL')) AS errors,
    count() AS total,
    errors / total AS error_rate
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND timestamp >= now() - INTERVAL 24 HOUR
GROUP BY minute
ORDER BY minute;
```

**Optimization Notes:**
- Uses toStartOfMinute for efficient grouping
- Consider using metrics_hourly for longer ranges

#### 3. Log Volume by Service

```sql
SELECT
    service_name,
    count() AS log_count,
    countIf(level = 'ERROR') AS error_count
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND timestamp >= now() - INTERVAL 1 HOUR
GROUP BY service_name
ORDER BY log_count DESC;
```

#### 4. Trace Lookup (Full Distributed Trace)

```sql
-- Get all logs in a trace, ordered by time
SELECT
    timestamp,
    span_id,
    parent_span_id,
    service_name,
    level,
    log_type,
    body,
    http_method,
    http_url,
    http_status_code,
    http_duration_ms,
    attributes
FROM aletheia.logs
WHERE trace_id = {trace_id:String}
ORDER BY timestamp ASC;
```

#### 5. Trace Timeline (Spans Only)

```sql
-- Get span-level overview for trace visualization
SELECT
    span_id,
    parent_span_id,
    service_name,
    min(timestamp) as start_time,
    max(timestamp) as end_time,
    dateDiff('millisecond', min(timestamp), max(timestamp)) as duration_ms,
    countIf(level = 'ERROR') as error_count,
    groupArray(log_type) as log_types
FROM aletheia.logs
WHERE trace_id = {trace_id:String}
GROUP BY span_id, parent_span_id, service_name
ORDER BY start_time ASC;
```

#### 6. HTTP Request Analysis

```sql
-- Analyze HTTP requests with duration and status
SELECT
    service_name,
    http_method,
    http_url,
    http_status_code,
    avg(http_duration_ms) as avg_duration_ms,
    max(http_duration_ms) as max_duration_ms,
    count() as request_count
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND log_type IN ('REQUEST_IN', 'REQUEST_OUT')
    AND timestamp >= now() - INTERVAL 1 HOUR
GROUP BY service_name, http_method, http_url, http_status_code
ORDER BY request_count DESC;
```

#### 7. Full-Text Search

```sql
SELECT
    timestamp,
    service_name,
    level,
    body
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND timestamp >= now() - INTERVAL 1 HOUR
    AND body LIKE '%payment failed%'
ORDER BY timestamp DESC
LIMIT 100;
```

**Optimization Notes:**
- LIKE with leading wildcard is slow; use tokenbf_v1 index for better performance:

```sql
ALTER TABLE aletheia.logs
ADD INDEX idx_body_tokens body TYPE tokenbf_v1(10240, 3, 0) GRANULARITY 4;
```

#### 8. Error Group Analysis (Sentry-like)

```sql
-- Get top error groups by occurrence count
SELECT
    error_fingerprint,
    error_type,
    any(error_message) as error_message,
    count() as occurrence_count,
    uniqExact(trace_id) as affected_traces,
    min(timestamp) as first_seen,
    max(timestamp) as last_seen,
    any(error_stack) as sample_stack,
    any(trace_id) as sample_trace_id
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND log_type = 'error'
    AND error_fingerprint IS NOT NULL
    AND timestamp >= now() - INTERVAL 24 HOUR
GROUP BY error_fingerprint, error_type
ORDER BY occurrence_count DESC
LIMIT 50;
```

#### 9. Error Trend by Fingerprint

```sql
-- Get error occurrence trend for a specific error group
SELECT
    toStartOfHour(timestamp) as hour,
    count() as occurrences,
    uniqExact(trace_id) as affected_traces
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND error_fingerprint = {fingerprint:String}
    AND timestamp >= now() - INTERVAL 7 DAY
GROUP BY hour
ORDER BY hour ASC;
```

#### 10. Database Query Performance Analysis

```sql
-- Analyze slow queries by database system
SELECT
    service_name,
    db_system,
    db_name,
    db_operation,
    count() as query_count,
    avg(db_duration_ms) as avg_duration_ms,
    quantile(0.95)(db_duration_ms) as p95_duration_ms,
    quantile(0.99)(db_duration_ms) as p99_duration_ms,
    max(db_duration_ms) as max_duration_ms
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND log_type = 'db.query'
    AND db_duration_ms IS NOT NULL
    AND timestamp >= now() - INTERVAL 1 HOUR
GROUP BY service_name, db_system, db_name, db_operation
ORDER BY avg_duration_ms DESC;
```

#### 11. Slowest Database Queries

```sql
-- Get individual slow queries
SELECT
    timestamp,
    trace_id,
    service_name,
    db_system,
    db_operation,
    db_statement,
    db_duration_ms
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND log_type = 'db.query'
    AND db_duration_ms > {threshold_ms:UInt32}  -- e.g., 100ms
    AND timestamp >= now() - INTERVAL 1 HOUR
ORDER BY db_duration_ms DESC
LIMIT 100;
```

#### 12. Error Rate by Endpoint

```sql
-- Calculate error rate per HTTP endpoint
SELECT
    http_method,
    http_url,
    count() as total_requests,
    countIf(http_status_code >= 500) as server_errors,
    countIf(http_status_code >= 400 AND http_status_code < 500) as client_errors,
    server_errors / total_requests as error_rate
FROM aletheia.logs
WHERE project_id = {project_id:UUID}
    AND log_type = 'http.server.response'
    AND timestamp >= now() - INTERVAL 1 HOUR
GROUP BY http_method, http_url
HAVING total_requests > 10
ORDER BY error_rate DESC;
```

#### 13. Service Dependency Map

```sql
-- Build service dependency graph from traces
SELECT
    source.service_name as source_service,
    target.service_name as target_service,
    count() as call_count,
    avg(target.http_duration_ms) as avg_latency_ms
FROM aletheia.logs source
INNER JOIN aletheia.logs target
    ON source.trace_id = target.trace_id
    AND source.span_id = target.parent_span_id
WHERE source.project_id = {project_id:UUID}
    AND target.project_id = {project_id:UUID}
    AND source.log_type = 'http.client.request'
    AND target.log_type = 'http.server.request'
    AND source.timestamp >= now() - INTERVAL 1 HOUR
GROUP BY source_service, target_service
ORDER BY call_count DESC;
```

---

## Data Lifecycle

### Retention Policies

| Data Type | Default Retention | Configurable |
|-----------|------------------|--------------|
| Logs | 30 days | Per project |
| Error Groups | Forever (until resolved) | N/A |
| Anomalies | 90 days | Global |
| Metrics (hourly) | 365 days | Global |
| Projects | Forever | N/A |
| Alerts | Forever | N/A |

### TTL Implementation

```sql
-- Set global TTL
ALTER TABLE aletheia.logs
MODIFY TTL timestamp + INTERVAL 30 DAY;

-- Check TTL status
SELECT
    database,
    table,
    engine,
    partition,
    rows,
    bytes_on_disk
FROM system.parts
WHERE database = 'aletheia'
ORDER BY modification_time DESC;
```

### Manual Data Cleanup

```sql
-- Delete old partitions manually
ALTER TABLE aletheia.logs
DROP PARTITION '20231201';

-- Optimize table after deletions
OPTIMIZE TABLE aletheia.logs FINAL;
```

---

## Materialized Views (Optional)

### Real-time Error Count

```sql
CREATE MATERIALIZED VIEW aletheia.mv_error_counts
ENGINE = SummingMergeTree
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (project_id, service_name, timestamp)
AS SELECT
    toStartOfMinute(timestamp) AS timestamp,
    project_id,
    service_name,
    count() AS total_count,
    countIf(level = 'ERROR') AS error_count,
    countIf(level = 'FATAL') AS fatal_count
FROM aletheia.logs
GROUP BY timestamp, project_id, service_name;
```

---

## Performance Tuning

### Recommended Settings

```sql
-- Increase memory for complex queries
SET max_memory_usage = 10000000000; -- 10GB

-- Allow more threads for parallel execution
SET max_threads = 8;

-- Enable query result caching
SET use_query_cache = 1;
```

### Index Recommendations

```sql
-- Add bloom filter for trace_id lookups
ALTER TABLE aletheia.logs
ADD INDEX idx_trace_id trace_id TYPE bloom_filter(0.01) GRANULARITY 1;

-- Add tokenized index for full-text search
ALTER TABLE aletheia.logs
ADD INDEX idx_body_tokens body TYPE tokenbf_v1(10240, 3, 0) GRANULARITY 4;
```

### Compression Settings

```sql
-- Check compression ratio
SELECT
    table,
    formatReadableSize(sum(bytes_on_disk)) AS disk_size,
    formatReadableSize(sum(data_uncompressed_bytes)) AS uncompressed,
    round(sum(data_uncompressed_bytes) / sum(bytes_on_disk), 2) AS ratio
FROM system.parts
WHERE database = 'aletheia'
GROUP BY table;
```

---

## Backup & Recovery

### Backup Strategy

```bash
# Using clickhouse-backup tool
clickhouse-backup create aletheia_backup

# Backup specific tables
clickhouse-backup create --tables aletheia.logs aletheia_logs_backup
```

### Point-in-Time Recovery

```sql
-- Create backup table
CREATE TABLE aletheia.logs_backup AS aletheia.logs;

-- Copy data for specific time range
INSERT INTO aletheia.logs_backup
SELECT * FROM aletheia.logs
WHERE timestamp >= '2024-01-01' AND timestamp < '2024-02-01';
```

---

## Migration Scripts

### Initial Setup

```sql
-- Create database
CREATE DATABASE IF NOT EXISTS aletheia;

-- Create tables in order
-- 1. Projects (no dependencies)
-- 2. Logs (references projects, includes distributed tracing & error tracking)
-- 3. Error Groups (Phase 2 - Sentry-like error grouping)
-- 4. Alerts (Phase 3 - references projects)
-- 5. Anomalies (Phase 3 - references projects)
-- 6. Metrics Hourly (optional - pre-aggregation)
```

File: `infra/clickhouse/init.sql` contains all creation scripts.
