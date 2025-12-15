//! Configuration management for Sentinel
//!
//! Loads configuration from environment variables with sensible defaults.

use anyhow::{Context, Result};
use std::env;

/// Sentinel configuration
#[derive(Debug, Clone)]
pub struct Config {
    /// Host to bind the HTTP server to
    pub host: String,

    /// Port to bind the HTTP server to
    pub port: u16,

    /// Kafka/Redpanda broker addresses
    pub kafka_brokers: String,

    /// Kafka topic for log messages
    pub kafka_topic: String,

    /// ClickHouse URL for API key validation
    pub clickhouse_url: String,

    /// ClickHouse database name
    pub clickhouse_database: String,

    /// ClickHouse username
    pub clickhouse_user: String,

    /// ClickHouse password
    pub clickhouse_password: String,

    /// Maximum batch size for Kafka producer
    pub batch_size: usize,

    /// Batch linger time in milliseconds
    pub batch_linger_ms: u64,

    /// Enable API key validation (can be disabled for testing)
    pub enable_auth: bool,

    /// CORS allowed origins
    pub cors_origins: Vec<String>,
}

impl Config {
    /// Load configuration from environment variables
    pub fn load() -> Result<Self> {
        Ok(Self {
            host: env::var("SENTINEL_HOST").unwrap_or_else(|_| "0.0.0.0".to_string()),
            port: env::var("SENTINEL_PORT")
                .unwrap_or_else(|_| "3000".to_string())
                .parse()
                .context("Invalid SENTINEL_PORT")?,
            kafka_brokers: env::var("KAFKA_BROKERS")
                .unwrap_or_else(|_| "localhost:19092".to_string()),
            kafka_topic: env::var("KAFKA_TOPIC")
                .unwrap_or_else(|_| "aletheia.logs".to_string()),
            clickhouse_url: env::var("CLICKHOUSE_URL")
                .unwrap_or_else(|_| "http://localhost:8123".to_string()),
            clickhouse_database: env::var("CLICKHOUSE_DATABASE")
                .unwrap_or_else(|_| "aletheia".to_string()),
            clickhouse_user: env::var("CLICKHOUSE_USER")
                .unwrap_or_else(|_| "aletheia".to_string()),
            clickhouse_password: env::var("CLICKHOUSE_PASSWORD")
                .unwrap_or_else(|_| "aletheia_password".to_string()),
            batch_size: env::var("KAFKA_BATCH_SIZE")
                .unwrap_or_else(|_| "1000".to_string())
                .parse()
                .context("Invalid KAFKA_BATCH_SIZE")?,
            batch_linger_ms: env::var("KAFKA_BATCH_LINGER_MS")
                .unwrap_or_else(|_| "5".to_string())
                .parse()
                .context("Invalid KAFKA_BATCH_LINGER_MS")?,
            enable_auth: env::var("ENABLE_AUTH")
                .unwrap_or_else(|_| "true".to_string())
                .parse()
                .unwrap_or(true),
            cors_origins: env::var("CORS_ORIGINS")
                .unwrap_or_else(|_| "*".to_string())
                .split(',')
                .map(|s| s.trim().to_string())
                .collect(),
        })
    }

    /// Get the full server address
    pub fn server_addr(&self) -> String {
        format!("{}:{}", self.host, self.port)
    }
}
