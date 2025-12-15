//! HTTP server setup for Sentinel
//!
//! Configures the Axum server with routes, middleware, and graceful shutdown.

use axum::{
    middleware,
    routing::{get, post},
    Router,
};
use std::net::SocketAddr;
use std::time::Duration;
use tokio::net::TcpListener;
use tokio::signal;
use tower_http::{
    compression::CompressionLayer,
    cors::{Any, CorsLayer},
    trace::{DefaultMakeSpan, DefaultOnResponse, TraceLayer},
};
use tracing::{info, Level};

use crate::config::Config;
use crate::handlers::{self, AppState};
use crate::middleware::auth::{auth_middleware, AuthLayer};
use crate::producer::KafkaProducer;

/// HTTP server
pub struct Server {
    config: Config,
    producer: KafkaProducer,
}

impl Server {
    /// Create a new server instance
    pub fn new(config: Config, producer: KafkaProducer) -> Self {
        Self { config, producer }
    }

    /// Run the HTTP server
    pub async fn run(self) -> anyhow::Result<()> {
        // Create authentication layer
        let auth_layer = AuthLayer::new(
            self.config.clickhouse_url.clone(),
            self.config.clickhouse_database.clone(),
            self.config.clickhouse_user.clone(),
            self.config.clickhouse_password.clone(),
            self.config.enable_auth,
        );

        // Create application state
        let app_state = AppState {
            producer: self.producer,
        };

        // Create CORS layer
        let cors = CorsLayer::new()
            .allow_origin(Any)
            .allow_methods(Any)
            .allow_headers(Any)
            .max_age(Duration::from_secs(3600));

        // Create tracing layer
        let trace_layer = TraceLayer::new_for_http()
            .make_span_with(DefaultMakeSpan::new().level(Level::INFO))
            .on_response(DefaultOnResponse::new().level(Level::INFO));

        // Build protected routes (require authentication)
        let protected_routes = Router::new()
            .route("/ingest", post(handlers::ingest))
            .route("/ingest/batch", post(handlers::ingest_batch))
            .layer(middleware::from_fn_with_state(auth_layer.clone(), auth_middleware));

        // Build public routes (no authentication required)
        let public_routes = Router::new()
            .route("/", get(handlers::root))
            .route("/health", get(handlers::health_check))
            .route("/ready", get(handlers::readiness_check))
            .route("/live", get(handlers::liveness_check));

        // Combine routes with middleware
        let app = Router::new()
            .merge(protected_routes)
            .merge(public_routes)
            .with_state(app_state)
            .layer(CompressionLayer::new())
            .layer(cors)
            .layer(trace_layer);

        // Parse server address
        let addr: SocketAddr = self.config.server_addr().parse()?;

        info!(
            host = %self.config.host,
            port = %self.config.port,
            "Starting HTTP server"
        );

        // Create TCP listener
        let listener = TcpListener::bind(addr).await?;

        info!(
            address = %addr,
            "Sentinel is ready to accept connections"
        );

        // Run server with graceful shutdown
        axum::serve(listener, app)
            .with_graceful_shutdown(shutdown_signal())
            .await?;

        info!("Server shutdown complete");

        Ok(())
    }
}

/// Wait for shutdown signal (SIGTERM or SIGINT)
async fn shutdown_signal() {
    let ctrl_c = async {
        signal::ctrl_c()
            .await
            .expect("Failed to install Ctrl+C handler");
    };

    #[cfg(unix)]
    let terminate = async {
        signal::unix::signal(signal::unix::SignalKind::terminate())
            .expect("Failed to install signal handler")
            .recv()
            .await;
    };

    #[cfg(not(unix))]
    let terminate = std::future::pending::<()>();

    tokio::select! {
        _ = ctrl_c => {
            info!("Received Ctrl+C, starting graceful shutdown");
        }
        _ = terminate => {
            info!("Received SIGTERM, starting graceful shutdown");
        }
    }
}
