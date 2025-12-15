//! Authentication middleware for API key validation
//!
//! Validates the X-API-Key header against stored project API keys.

use axum::{
    body::Body,
    extract::State,
    http::{Request, StatusCode},
    middleware::Next,
    response::Response,
    Json,
};
use hex;
use serde_json::json;
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;
use tracing::{debug, warn};

/// API key header name
pub const API_KEY_HEADER: &str = "X-API-Key";

/// Project information extracted from API key validation
#[derive(Debug, Clone)]
pub struct ProjectInfo {
    pub project_id: String,
    pub name: String,
}

/// Authentication layer state
#[derive(Clone)]
pub struct AuthLayer {
    /// Cache of validated API keys (hashed key -> project info)
    cache: Arc<RwLock<HashMap<String, ProjectInfo>>>,
    /// ClickHouse connection info for validation
    clickhouse_url: String,
    clickhouse_database: String,
    clickhouse_user: String,
    clickhouse_password: String,
    /// Whether authentication is enabled
    enabled: bool,
}

impl AuthLayer {
    /// Create a new authentication layer
    pub fn new(
        clickhouse_url: String,
        clickhouse_database: String,
        clickhouse_user: String,
        clickhouse_password: String,
        enabled: bool,
    ) -> Self {
        // Pre-populate cache with test key if auth is disabled
        let mut cache = HashMap::new();
        if !enabled {
            cache.insert(
                hash_api_key("ak_test_key"),
                ProjectInfo {
                    project_id: "00000000-0000-0000-0000-000000000000".to_string(),
                    name: "Test Project".to_string(),
                },
            );
        }

        Self {
            cache: Arc::new(RwLock::new(cache)),
            clickhouse_url,
            clickhouse_database,
            clickhouse_user,
            clickhouse_password,
            enabled,
        }
    }

    /// Validate an API key and return project info
    pub async fn validate_api_key(&self, api_key: &str) -> Option<ProjectInfo> {
        let hashed_key = hash_api_key(api_key);

        // Check cache first
        {
            let cache = self.cache.read().await;
            if let Some(info) = cache.get(&hashed_key) {
                debug!(project_id = %info.project_id, "API key found in cache");
                return Some(info.clone());
            }
        }

        // If auth is disabled and key not in cache, allow with default project
        if !self.enabled {
            let info = ProjectInfo {
                project_id: "00000000-0000-0000-0000-000000000000".to_string(),
                name: "Default Project".to_string(),
            };

            let mut cache = self.cache.write().await;
            cache.insert(hashed_key, info.clone());
            return Some(info);
        }

        // Query ClickHouse to validate key
        match self.query_project_by_key(&hashed_key).await {
            Some(info) => {
                // Cache the result
                let mut cache = self.cache.write().await;
                cache.insert(hashed_key, info.clone());
                Some(info)
            }
            None => {
                warn!("Invalid API key attempted");
                None
            }
        }
    }

    /// Query ClickHouse for project by hashed API key
    async fn query_project_by_key(&self, hashed_key: &str) -> Option<ProjectInfo> {
        let query = format!(
            "SELECT toString(id) as id, name FROM {}.projects WHERE api_key = '{}' AND status = 'active' LIMIT 1",
            self.clickhouse_database, hashed_key
        );

        let url = format!(
            "{}/?user={}&password={}&query={}",
            self.clickhouse_url,
            self.clickhouse_user,
            self.clickhouse_password,
            urlencoding::encode(&query)
        );

        let client = reqwest::Client::new();
        match client
            .get(&url)
            .header("Accept", "application/json")
            .send()
            .await
        {
            Ok(response) => {
                if response.status().is_success() {
                    let text = response.text().await.ok()?;
                    // Parse TSV response (id\tname\n)
                    let lines: Vec<&str> = text.trim().split('\n').collect();
                    if let Some(line) = lines.first() {
                        let parts: Vec<&str> = line.split('\t').collect();
                        if parts.len() >= 2 {
                            return Some(ProjectInfo {
                                project_id: parts[0].to_string(),
                                name: parts[1].to_string(),
                            });
                        }
                    }
                }
                None
            }
            Err(e) => {
                warn!(error = %e, "Failed to query ClickHouse for API key validation");
                None
            }
        }
    }
}

/// Hash an API key using SHA-256
fn hash_api_key(api_key: &str) -> String {
    let mut hasher = Sha256::new();
    hasher.update(api_key.as_bytes());
    hex::encode(hasher.finalize())
}

/// Authentication middleware function
pub async fn auth_middleware(
    State(auth_layer): State<AuthLayer>,
    mut request: Request<Body>,
    next: Next,
) -> Response {
    // Extract API key from header
    let api_key = request
        .headers()
        .get(API_KEY_HEADER)
        .and_then(|v| v.to_str().ok());

    match api_key {
        Some(key) => {
            // Validate the API key
            match auth_layer.validate_api_key(key).await {
                Some(project_info) => {
                    // Store project info in request extensions
                    request.extensions_mut().insert(project_info);
                    next.run(request).await
                }
                None => {
                    let body = json!({
                        "error": {
                            "code": "INVALID_API_KEY",
                            "message": "The provided API key is invalid"
                        }
                    });
                    (StatusCode::UNAUTHORIZED, Json(body)).into_response()
                }
            }
        }
        None => {
            let body = json!({
                "error": {
                    "code": "MISSING_API_KEY",
                    "message": "API key is required. Please provide X-API-Key header"
                }
            });
            (StatusCode::UNAUTHORIZED, Json(body)).into_response()
        }
    }
}

/// Extension trait to extract project info from request
pub trait RequestProjectExt {
    fn project_info(&self) -> Option<&ProjectInfo>;
}

impl<B> RequestProjectExt for Request<B> {
    fn project_info(&self) -> Option<&ProjectInfo> {
        self.extensions().get::<ProjectInfo>()
    }
}

use axum::response::IntoResponse;
