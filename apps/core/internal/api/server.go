// Package api provides the REST API server for Core.
package api

import (
	"context"
	"time"

	"github.com/aletheia/core/internal/config"
	"github.com/aletheia/core/internal/ingester"
	"github.com/aletheia/core/internal/models"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

const version = "0.1.0"

// Server represents the API server.
type Server struct {
	app      *fiber.App
	cfg      *config.Config
	ingester *ingester.ClickHouseIngester
	logger   *zap.SugaredLogger
}

// NewServer creates a new API server.
func NewServer(cfg *config.Config, ingester *ingester.ClickHouseIngester, log *zap.SugaredLogger) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "Aletheia Core",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		ErrorHandler: errorHandler,
	})

	server := &Server{
		app:      app,
		cfg:      cfg,
		ingester: ingester,
		logger:   log,
	}

	// Setup middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, X-API-Key",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Setup routes
	server.setupRoutes()

	return server
}

// setupRoutes configures API routes.
func (s *Server) setupRoutes() {
	// Health endpoints
	s.app.Get("/", s.handleRoot)
	s.app.Get("/health", s.handleHealth)
	s.app.Get("/ready", s.handleReady)
	s.app.Get("/live", s.handleLive)

	// API v1 routes
	v1 := s.app.Group("/api/v1")

	// Logs endpoints
	v1.Get("/logs", s.handleGetLogs)
	v1.Get("/logs/stream", websocket.New(s.handleLogsStream))

	// Metrics endpoint
	v1.Get("/metrics", s.handleGetMetrics)

	// Projects endpoints
	v1.Get("/projects", s.handleGetProjects)
	v1.Post("/projects", s.handleCreateProject)
	v1.Get("/projects/:id", s.handleGetProject)

	// Trace endpoints
	v1.Get("/traces/:traceId", s.handleGetTrace)
}

// handleRoot returns API information.
func (s *Server) handleRoot(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"name":        "Aletheia Core",
		"description": "AIOps & Observability Platform API",
		"version":     version,
		"endpoints": fiber.Map{
			"logs":     "GET /api/v1/logs",
			"stream":   "WS /api/v1/logs/stream",
			"metrics":  "GET /api/v1/metrics",
			"projects": "GET/POST /api/v1/projects",
			"traces":   "GET /api/v1/traces/:traceId",
		},
	})
}

// handleHealth returns health status.
func (s *Server) handleHealth(c *fiber.Ctx) error {
	ctx := context.Background()
	clickhouseHealthy := s.ingester.IsHealthy(ctx)

	status := "healthy"
	statusCode := fiber.StatusOK
	if !clickhouseHealthy {
		status = "degraded"
		statusCode = fiber.StatusServiceUnavailable
	}

	return c.Status(statusCode).JSON(models.HealthResponse{
		Status:              status,
		Version:             version,
		ClickHouseConnected: clickhouseHealthy,
		KafkaConnected:      true, // Kafka health is managed by consumer
	})
}

// handleReady returns readiness status.
func (s *Server) handleReady(c *fiber.Ctx) error {
	ctx := context.Background()
	if s.ingester.IsHealthy(ctx) {
		return c.SendString("ready")
	}
	return c.Status(fiber.StatusServiceUnavailable).SendString("not ready")
}

// handleLive returns liveness status.
func (s *Server) handleLive(c *fiber.Ctx) error {
	return c.SendString("alive")
}

// handleGetLogs returns logs based on query parameters.
func (s *Server) handleGetLogs(c *fiber.Ctx) error {
	params := models.LogQueryParams{
		ProjectID:   c.Query("project_id"),
		ServiceName: c.Query("service_name"),
		Level:       c.Query("level"),
		LogType:     c.Query("log_type"),
		TraceID:     c.Query("trace_id"),
		Search:      c.Query("search"),
		Limit:       c.QueryInt("limit", 100),
		Offset:      c.QueryInt("offset", 0),
	}

	// Parse time range
	if fromStr := c.Query("from"); fromStr != "" {
		if from, err := time.Parse(time.RFC3339, fromStr); err == nil {
			params.From = from
		}
	} else {
		// Default to last hour
		params.From = time.Now().Add(-time.Hour)
	}

	if toStr := c.Query("to"); toStr != "" {
		if to, err := time.Parse(time.RFC3339, toStr); err == nil {
			params.To = to
		}
	} else {
		params.To = time.Now()
	}

	ctx := context.Background()
	logs, total, err := s.ingester.Query(ctx, params)
	if err != nil {
		s.logger.Errorw("Failed to query logs", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: models.ErrorDetail{
				Code:    "QUERY_ERROR",
				Message: "Failed to query logs",
			},
		})
	}

	return c.JSON(models.LogListResponse{
		Data: logs,
		Meta: models.PaginationMeta{
			Total:  total,
			Limit:  params.Limit,
			Offset: params.Offset,
		},
	})
}

