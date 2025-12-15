//! Data models for Sentinel
//!
//! Defines the structures for log ingestion requests and responses.

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use uuid::Uuid;
use validator::Validate;

/// Log level enumeration
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "UPPERCASE")]
pub enum LogLevel {
    Debug,
    Info,
    Warn,
    Error,
    Fatal,
}

impl Default for LogLevel {
    fn default() -> Self {
        LogLevel::Info
    }
}

impl std::fmt::Display for LogLevel {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            LogLevel::Debug => write!(f, "DEBUG"),
            LogLevel::Info => write!(f, "INFO"),
            LogLevel::Warn => write!(f, "WARN"),
            LogLevel::Error => write!(f, "ERROR"),
            LogLevel::Fatal => write!(f, "FATAL"),
        }
    }
}

/// Log type enumeration (OpenTelemetry-aligned)
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
#[serde(rename_all = "snake_case")]
pub enum LogType {
    /// Incoming HTTP request received
    #[serde(rename = "http.server.request")]
    HttpServerRequest,
    /// Outgoing HTTP response sent
    #[serde(rename = "http.server.response")]
    HttpServerResponse,
    /// Outgoing HTTP call to external service
    #[serde(rename = "http.client.request")]
    HttpClientRequest,
    /// Response received from external service
    #[serde(rename = "http.client.response")]
    HttpClientResponse,
    /// Database query execution
    #[serde(rename = "db.query")]
    DbQuery,
    /// Error/exception occurred
    #[serde(rename = "error")]
    Error,
    /// Manual log from application code
    #[default]
    #[serde(rename = "manual")]
    Manual,
}

impl std::fmt::Display for LogType {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            LogType::HttpServerRequest => write!(f, "http.server.request"),
            LogType::HttpServerResponse => write!(f, "http.server.response"),
            LogType::HttpClientRequest => write!(f, "http.client.request"),
            LogType::HttpClientResponse => write!(f, "http.client.response"),
            LogType::DbQuery => write!(f, "db.query"),
            LogType::Error => write!(f, "error"),
            LogType::Manual => write!(f, "manual"),
        }
    }
}

/// Single log entry for ingestion
#[derive(Debug, Clone, Serialize, Deserialize, Validate)]
pub struct LogEntry {
    /// Timestamp of the log event (defaults to current time if not provided)
    #[serde(default = "Utc::now")]
    pub timestamp: DateTime<Utc>,

    /// W3C Trace ID (32 hex chars, will be generated if not provided)
    #[serde(default = "generate_trace_id")]
    pub trace_id: String,

    /// W3C Span ID (16 hex chars, will be generated if not provided)
    #[serde(default = "generate_span_id")]
    pub span_id: String,

    /// Parent span ID (null for root span)
    pub parent_span_id: Option<String>,

    /// Name of the service sending the log
    #[validate(length(min = 1, max = 256))]
    pub service_name: String,

    /// Log severity level
    #[serde(default)]
    pub level: LogLevel,

    /// Log type (OpenTelemetry-aligned)
    #[serde(default)]
    pub log_type: LogType,

    /// Log message body
    #[validate(length(min = 1, max = 65536))]
    pub body: String,

    /// Custom attributes/metadata
    #[serde(default)]
    pub attributes: HashMap<String, String>,

    // HTTP instrumentation fields
    pub http_method: Option<String>,
    pub http_url: Option<String>,
    pub http_status_code: Option<u16>,
    pub http_duration_ms: Option<u32>,
    pub http_request_body: Option<String>,
    pub http_response_body: Option<String>,

    // Database instrumentation fields
    pub db_system: Option<String>,
    pub db_name: Option<String>,
    pub db_operation: Option<String>,
    pub db_statement: Option<String>,
    pub db_duration_ms: Option<u32>,

    // Error tracking fields
    pub error_type: Option<String>,
    pub error_message: Option<String>,
    pub error_stack: Option<String>,
    pub error_fingerprint: Option<String>,
    pub error_handled: Option<bool>,

