-- =============================================================================
-- ALETHEIA DATABASE SCHEMA
-- ClickHouse initialization script
-- =============================================================================

-- Create database
CREATE DATABASE IF NOT EXISTS aletheia;

-- =============================================================================
-- TABLE: projects
-- Project and API key management
-- =============================================================================

CREATE TABLE IF NOT EXISTS aletheia.projects
(
    -- UUID primary key
    `id` UUID DEFAULT generateUUIDv4(),

    -- Human-readable project name
    `name` String,

    -- API key for authentication (hashed with SHA-256)
    `api_key` String,

    -- API key prefix for display (first 8 chars)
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

-- Insert default project for testing
INSERT INTO aletheia.projects (id, name, api_key, api_key_prefix, description)
VALUES (
    generateUUIDv4(),
    'Default Project',
    '9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08', -- SHA-256 of 'ak_test_key'
    'ak_test_',
    'Default project for testing'
);

-- =============================================================================
-- TABLE: logs
-- Primary log storage with distributed tracing and error tracking
-- =============================================================================

CREATE TABLE IF NOT EXISTS aletheia.logs
(
    -- Timestamp with millisecond precision
    `timestamp` DateTime64(3),

    -- W3C Trace Context fields (OpenTelemetry compatible)
    `trace_id` String,              -- 32 hex chars (128-bit)
    `span_id` String,               -- 16 hex chars (64-bit)
    `parent_span_id` Nullable(String), -- 16 hex chars, null for root span

    -- Service identification
    `service_name` LowCardinality(String),

    -- Log level: DEBUG, INFO, WARN, ERROR, FATAL
    `level` LowCardinality(String),

    -- Log type (OpenTelemetry-aligned)
    -- http.server.request, http.server.response, http.client.request
    -- http.client.response, db.query, error, manual
    `log_type` LowCardinality(String) DEFAULT 'manual',

    -- Log message body
    `body` String,

    -- Custom metadata in key-value format
    `attributes` Map(String, String),

    -- HTTP instrumentation fields (OTel Semantic Conventions)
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

    -- Host identification
    `host` LowCardinality(String),

    -- Environment: development, staging, production
    `environment` LowCardinality(String),

    -- Project identifier for multi-tenancy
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
ALTER TABLE aletheia.logs ADD INDEX IF NOT EXISTS idx_trace_id trace_id TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for span lookups
ALTER TABLE aletheia.logs ADD INDEX IF NOT EXISTS idx_span_id span_id TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for error fingerprint lookups (critical for error grouping)
ALTER TABLE aletheia.logs ADD INDEX IF NOT EXISTS idx_error_fingerprint error_fingerprint TYPE bloom_filter(0.01) GRANULARITY 1;

-- Index for DB system filtering
ALTER TABLE aletheia.logs ADD INDEX IF NOT EXISTS idx_db_system db_system TYPE bloom_filter(0.1) GRANULARITY 1;

-- Index for full-text search on body
ALTER TABLE aletheia.logs ADD INDEX IF NOT EXISTS idx_body_tokens body TYPE tokenbf_v1(10240, 3, 0) GRANULARITY 4;

-- =============================================================================
-- TABLE: error_groups
-- Grouped errors for Sentry-like error tracking (Phase 2)
-- =============================================================================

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

-- =============================================================================
-- TABLE: alerts (Phase 3)
-- Alert configurations
-- =============================================================================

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

-- =============================================================================
-- TABLE: anomalies (Phase 3)
-- Detected anomalies history
-- =============================================================================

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

-- =============================================================================
-- TABLE: metrics_hourly (Optional)
-- Pre-aggregated metrics for dashboard performance
-- =============================================================================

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

-- =============================================================================
-- MATERIALIZED VIEW: Real-time error counts
-- =============================================================================

CREATE MATERIALIZED VIEW IF NOT EXISTS aletheia.mv_error_counts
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

-- =============================================================================
-- KAFKA ENGINE TABLE: Real-time log ingestion from Redpanda
-- =============================================================================

CREATE TABLE IF NOT EXISTS aletheia.logs_kafka
(
    `timestamp` DateTime64(3),
    `trace_id` String,
    `span_id` String,
    `parent_span_id` Nullable(String),
    `service_name` String,
    `level` String,
    `log_type` String,
    `body` String,
    `attributes` String,  -- JSON string, will be parsed
    `http_method` Nullable(String),
    `http_url` Nullable(String),
    `http_status_code` Nullable(UInt16),
    `http_duration_ms` Nullable(UInt32),
    `http_request_body` Nullable(String),
    `http_response_body` Nullable(String),
    `db_system` Nullable(String),
    `db_name` Nullable(String),
    `db_operation` Nullable(String),
    `db_statement` Nullable(String),
    `db_duration_ms` Nullable(UInt32),
    `error_type` Nullable(String),
    `error_message` Nullable(String),
    `error_stack` Nullable(String),
    `error_fingerprint` Nullable(String),
    `error_handled` Nullable(Bool),
    `host` String,
    `environment` String,
    `project_id` String
)
ENGINE = Kafka
SETTINGS
    kafka_broker_list = 'redpanda:9092',
    kafka_topic_list = 'aletheia.logs',
    kafka_group_name = 'clickhouse_consumer',
    kafka_format = 'JSONEachRow',
    kafka_num_consumers = 1,
    kafka_skip_broken_messages = 10;

-- Materialized view to move data from Kafka to main logs table
CREATE MATERIALIZED VIEW IF NOT EXISTS aletheia.logs_kafka_mv TO aletheia.logs AS
SELECT
    timestamp,
    trace_id,
    span_id,
    parent_span_id,
    service_name,
    level,
    log_type,
    body,
    JSONExtract(attributes, 'Map(String, String)') AS attributes,
    http_method,
    http_url,
    http_status_code,
    http_duration_ms,
    http_request_body,
    http_response_body,
    db_system,
    db_name,
    db_operation,
    db_statement,
    db_duration_ms,
    error_type,
    error_message,
    error_stack,
    error_fingerprint,
    error_handled,
    host,
    environment,
    project_id,
    now64(3) AS ingested_at
FROM aletheia.logs_kafka;

-- =============================================================================
-- INITIAL DATA: Create Kafka topic via ClickHouse (optional)
-- Note: Topic will be auto-created by Redpanda when first message is sent
-- =============================================================================

-- Log successful initialization
SELECT 'Aletheia database initialized successfully!' AS message;
