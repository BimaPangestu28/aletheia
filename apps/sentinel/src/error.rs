//! Error types for Sentinel
//!
//! Defines custom error types that map to appropriate HTTP responses.

use axum::{
    http::StatusCode,
    response::{IntoResponse, Response},
    Json,
};
use serde_json::json;
use thiserror::Error;

/// Application-level errors
#[derive(Error, Debug)]
pub enum AppError {
    /// Invalid or missing API key
    #[error("Invalid API key")]
    InvalidApiKey,

    /// Missing API key header
    #[error("Missing API key")]
    MissingApiKey,

    /// Project not found or inactive
    #[error("Project not found")]
    ProjectNotFound,

    /// Validation error
    #[error("Validation error: {0}")]
    Validation(String),

    /// Kafka producer error
    #[error("Failed to send message: {0}")]
    KafkaError(String),

    /// Internal server error
    #[error("Internal server error: {0}")]
    Internal(String),
}

impl IntoResponse for AppError {
    fn into_response(self) -> Response {
        let (status, code, message) = match &self {
            AppError::InvalidApiKey => (StatusCode::UNAUTHORIZED, "INVALID_API_KEY", self.to_string()),
            AppError::MissingApiKey => (StatusCode::UNAUTHORIZED, "MISSING_API_KEY", self.to_string()),
            AppError::ProjectNotFound => (StatusCode::FORBIDDEN, "PROJECT_NOT_FOUND", self.to_string()),
            AppError::Validation(msg) => (StatusCode::BAD_REQUEST, "VALIDATION_ERROR", msg.clone()),
            AppError::KafkaError(msg) => (StatusCode::SERVICE_UNAVAILABLE, "KAFKA_ERROR", msg.clone()),
            AppError::Internal(msg) => (StatusCode::INTERNAL_SERVER_ERROR, "INTERNAL_ERROR", msg.clone()),
        };

        let body = json!({
            "error": {
                "code": code,
                "message": message
            }
        });

        (status, Json(body)).into_response()
    }
}

/// Result type alias for Sentinel operations
pub type Result<T> = std::result::Result<T, AppError>;
