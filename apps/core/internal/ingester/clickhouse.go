// Package ingester handles data ingestion into ClickHouse.
package ingester

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/aletheia/core/internal/config"
	"github.com/aletheia/core/internal/models"
	"go.uber.org/zap"
)

// ClickHouseIngester handles batch insertion of logs into ClickHouse.
type ClickHouseIngester struct {
	conn         driver.Conn
	cfg          *config.Config
	logger       *zap.SugaredLogger
	batch        []models.LogEntry
	batchMutex   sync.Mutex
	flushTimer   *time.Timer
	flushChan    chan struct{}
	doneChan     chan struct{}
}

// NewClickHouseIngester creates a new ClickHouse ingester.
func NewClickHouseIngester(ctx context.Context, cfg *config.Config, logger *zap.SugaredLogger) (*ClickHouseIngester, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.ClickHouseAddr()},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouseDatabase,
			Username: cfg.ClickHouseUser,
			Password: cfg.ClickHousePassword,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout:     10 * time.Second,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	// Test connection
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	ingester := &ClickHouseIngester{
		conn:      conn,
		cfg:       cfg,
		logger:    logger,
		batch:     make([]models.LogEntry, 0, cfg.BatchSize),
		flushChan: make(chan struct{}, 1),
		doneChan:  make(chan struct{}),
	}

	// Start background flush worker
	go ingester.flushWorker(ctx)

	return ingester, nil
}

// Add adds a log entry to the batch.
func (i *ClickHouseIngester) Add(entry models.LogEntry) {
	i.batchMutex.Lock()
	defer i.batchMutex.Unlock()

	i.batch = append(i.batch, entry)

	// Trigger flush if batch is full
	if len(i.batch) >= i.cfg.BatchSize {
		select {
		case i.flushChan <- struct{}{}:
		default:
		}
	}
}

// flushWorker periodically flushes the batch.
func (i *ClickHouseIngester) flushWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(i.cfg.BatchTimeout) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Final flush before shutdown
			i.flush(context.Background())
			close(i.doneChan)
			return
		case <-ticker.C:
			i.flush(ctx)
		case <-i.flushChan:
			i.flush(ctx)
		}
	}
}

// flush writes the batch to ClickHouse.
func (i *ClickHouseIngester) flush(ctx context.Context) {
	i.batchMutex.Lock()
	if len(i.batch) == 0 {
		i.batchMutex.Unlock()
		return
	}

	// Take the batch and reset
	batch := i.batch
	i.batch = make([]models.LogEntry, 0, i.cfg.BatchSize)
	i.batchMutex.Unlock()

	i.logger.Debugw("Flushing batch to ClickHouse", "size", len(batch))

	// Prepare batch insert
	batchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	clickhouseBatch, err := i.conn.PrepareBatch(batchCtx, `
		INSERT INTO logs (
			timestamp, trace_id, span_id, parent_span_id,
			service_name, level, log_type, body, attributes,
			http_method, http_url, http_status_code, http_duration_ms,
			http_request_body, http_response_body,
			db_system, db_name, db_operation, db_statement, db_duration_ms,
			error_type, error_message, error_stack, error_fingerprint, error_handled,
			host, environment, project_id
		)
	`)
	if err != nil {
		i.logger.Errorw("Failed to prepare batch", "error", err)
		return
	}

	for _, entry := range batch {
		err := clickhouseBatch.Append(
			entry.Timestamp,
			entry.TraceID,
			entry.SpanID,
			entry.ParentSpanID,
			entry.ServiceName,
			entry.Level,
			entry.LogType,
			entry.Body,
			entry.Attributes,
			entry.HTTPMethod,
			entry.HTTPURL,
			entry.HTTPStatusCode,
			entry.HTTPDurationMS,
			entry.HTTPRequestBody,
			entry.HTTPResponseBody,
			entry.DBSystem,
			entry.DBName,
			entry.DBOperation,
			entry.DBStatement,
			entry.DBDurationMS,
			entry.ErrorType,
			entry.ErrorMessage,
			entry.ErrorStack,
			entry.ErrorFingerprint,
			entry.ErrorHandled,
			entry.Host,
			entry.Environment,
			entry.ProjectID,
		)
		if err != nil {
			i.logger.Errorw("Failed to append to batch", "error", err)
		}
	}

	if err := clickhouseBatch.Send(); err != nil {
		i.logger.Errorw("Failed to send batch", "error", err)
		return
	}

	i.logger.Infow("Batch flushed successfully", "count", len(batch))
}

