//! Kafka producer for Sentinel
//!
//! Handles message production to Redpanda/Kafka with batching and error handling.

use crate::config::Config;
use crate::error::{AppError, Result};
use crate::models::InternalLogMessage;
use rdkafka::config::ClientConfig;
use rdkafka::producer::{FutureProducer, FutureRecord};
use std::sync::Arc;
use std::time::Duration;
use tracing::{debug, error, info, warn};

/// Kafka producer wrapper
#[derive(Clone)]
pub struct KafkaProducer {
    producer: Arc<FutureProducer>,
    topic: String,
}

impl KafkaProducer {
    /// Create a new Kafka producer
    pub async fn new(config: &Config) -> anyhow::Result<Self> {
        info!(
            brokers = %config.kafka_brokers,
            topic = %config.kafka_topic,
            "Initializing Kafka producer"
        );

        let producer: FutureProducer = ClientConfig::new()
            .set("bootstrap.servers", &config.kafka_brokers)
            .set("message.timeout.ms", "5000")
            .set("queue.buffering.max.messages", config.batch_size.to_string())
            .set("queue.buffering.max.ms", config.batch_linger_ms.to_string())
            .set("compression.type", "lz4")
            .set("acks", "1") // Wait for leader acknowledgment
            .set("retries", "3")
            .set("retry.backoff.ms", "100")
            .create()?;

        // Test connection by checking metadata
        match producer.client().fetch_metadata(None, Duration::from_secs(5)) {
            Ok(metadata) => {
                info!(
                    broker_count = metadata.brokers().len(),
                    "Successfully connected to Kafka"
                );
            }
            Err(e) => {
                warn!(
                    error = %e,
                    "Could not fetch Kafka metadata, producer may not be ready"
                );
            }
        }

        Ok(Self {
            producer: Arc::new(producer),
            topic: config.kafka_topic.clone(),
        })
    }

    /// Send a single log message to Kafka
    pub async fn send(&self, message: InternalLogMessage) -> Result<()> {
        let payload = serde_json::to_string(&message)
            .map_err(|e| AppError::Internal(format!("Failed to serialize message: {}", e)))?;

        // Use trace_id as the partition key for ordering
        let key = message.trace_id.clone();

        debug!(
            trace_id = %key,
            service = %message.service_name,
            level = %message.level,
            "Sending log message to Kafka"
        );

        let record = FutureRecord::to(&self.topic)
            .payload(&payload)
            .key(&key);

        match self.producer.send(record, Duration::from_secs(5)).await {
            Ok((partition, offset)) => {
                debug!(
                    partition = partition,
                    offset = offset,
                    "Message sent successfully"
                );
                Ok(())
            }
            Err((e, _)) => {
                error!(error = %e, "Failed to send message to Kafka");
                Err(AppError::KafkaError(e.to_string()))
            }
        }
    }

    /// Send multiple log messages to Kafka
    pub async fn send_batch(&self, messages: Vec<InternalLogMessage>) -> Result<usize> {
        let mut sent_count = 0;
        let mut futures = Vec::with_capacity(messages.len());

        for message in messages {
            let payload = serde_json::to_string(&message)
                .map_err(|e| AppError::Internal(format!("Failed to serialize message: {}", e)))?;

            let key = message.trace_id.clone();

            let record = FutureRecord::to(&self.topic)
                .payload(&payload)
                .key(&key);

            futures.push(self.producer.send(record, Duration::from_secs(5)));
        }

        // Wait for all futures to complete
        for future in futures {
            match future.await {
                Ok(_) => sent_count += 1,
                Err((e, _)) => {
                    error!(error = %e, "Failed to send message in batch");
                }
            }
        }

        debug!(
            sent = sent_count,
            "Batch send completed"
        );

        Ok(sent_count)
    }

    /// Check if the producer is connected and healthy
    pub fn is_healthy(&self) -> bool {
        match self.producer.client().fetch_metadata(None, Duration::from_secs(2)) {
            Ok(metadata) => !metadata.brokers().is_empty(),
            Err(_) => false,
        }
    }
}
