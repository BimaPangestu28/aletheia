//! HTTP request handlers for Sentinel
//!
//! Handles log ingestion and health check endpoints.

use axum::{
    extract::{Extension, State},
    http::StatusCode,
    response::IntoResponse,
    Json,
};
use tracing::{debug, error, info};
use validator::Validate;

use crate::error::{AppError, Result};
use crate::middleware::auth::ProjectInfo;
use crate::models::{
    BatchIngestRequest, BatchIngestResponse, HealthResponse, IngestRequest, IngestResponse,
    InternalLogMessage, LogEntry,
};
use crate::producer::KafkaProducer;

/// Application state shared across handlers
#[derive(Clone)]
pub struct AppState {
    pub producer: KafkaProducer,
}

/// Health check endpoint
///
/// GET /health
pub async fn health_check(State(state): State<AppState>) -> impl IntoResponse {
    let kafka_connected = state.producer.is_healthy();

    let response = HealthResponse {
        status: if kafka_connected { "healthy" } else { "degraded" }.to_string(),
        version: env!("CARGO_PKG_VERSION").to_string(),
        kafka_connected,
    };

    let status = if kafka_connected {
        StatusCode::OK
    } else {
        StatusCode::SERVICE_UNAVAILABLE
    };

    (status, Json(response))
}

/// Readiness probe endpoint
///
/// GET /ready
pub async fn readiness_check(State(state): State<AppState>) -> impl IntoResponse {
    if state.producer.is_healthy() {
        (StatusCode::OK, "ready")
    } else {
        (StatusCode::SERVICE_UNAVAILABLE, "not ready")
    }
}

/// Liveness probe endpoint
///
/// GET /live
pub async fn liveness_check() -> impl IntoResponse {
    (StatusCode::OK, "alive")
}

/// Single log ingestion endpoint
///
/// POST /ingest
pub async fn ingest(
    State(state): State<AppState>,
    Extension(project_info): Extension<ProjectInfo>,
    Json(payload): Json<IngestRequest>,
) -> Result<Json<IngestResponse>> {
    // Validate the log entry
    if let Err(e) = payload.log.validate() {
        return Err(AppError::Validation(e.to_string()));
    }

    let trace_id = payload.log.trace_id.clone();
    let span_id = payload.log.span_id.clone();

    debug!(
        trace_id = %trace_id,
        service = %payload.log.service_name,
        level = %payload.log.level,
        project_id = %project_info.project_id,
        "Processing single log ingestion"
    );

    // Convert to internal message with project ID
    let message = InternalLogMessage::from_entry(payload.log, project_info.project_id);

    // Send to Kafka
    state.producer.send(message).await?;

    Ok(Json(IngestResponse {
        success: true,
        trace_id,
        span_id,
        message: "Log ingested successfully".to_string(),
    }))
}

/// Batch log ingestion endpoint
///
/// POST /ingest/batch
pub async fn ingest_batch(
    State(state): State<AppState>,
    Extension(project_info): Extension<ProjectInfo>,
    Json(payload): Json<BatchIngestRequest>,
) -> Result<Json<BatchIngestResponse>> {
    // Validate the batch request
    if let Err(e) = payload.validate() {
        return Err(AppError::Validation(e.to_string()));
    }

    let batch_size = payload.logs.len();

    debug!(
        batch_size = batch_size,
        project_id = %project_info.project_id,
        "Processing batch log ingestion"
    );

    // Validate each log entry
    for log in &payload.logs {
        if let Err(e) = log.validate() {
            return Err(AppError::Validation(format!(
                "Invalid log entry: {}",
                e
            )));
        }
    }

    // Convert to internal messages
    let messages: Vec<InternalLogMessage> = payload
        .logs
        .into_iter()
        .map(|entry| InternalLogMessage::from_entry(entry, project_info.project_id.clone()))
        .collect();

    // Send batch to Kafka
    let accepted = state.producer.send_batch(messages).await?;

    info!(
        accepted = accepted,
        total = batch_size,
        project_id = %project_info.project_id,
        "Batch ingestion completed"
    );

    Ok(Json(BatchIngestResponse {
        success: accepted > 0,
        accepted,
        message: format!("{} of {} logs ingested successfully", accepted, batch_size),
    }))
}

/// Root endpoint - welcome message
///
/// GET /
pub async fn root() -> impl IntoResponse {
    Json(serde_json::json!({
        "name": "Sentinel",
        "description": "Aletheia Log Collector",
        "version": env!("CARGO_PKG_VERSION"),
        "endpoints": {
            "ingest": "POST /ingest",
            "ingest_batch": "POST /ingest/batch",
            "health": "GET /health",
            "ready": "GET /ready",
            "live": "GET /live"
        }
    }))
}
