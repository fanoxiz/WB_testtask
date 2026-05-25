package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"wb_test/internal/aggregator"
	"wb_test/internal/domain"
)

const (
	defaultMinBytes  = 1e3
	defaultMaxBytes  = 1e6
	readErrorBackoff = time.Second
)

type Config struct {
	Brokers  []string
	Topic    string
	GroupID  string
	MinBytes int
	MaxBytes int
}

type Deduper interface {
	AllowAt(userID, query string, eventTime, now time.Time) bool
}

type Consumer struct {
	reader *kafka.Reader
	agg    *aggregator.Aggregator
	dedup  Deduper
	logger *slog.Logger
}

func New(cfg Config, agg *aggregator.Aggregator, deduper Deduper, logger *slog.Logger) (*Consumer, error) {
	if agg == nil {
		return nil, errors.New("aggregator is nil")
	}
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("brokers is empty")
	}
	if cfg.Topic == "" {
		return nil, errors.New("topic is empty")
	}
	if cfg.GroupID == "" {
		return nil, errors.New("group id is empty")
	}
	if cfg.MinBytes <= 0 {
		cfg.MinBytes = defaultMinBytes
	}
	if cfg.MaxBytes <= 0 {
		cfg.MaxBytes = defaultMaxBytes
	}
	if logger == nil {
		logger = slog.Default()
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.Topic,
		GroupID:  cfg.GroupID,
		MinBytes: cfg.MinBytes,
		MaxBytes: cfg.MaxBytes,
	})

	return &Consumer{
		reader: reader,
		agg:    agg,
		dedup:  deduper,
		logger: logger,
	}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil ||
				errors.Is(err, context.Canceled) ||
				errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			c.logger.Error("kafka read failed", "err", err)
			time.Sleep(readErrorBackoff)
			continue
		}
		if err := c.handleMessage(msg); err != nil {
			c.logger.Warn("kafka message skipped", "err", err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

func (c *Consumer) handleMessage(msg kafka.Message) error {
	var evt domain.Event
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		return err
	}

	query := domain.NormalizeQuery(evt.Query)
	if query == "" {
		return errors.New("empty query")
	}

	now := time.Now()
	eventTime := evt.Timestamp
	if eventTime.IsZero() {
		if !msg.Time.IsZero() {
			eventTime = msg.Time
		} else {
			eventTime = now
		}
	}

	if c.dedup != nil {
		if !c.dedup.AllowAt(evt.UserID, query, eventTime, now) {
			return nil
		}
	}

	c.agg.AddAt(query, eventTime, now)
	return nil
}