// Query executes a query and returns log entries.
func (i *ClickHouseIngester) Query(ctx context.Context, params models.LogQueryParams) ([]models.LogResponse, int64, error) {
	// Build query
	query := `
		SELECT
			timestamp, trace_id, span_id, parent_span_id,
			service_name, level, log_type, body, attributes,
			http_method, http_url, http_status_code, http_duration_ms,
			db_system, db_operation, db_duration_ms,
			error_type, error_message,
			host, environment
		FROM logs
		WHERE 1=1
	`
	countQuery := "SELECT count() FROM logs WHERE 1=1"
	args := make([]interface{}, 0)

	// Add filters
	if params.ProjectID != "" {
		query += " AND project_id = ?"
		countQuery += " AND project_id = ?"
		args = append(args, params.ProjectID)
	}
	if params.ServiceName != "" {
		query += " AND service_name = ?"
		countQuery += " AND service_name = ?"
		args = append(args, params.ServiceName)
	}
	if params.Level != "" {
		query += " AND level = ?"
		countQuery += " AND level = ?"
		args = append(args, params.Level)
	}
	if params.LogType != "" {
		query += " AND log_type = ?"
		countQuery += " AND log_type = ?"
		args = append(args, params.LogType)
	}
	if params.TraceID != "" {
		query += " AND trace_id = ?"
		countQuery += " AND trace_id = ?"
		args = append(args, params.TraceID)
	}
	if !params.From.IsZero() {
		query += " AND timestamp >= ?"
		countQuery += " AND timestamp >= ?"
		args = append(args, params.From)
	}
	if !params.To.IsZero() {
		query += " AND timestamp <= ?"
		countQuery += " AND timestamp <= ?"
		args = append(args, params.To)
	}
	if params.Search != "" {
		query += " AND body LIKE ?"
		countQuery += " AND body LIKE ?"
		args = append(args, "%"+params.Search+"%")
	}

	// Get total count
	var total int64
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	row := i.conn.QueryRow(ctx, countQuery, countArgs...)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to get count: %w", err)
	}

	// Add ordering and pagination
	query += " ORDER BY timestamp DESC"
	if params.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", params.Limit)
	} else {
		query += " LIMIT 100"
	}
	if params.Offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", params.Offset)
	}

	// Execute query
	rows, err := i.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query logs: %w", err)
	}
	defer rows.Close()

	var logs []models.LogResponse
	for rows.Next() {
		var log models.LogResponse
		var attributesJSON string

		err := rows.Scan(
			&log.Timestamp,
			&log.TraceID,
			&log.SpanID,
			&log.ParentSpanID,
			&log.ServiceName,
			&log.Level,
			&log.LogType,
			&log.Body,
			&attributesJSON,
			&log.HTTPMethod,
			&log.HTTPURL,
			&log.HTTPStatusCode,
			&log.HTTPDurationMS,
			&log.DBSystem,
			&log.DBOperation,
			&log.DBDurationMS,
			&log.ErrorType,
			&log.ErrorMessage,
			&log.Host,
			&log.Environment,
		)
		if err != nil {
			i.logger.Errorw("Failed to scan row", "error", err)
			continue
		}

		// Parse attributes JSON
		log.Attributes = make(map[string]string)
		if attributesJSON != "" {
			json.Unmarshal([]byte(attributesJSON), &log.Attributes)
		}

		logs = append(logs, log)
	}

	return logs, total, nil
}

// GetMetrics retrieves dashboard metrics.
func (i *ClickHouseIngester) GetMetrics(ctx context.Context, projectID string, from, to time.Time) (*models.MetricsResponse, error) {
	// Get log volume by level
	volumeQuery := `
		SELECT level, count() as cnt
		FROM logs
		WHERE project_id = ? AND timestamp >= ? AND timestamp <= ?
		GROUP BY level
	`
	rows, err := i.conn.Query(ctx, volumeQuery, projectID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query volume: %w", err)
	}
	defer rows.Close()

	byLevel := make(map[string]int64)
	var total int64
	for rows.Next() {
		var level string
		var count int64
		if err := rows.Scan(&level, &count); err != nil {
			continue
		}
		byLevel[level] = count
		total += count
	}

	// Calculate error rate
	errorCount := byLevel["ERROR"] + byLevel["FATAL"]
	var errorRate float64
	if total > 0 {
		errorRate = float64(errorCount) / float64(total)
	}

	// Get top services
	servicesQuery := `
		SELECT
			service_name,
			count() as log_count,
			countIf(level IN ('ERROR', 'FATAL')) as error_count
		FROM logs
		WHERE project_id = ? AND timestamp >= ? AND timestamp <= ?
		GROUP BY service_name
		ORDER BY log_count DESC
		LIMIT 10
	`
	serviceRows, err := i.conn.Query(ctx, servicesQuery, projectID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query services: %w", err)
	}
	defer serviceRows.Close()

	var topServices []models.ServiceMetrics
	for serviceRows.Next() {
		var svc models.ServiceMetrics
		if err := serviceRows.Scan(&svc.ServiceName, &svc.LogCount, &svc.ErrorCount); err != nil {
			continue
		}
		if svc.LogCount > 0 {
			svc.ErrorRate = float64(svc.ErrorCount) / float64(svc.LogCount)
		}
		topServices = append(topServices, svc)
	}

	return &models.MetricsResponse{
		ErrorRate: errorRate,
		LogVolume: models.LogVolumeMetrics{
			Total:   total,
			ByLevel: byLevel,
		},
		TopServices: topServices,
	}, nil
}

// IsHealthy checks if ClickHouse connection is healthy.
func (i *ClickHouseIngester) IsHealthy(ctx context.Context) bool {
	return i.conn.Ping(ctx) == nil
}

// Close closes the ClickHouse connection.
func (i *ClickHouseIngester) Close() error {
	<-i.doneChan
	return i.conn.Close()
}