    /// Hostname of the sending machine
    #[serde(default = "default_host")]
    pub host: String,

    /// Environment (development, staging, production)
    #[serde(default = "default_environment")]
    pub environment: String,
}

/// Generate a new trace ID (32 hex characters)
fn generate_trace_id() -> String {
    format!("{:032x}", Uuid::new_v4().as_u128())
}

/// Generate a new span ID (16 hex characters)
fn generate_span_id() -> String {
    format!("{:016x}", Uuid::new_v4().as_u128() >> 64)
}

/// Default hostname
fn default_host() -> String {
    "unknown".to_string()
}

/// Default environment
fn default_environment() -> String {
    "development".to_string()
}

/// Request body for single log ingestion
#[derive(Debug, Clone, Serialize, Deserialize, Validate)]
pub struct IngestRequest {
    #[serde(flatten)]
    #[validate]
    pub log: LogEntry,
}

/// Request body for batch log ingestion
#[derive(Debug, Clone, Serialize, Deserialize, Validate)]
pub struct BatchIngestRequest {
    #[validate]
    #[validate(length(min = 1, max = 1000))]
    pub logs: Vec<LogEntry>,
}

/// Response for successful ingestion
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct IngestResponse {
    pub success: bool,
    pub trace_id: String,
    pub span_id: String,
    pub message: String,
}

/// Response for batch ingestion
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BatchIngestResponse {
    pub success: bool,
    pub accepted: usize,
    pub message: String,
}

/// Internal log message (includes project_id)
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InternalLogMessage {
    pub timestamp: DateTime<Utc>,
    pub trace_id: String,
    pub span_id: String,
    pub parent_span_id: Option<String>,
    pub service_name: String,
    pub level: String,
    pub log_type: String,
    pub body: String,
    pub attributes: String, // JSON string
    pub http_method: Option<String>,
    pub http_url: Option<String>,
    pub http_status_code: Option<u16>,
    pub http_duration_ms: Option<u32>,
    pub http_request_body: Option<String>,
    pub http_response_body: Option<String>,
    pub db_system: Option<String>,
    pub db_name: Option<String>,
    pub db_operation: Option<String>,
    pub db_statement: Option<String>,
    pub db_duration_ms: Option<u32>,
    pub error_type: Option<String>,
    pub error_message: Option<String>,
    pub error_stack: Option<String>,
    pub error_fingerprint: Option<String>,
    pub error_handled: Option<bool>,
    pub host: String,
    pub environment: String,
    pub project_id: String,
}

impl InternalLogMessage {
    /// Create an internal log message from a log entry and project ID
    pub fn from_entry(entry: LogEntry, project_id: String) -> Self {
        Self {
            timestamp: entry.timestamp,
            trace_id: entry.trace_id,
            span_id: entry.span_id,
            parent_span_id: entry.parent_span_id,
            service_name: entry.service_name,
            level: entry.level.to_string(),
            log_type: entry.log_type.to_string(),
            body: entry.body,
            attributes: serde_json::to_string(&entry.attributes).unwrap_or_default(),
            http_method: entry.http_method,
            http_url: entry.http_url,
            http_status_code: entry.http_status_code,
            http_duration_ms: entry.http_duration_ms,
            http_request_body: entry.http_request_body,
            http_response_body: entry.http_response_body,
            db_system: entry.db_system,
            db_name: entry.db_name,
            db_operation: entry.db_operation,
            db_statement: entry.db_statement,
            db_duration_ms: entry.db_duration_ms,
            error_type: entry.error_type,
            error_message: entry.error_message,
            error_stack: entry.error_stack,
            error_fingerprint: entry.error_fingerprint,
            error_handled: entry.error_handled,
            host: entry.host,
            environment: entry.environment,
            project_id,
        }
    }
}

/// Health check response
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HealthResponse {
    pub status: String,
    pub version: String,
    pub kafka_connected: bool,
}
