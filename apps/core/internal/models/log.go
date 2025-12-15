// Package models defines data structures used throughout the Core service.
package models

import (
	"time"
)

// LogEntry represents a log entry from Kafka.
type LogEntry struct {
	Timestamp       time.Time          `json:"timestamp"`
	TraceID         string             `json:"trace_id"`
	SpanID          string             `json:"span_id"`
	ParentSpanID    *string            `json:"parent_span_id"`
	ServiceName     string             `json:"service_name"`
	Level           string             `json:"level"`
	LogType         string             `json:"log_type"`
	Body            string             `json:"body"`
	Attributes      string             `json:"attributes"` // JSON string
	HTTPMethod      *string            `json:"http_method"`
	HTTPURL         *string            `json:"http_url"`
	HTTPStatusCode  *uint16            `json:"http_status_code"`
	HTTPDurationMS  *uint32            `json:"http_duration_ms"`
	HTTPRequestBody *string            `json:"http_request_body"`
	HTTPResponseBody *string           `json:"http_response_body"`
	DBSystem        *string            `json:"db_system"`
	DBName          *string            `json:"db_name"`
	DBOperation     *string            `json:"db_operation"`
	DBStatement     *string            `json:"db_statement"`
	DBDurationMS    *uint32            `json:"db_duration_ms"`
	ErrorType       *string            `json:"error_type"`
	ErrorMessage    *string            `json:"error_message"`
	ErrorStack      *string            `json:"error_stack"`
	ErrorFingerprint *string           `json:"error_fingerprint"`
	ErrorHandled    *bool              `json:"error_handled"`
	Host            string             `json:"host"`
	Environment     string             `json:"environment"`
	ProjectID       string             `json:"project_id"`
}

// LogQueryParams represents query parameters for log search.
type LogQueryParams struct {
	ProjectID   string    `query:"project_id"`
	ServiceName string    `query:"service_name"`
	Level       string    `query:"level"`
	LogType     string    `query:"log_type"`
	TraceID     string    `query:"trace_id"`
	From        time.Time `query:"from"`
	To          time.Time `query:"to"`
	Search      string    `query:"search"`
	Limit       int       `query:"limit"`
	Offset      int       `query:"offset"`
}

// LogResponse represents a log entry in API responses.
type LogResponse struct {
	Timestamp       time.Time         `json:"timestamp"`
	TraceID         string            `json:"trace_id"`
	SpanID          string            `json:"span_id"`
	ParentSpanID    *string           `json:"parent_span_id,omitempty"`
	ServiceName     string            `json:"service_name"`
	Level           string            `json:"level"`
	LogType         string            `json:"log_type"`
	Body            string            `json:"body"`
	Attributes      map[string]string `json:"attributes"`
	HTTPMethod      *string           `json:"http_method,omitempty"`
	HTTPURL         *string           `json:"http_url,omitempty"`
	HTTPStatusCode  *uint16           `json:"http_status_code,omitempty"`
	HTTPDurationMS  *uint32           `json:"http_duration_ms,omitempty"`
	DBSystem        *string           `json:"db_system,omitempty"`
	DBOperation     *string           `json:"db_operation,omitempty"`
	DBDurationMS    *uint32           `json:"db_duration_ms,omitempty"`
	ErrorType       *string           `json:"error_type,omitempty"`
	ErrorMessage    *string           `json:"error_message,omitempty"`
	Host            string            `json:"host"`
	Environment     string            `json:"environment"`
}

// LogListResponse represents a paginated list of logs.
type LogListResponse struct {
	Data  []LogResponse `json:"data"`
	Meta  PaginationMeta `json:"meta"`
}

// PaginationMeta contains pagination information.
type PaginationMeta struct {
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

// MetricsResponse represents dashboard metrics.
type MetricsResponse struct {
	ErrorRate  float64            `json:"error_rate"`
	LogVolume  LogVolumeMetrics   `json:"log_volume"`
	TopServices []ServiceMetrics  `json:"top_services"`
}

// LogVolumeMetrics represents log volume by level.
type LogVolumeMetrics struct {
	Total   int64          `json:"total"`
	ByLevel map[string]int64 `json:"by_level"`
}

// ServiceMetrics represents metrics for a service.
type ServiceMetrics struct {
	ServiceName string  `json:"service_name"`
	LogCount    int64   `json:"log_count"`
	ErrorCount  int64   `json:"error_count"`
	ErrorRate   float64 `json:"error_rate"`
}

// Project represents a project entity.
type Project struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	APIKeyPrefix  string    `json:"api_key_prefix"`
	Description   string    `json:"description"`
	RetentionDays int       `json:"retention_days"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateProjectRequest represents a request to create a project.
type CreateProjectRequest struct {
	Name          string `json:"name" validate:"required,min=1,max=256"`
	Description   string `json:"description"`
	RetentionDays int    `json:"retention_days"`
}

// CreateProjectResponse represents a response after creating a project.
type CreateProjectResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	APIKey       string    `json:"api_key"` // Only returned once on creation
	APIKeyPrefix string    `json:"api_key_prefix"`
	CreatedAt    time.Time `json:"created_at"`
}

// HealthResponse represents a health check response.
type HealthResponse struct {
	Status          string `json:"status"`
	Version         string `json:"version"`
	KafkaConnected  bool   `json:"kafka_connected"`
	ClickHouseConnected bool `json:"clickhouse_connected"`
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error details.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
