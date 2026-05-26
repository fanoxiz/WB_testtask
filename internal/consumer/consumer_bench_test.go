package consumer

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"wb_test/internal/aggregator"
	"wb_test/internal/antifraud"
	"wb_test/internal/benchdata"
	"wb_test/internal/domain"
)

func BenchmarkConsumerHandleMessage(b *testing.B) {
	profiles := benchdata.Profiles()
	for _, profile := range profiles {
		for _, mode := range benchdata.QueryModes(profile) {
			cases := []struct {
				name string
				hit  bool
			}{
				{name: "dedup/hit", hit: true},
				{name: "dedup/miss", hit: false},
			}

			for _, c := range cases {
				label := fmt.Sprintf("profile/%s/mode/%s/%s", profile.Name, mode.Name, c.name)
				b.Run(label, func(b *testing.B) {
					if testing.Short() && benchdata.IsHeavyProfile(profile) {
						b.Skip("skip heavy profile in short mode")
					}
					agg, err := aggregator.New(profile.Window, profile.Bucket)
					if err != nil {
						b.Fatalf("New() error = %v", err)
					}
					deduper, err := antifraud.New(profile.Window, profile.Bucket)
					if err != nil {
						b.Fatalf("New() error = %v", err)
					}

					consumer := &Consumer{
						agg:    agg,
						dedup:  deduper,
						logger: slog.Default(),
					}

					now := time.Now()
					var payloads [][]byte
					if c.hit {
						queries := benchdata.GenerateQueries(benchdata.MaxInt(1, mode.Queries))
						users := benchdata.GenerateUsers(benchdata.MaxInt(1, profile.Users))
						if len(queries) == 0 || len(users) == 0 {
							b.Skip("no data")
						}
						evt := domain.Event{
							Query:     queries[0],
							UserID:    users[0],
							Timestamp: now,
						}
						data, err := json.Marshal(evt)
						if err != nil {
							b.Fatalf("marshal error: %v", err)
						}
						payloads = [][]byte{data}

						if err := consumer.handleMessage(kafka.Message{Value: payloads[0]}); err != nil {
							b.Fatalf("handleMessage error: %v", err)
						}
					} else {
						b.StopTimer()
						payloads = make([][]byte, b.N)
						bucketCount := benchdata.MaxInt(1, int(profile.Window/profile.Bucket))
						for i := 0; i < b.N; i++ {
							evt := domain.Event{
								Query:     fmt.Sprintf("q%06d", i),
								UserID:    fmt.Sprintf("u_%d", i),
								Timestamp: now.Add(-time.Duration(i%bucketCount) * profile.Bucket),
							}
							data, err := json.Marshal(evt)
							if err != nil {
								b.Fatalf("marshal error: %v", err)
							}
							payloads[i] = data
						}
						b.StartTimer()
					}

					if len(payloads) == 0 {
						b.Skip("no payloads")
					}

					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						msg := kafka.Message{Value: payloads[i%len(payloads)]}
						_ = consumer.handleMessage(msg)
					}
				})
			}
		}
	}
}
