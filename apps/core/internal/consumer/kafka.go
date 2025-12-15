// Package consumer handles Kafka message consumption.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aletheia/core/internal/config"
	"github.com/aletheia/core/internal/ingester"
	"github.com/aletheia/core/internal/models"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// KafkaConsumer consumes log messages from Kafka.
type KafkaConsumer struct {
	reader   *kafka.Reader
	ingester *ingester.ClickHouseIngester
	logger   *zap.SugaredLogger
}

// NewKafkaConsumer creates a new Kafka consumer.
func NewKafkaConsumer(ctx context.Context, cfg *config.Config, ingester *ingester.ClickHouseIngester, logger *zap.SugaredLogger) (*KafkaConsumer, error) {
	brokers := strings.Split(cfg.KafkaBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          cfg.KafkaTopic,
		GroupID:        cfg.KafkaGroupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		MaxWait:        time.Second,
		StartOffset:    kafka.LastOffset,
		CommitInterval: time.Second,
		Logger:         kafka.LoggerFunc(func(format string, args ...interface{}) {
			logger.Debugf(format, args...)
		}),
		ErrorLogger: kafka.LoggerFunc(func(format string, args ...interface{}) {
			logger.Errorf(format, args...)
		}),
	})

	return &KafkaConsumer{
		reader:   reader,
		ingester: ingester,
		logger:   logger,
	}, nil
}

// Start begins consuming messages from Kafka.
func (c *KafkaConsumer) Start(ctx context.Context) error {
	c.logger.Info("Starting Kafka consumer")

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Stopping Kafka consumer")
			return c.reader.Close()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return nil // Context cancelled
				}
				c.logger.Errorw("Failed to fetch message", "error", err)
				time.Sleep(time.Second)
				continue
			}

			// Parse message
			var entry models.LogEntry
			if err := json.Unmarshal(msg.Value, &entry); err != nil {
				c.logger.Errorw("Failed to unmarshal message",
					"error", err,
					"offset", msg.Offset,
					"partition", msg.Partition,
				)
				// Commit the message even if parsing fails to avoid getting stuck
				c.reader.CommitMessages(ctx, msg)
				continue
			}

			c.logger.Debugw("Received log entry",
				"trace_id", entry.TraceID,
				"service", entry.ServiceName,
				"level", entry.Level,
			)

			// Add to batch ingester
			c.ingester.Add(entry)

			// Commit the message
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				c.logger.Errorw("Failed to commit message", "error", err)
			}
		}
	}
}

// IsHealthy checks if the Kafka consumer is connected.
func (c *KafkaConsumer) IsHealthy() bool {
	// Check if we can get stats from the reader
	stats := c.reader.Stats()
	return stats.Dials > 0 || stats.Messages > 0
}

// Close closes the Kafka consumer.
func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