// handleLogsStream handles WebSocket connections for live log streaming.
func (s *Server) handleLogsStream(c *websocket.Conn) {
	s.logger.Info("New WebSocket connection for log streaming")
	defer c.Close()

	// This is a placeholder for live tail implementation
	// In production, this would subscribe to Kafka or use a pub/sub mechanism
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Send heartbeat
			if err := c.WriteJSON(fiber.Map{"type": "heartbeat", "timestamp": time.Now()}); err != nil {
				s.logger.Debug("WebSocket client disconnected")
				return
			}
		}
	}
}

// handleGetMetrics returns dashboard metrics.
func (s *Server) handleGetMetrics(c *fiber.Ctx) error {
	projectID := c.Query("project_id")
	if projectID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: models.ErrorDetail{
				Code:    "MISSING_PROJECT_ID",
				Message: "project_id query parameter is required",
			},
		})
	}

	// Parse time range
	var from, to time.Time
	if fromStr := c.Query("from"); fromStr != "" {
		if parsed, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = parsed
		}
	}
	if from.IsZero() {
		from = time.Now().Add(-time.Hour)
	}

	if toStr := c.Query("to"); toStr != "" {
		if parsed, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = parsed
		}
	}
	if to.IsZero() {
		to = time.Now()
	}

	ctx := context.Background()
	metrics, err := s.ingester.GetMetrics(ctx, projectID, from, to)
	if err != nil {
		s.logger.Errorw("Failed to get metrics", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: models.ErrorDetail{
				Code:    "METRICS_ERROR",
				Message: "Failed to retrieve metrics",
			},
		})
	}

	return c.JSON(metrics)
}

// handleGetProjects returns all projects.
func (s *Server) handleGetProjects(c *fiber.Ctx) error {
	// Placeholder - would query ClickHouse for projects
	return c.JSON(fiber.Map{
		"data": []fiber.Map{},
		"meta": fiber.Map{
			"total": 0,
		},
	})
}

// handleCreateProject creates a new project.
func (s *Server) handleCreateProject(c *fiber.Ctx) error {
	var req models.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: models.ErrorDetail{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request body",
			},
		})
	}

	// Placeholder - would create project in ClickHouse
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Project creation not yet implemented",
	})
}

// handleGetProject returns a specific project.
func (s *Server) handleGetProject(c *fiber.Ctx) error {
	projectID := c.Params("id")
	// Placeholder - would query ClickHouse for project
	return c.JSON(fiber.Map{
		"id":   projectID,
		"name": "Project",
	})
}

// handleGetTrace returns all logs for a specific trace.
func (s *Server) handleGetTrace(c *fiber.Ctx) error {
	traceID := c.Params("traceId")

	params := models.LogQueryParams{
		TraceID: traceID,
		Limit:   1000,
	}

	ctx := context.Background()
	logs, _, err := s.ingester.Query(ctx, params)
	if err != nil {
		s.logger.Errorw("Failed to query trace", "error", err, "trace_id", traceID)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: models.ErrorDetail{
				Code:    "QUERY_ERROR",
				Message: "Failed to query trace",
			},
		})
	}

	return c.JSON(fiber.Map{
		"trace_id": traceID,
		"spans":    logs,
		"count":    len(logs),
	})
}

// errorHandler handles Fiber errors.
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    "ERROR",
			Message: message,
		},
	})
}

// Start starts the API server.
func (s *Server) Start() error {
	return s.app.Listen(s.cfg.ServerAddr())
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}
