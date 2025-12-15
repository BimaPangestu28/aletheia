// Package main is the entry point for the Aletheia Core service.
// Core is responsible for consuming logs from Kafka, storing them in ClickHouse,
// and providing REST API endpoints for log querying and real-time streaming.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/aletheia/core/internal/api"
	"github.com/aletheia/core/internal/config"
	"github.com/aletheia/core/internal/consumer"
	"github.com/aletheia/core/internal/ingester"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	if os.Getenv("LOG_LEVEL") == "debug" {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()

	sugar := logger.Sugar()
	sugar.Info("Starting Aletheia Core")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		sugar.Fatalf("Failed to load configuration: %v", err)
	}
	sugar.Infow("Configuration loaded",
		"host", cfg.Host,
		"port", cfg.Port,
		"kafka_brokers", cfg.KafkaBrokers,
	)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize ClickHouse ingester
	clickhouseIngester, err := ingester.NewClickHouseIngester(ctx, cfg, sugar)
	if err != nil {
		sugar.Fatalf("Failed to initialize ClickHouse ingester: %v", err)
	}
	defer clickhouseIngester.Close()
	sugar.Info("ClickHouse ingester initialized")

	// Initialize Kafka consumer
	kafkaConsumer, err := consumer.NewKafkaConsumer(ctx, cfg, clickhouseIngester, sugar)
	if err != nil {
		sugar.Fatalf("Failed to initialize Kafka consumer: %v", err)
	}
	sugar.Info("Kafka consumer initialized")

	// Start Kafka consumer in background
	go func() {
		if err := kafkaConsumer.Start(ctx); err != nil {
			sugar.Errorf("Kafka consumer error: %v", err)
		}
	}()

	// Initialize and start API server
	server := api.NewServer(cfg, clickhouseIngester, sugar)

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		sugar.Info("Received shutdown signal, initiating graceful shutdown")
		cancel()

		if err := server.Shutdown(); err != nil {
			sugar.Errorf("Server shutdown error: %v", err)
		}
	}()

	// Start API server (blocking)
	sugar.Infow("Starting API server",
		"address", cfg.ServerAddr(),
	)
	if err := server.Start(); err != nil {
		sugar.Fatalf("Server error: %v", err)
	}

	sugar.Info("Core shutdown complete")
}
