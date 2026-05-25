package config

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr     string
	LogLevel     slog.Level
	TopMaxN      int
	Window       time.Duration
	Bucket       time.Duration
	TopRefresh   time.Duration
	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string
	StoplistInit []string
}

func Load() (Config, error) {
	level, err := parseLogLevel(getEnv("LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}

	topMaxN, err := getEnvInt("TOP_MAX_N", 100)
	if err != nil {
		return Config{}, err
	}
	windowSeconds, err := getEnvInt("WINDOW_SECONDS", 300)
	if err != nil {
		return Config{}, err
	}
	bucketSeconds, err := getEnvInt("BUCKET_SECONDS", 10)
	if err != nil {
		return Config{}, err
	}
	refreshSeconds, err := getEnvInt("TOP_REFRESH_SECONDS", 1)
	if err != nil {
		return Config{}, err
	}

	brokers := splitCSV(getEnv("KAFKA_BROKERS", "localhost:9092"))
	if len(brokers) == 0 {
		return Config{}, fmt.Errorf("KAFKA_BROKERS is empty")
	}

	topic := strings.TrimSpace(getEnv("KAFKA_TOPIC", "search.events"))
	if topic == "" {
		return Config{}, fmt.Errorf("KAFKA_TOPIC is empty")
	}

	groupID := strings.TrimSpace(getEnv("KAFKA_GROUP_ID", "trends-svc"))
	if groupID == "" {
		return Config{}, fmt.Errorf("KAFKA_GROUP_ID is empty")
	}

	stoplistInit := splitCSV(getEnv("STOPLIST_INITIAL", ""))

	return Config{
		HTTPAddr:     getEnv("HTTP_ADDR", ":8080"),
		LogLevel:     level,
		TopMaxN:      topMaxN,
		Window:       time.Duration(windowSeconds) * time.Second,
		Bucket:       time.Duration(bucketSeconds) * time.Second,
		TopRefresh:   time.Duration(refreshSeconds) * time.Second,
		KafkaBrokers: brokers,
		KafkaTopic:   topic,
		KafkaGroupID: groupID,
		StoplistInit: stoplistInit,
	}, nil
}

func MustLoad() Config {
	cfg, err := Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}
	return cfg
}

func getEnv(key, def string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return def
	}
	return val
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		result = append(result, trimmed)
	}
	return result
}

func getEnvInt(key string, def int) (int, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return def, nil
	}
	parsed, err := strconv.Atoi(val)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid %s: %q", key, val)
	}
	return parsed, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info", "":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid LOG_LEVEL: %q", raw)
	}
}
