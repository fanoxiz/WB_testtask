package main

import (
	contextPkg "context"
	cryptoRand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	mathRand "math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"

	"wb_test/internal/domain"
)

const (
	defaultCount    = 100
	defaultUsers    = 50
	defaultSessions = 20
)

func main() {
	brokers := flag.String("brokers", getEnv("KAFKA_BROKERS", "localhost:29092"), "comma-separated Kafka brokers")
	topic := flag.String("topic", getEnv("KAFKA_TOPIC", "search.events"), "Kafka topic")
	count := flag.Int("count", getEnvInt("COUNT", defaultCount), "number of events to send")
	interval := flag.Duration("interval", getEnvDuration("INTERVAL", 50*time.Millisecond), "delay between events")
	users := flag.Int("users", getEnvInt("USERS", defaultUsers), "number of unique users")
	sessions := flag.Int("sessions", getEnvInt("SESSIONS", defaultSessions), "number of unique sessions")
	queries := flag.String("queries", getEnv("QUERIES", ""), "comma-separated queries (optional)")
	flag.Parse()

	if *count <= 0 {
		log.Fatal("count must be positive")
	}
	if *interval < 0 {
		log.Fatal("interval must be >= 0")
	}

	brokerList := splitCSV(*brokers)
	if len(brokerList) == 0 {
		log.Fatal("brokers list is empty")
	}
	if strings.TrimSpace(*topic) == "" {
		log.Fatal("topic is empty")
	}

	queryList := defaultQueries()
	if raw := strings.TrimSpace(*queries); raw != "" {
		queryList = splitCSV(raw)
	}
	if len(queryList) == 0 {
		log.Fatal("queries list is empty")
	}

	rng := mathRand.New(mathRand.NewSource(time.Now().UnixNano()))
	writer := kafka.Writer{
		Addr:     kafka.TCP(brokerList...),
		Topic:    *topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer func() {
		if err := writer.Close(); err != nil {
			log.Printf("writer close error: %v", err)
		}
	}()

	ctx := contextPkg.Background()
	for i := 0; i < *count; i++ {
		evt := domain.Event{
			EventID:   newID(),
			Query:     queryList[rng.Intn(len(queryList))],
			UserID:    fmt.Sprintf("u_%d", rng.Intn(max(1, *users))),
			SessionID: fmt.Sprintf("s_%d", rng.Intn(max(1, *sessions))),
			Timestamp: time.Now().UTC(),
		}

		payload, err := json.Marshal(evt)
		if err != nil {
			log.Fatalf("marshal error: %v", err)
		}

		err = writer.WriteMessages(ctx, kafka.Message{Value: payload, Time: evt.Timestamp})
		if err != nil {
			log.Fatalf("write error: %v", err)
		}

		if *interval > 0 {
			time.Sleep(*interval)
		}
	}

	log.Printf("sent %d events to %s", *count, *topic)
}

func defaultQueries() []string {
	return []string{
		"Oneplus 10 Pro",
		"wireless headphones",
		"running shoes",
		"laptop stand",
		"air fryer",
		"coffee beans",
		"gaming mouse",
		"usb c hub",
		"water bottle",
		"smart watch",
	}
}

func newID() string {
	buf := make([]byte, 16)
	if _, err := cryptoRand.Read(buf); err != nil {
		return fmt.Sprintf("id_%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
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

func getEnv(key, def string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return def
	}
	return val
}

func getEnvInt(key string, def int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return def
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return def
	}
	return parsed
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return def
	}
	parsed, err := time.ParseDuration(val)
	if err != nil {
		return def
	}
	return parsed
}
