//! Sentinel - High-performance log collector for Aletheia
//!
//! Sentinel is the entry point for all log data in the Aletheia platform.
//! It receives logs via HTTP, validates them, and forwards them to Redpanda
//! for processing by the Core service.

mod config;
mod error;
mod handlers;
mod middleware;
mod models;
mod producer;
mod server;

use anyhow::Result;
use tracing::info;
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt, EnvFilter};

#[tokio::main]
async fn main() -> Result<()> {
    // Load environment variables from .env file
    dotenvy::dotenv().ok();

    // Initialize tracing/logging
    init_tracing();

    info!("Starting Sentinel - Aletheia Log Collector");

    // Load configuration
    let config = config::Config::load()?;
    info!(
        host = %config.host,
        port = %config.port,
        "Configuration loaded"
    );

    // Initialize Kafka producer
    let producer = producer::KafkaProducer::new(&config).await?;
    info!(
        brokers = %config.kafka_brokers,
        topic = %config.kafka_topic,
        "Kafka producer initialized"
    );

    // Create and run HTTP server
    let server = server::Server::new(config, producer);
    server.run().await?;

    Ok(())
}

/// Initialize the tracing subscriber for structured logging
fn init_tracing() {
    let env_filter = EnvFilter::try_from_default_env()
        .unwrap_or_else(|_| EnvFilter::new("info,sentinel=debug,tower_http=debug"));

    let fmt_layer = tracing_subscriber::fmt::layer()
        .with_target(true)
        .with_thread_ids(true)
        .with_file(true)
        .with_line_number(true);

    tracing_subscriber::registry()
        .with(env_filter)
        .with(fmt_layer)
        .init();
}
