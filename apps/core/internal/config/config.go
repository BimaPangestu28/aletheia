// Package config handles configuration management for the Core service.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all configuration values for the Core service.
type Config struct {
	// Server configuration
	Host string
	Port int

	// Kafka configuration
	KafkaBrokers string
	KafkaTopic   string
	KafkaGroupID string

	// ClickHouse configuration
	ClickHouseHost     string
	ClickHousePort     int
	ClickHouseDatabase string
	ClickHouseUser     string
	ClickHousePassword string

	// Batch configuration
	BatchSize    int
	BatchTimeout int // in seconds

	// CORS configuration
	CORSOrigins []string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	port, err := strconv.Atoi(getEnv("CORE_PORT", "8081"))
	if err != nil {
		return nil, fmt.Errorf("invalid CORE_PORT: %w", err)
	}

	clickhousePort, err := strconv.Atoi(getEnv("CLICKHOUSE_PORT", "9000"))
	if err != nil {
		return nil, fmt.Errorf("invalid CLICKHOUSE_PORT: %w", err)
	}

	batchSize, err := strconv.Atoi(getEnv("BATCH_SIZE", "1000"))
	if err != nil {
		return nil, fmt.Errorf("invalid BATCH_SIZE: %w", err)
	}

	batchTimeout, err := strconv.Atoi(getEnv("BATCH_TIMEOUT", "5"))
	if err != nil {
		return nil, fmt.Errorf("invalid BATCH_TIMEOUT: %w", err)
	}

	corsOrigins := strings.Split(getEnv("CORS_ORIGINS", "*"), ",")
	for i := range corsOrigins {
		corsOrigins[i] = strings.TrimSpace(corsOrigins[i])
	}

	return &Config{
		Host:               getEnv("CORE_HOST", "0.0.0.0"),
		Port:               port,
		KafkaBrokers:       getEnv("KAFKA_BROKERS", "localhost:19092"),
		KafkaTopic:         getEnv("KAFKA_TOPIC", "aletheia.logs"),
		KafkaGroupID:       getEnv("KAFKA_GROUP_ID", "aletheia-core"),
		ClickHouseHost:     getEnv("CLICKHOUSE_HOST", "localhost"),
		ClickHousePort:     clickhousePort,
		ClickHouseDatabase: getEnv("CLICKHOUSE_DATABASE", "aletheia"),
		ClickHouseUser:     getEnv("CLICKHOUSE_USER", "aletheia"),
		ClickHousePassword: getEnv("CLICKHOUSE_PASSWORD", "aletheia_password"),
		BatchSize:          batchSize,
		BatchTimeout:       batchTimeout,
		CORSOrigins:        corsOrigins,
	}, nil
}

// ServerAddr returns the full server address.
func (c *Config) ServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// ClickHouseAddr returns the ClickHouse address.
func (c *Config) ClickHouseAddr() string {
	return fmt.Sprintf("%s:%d", c.ClickHouseHost, c.ClickHousePort)
}

// getEnv returns the value of an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
