package topcache

import (
	"fmt"
	"testing"
	"time"

	"wb_test/internal/aggregator"
	"wb_test/internal/benchdata"
	"wb_test/internal/stoplist"
)

func BenchmarkRefresherStoreSnapshot(b *testing.B) {
	profiles := benchdata.Profiles()
	limits := benchdata.TopLimits()
	filters := []struct {
		name    string
		enabled bool
	}{
		{name: "off", enabled: false},
		{name: "on", enabled: true},
	}

	for _, profile := range profiles {
		for _, mode := range benchdata.QueryModes(profile) {
			for _, limit := range limits {
				for _, filterMode := range filters {
					label := fmt.Sprintf("profile/%s/mode/%s/n/%d/filter/%s", profile.Name, mode.Name, limit, filterMode.name)
					b.Run(label, func(b *testing.B) {
						if testing.Short() && benchdata.IsHeavyProfile(profile) {
							b.Skip("skip heavy profile in short mode")
						}

						now := benchdata.BaseTime()
						agg, err := aggregator.NewWithClock(profile.Window, profile.Bucket, func() time.Time {
							return now
						})
						if err != nil {
							b.Fatalf("New() error = %v", err)
						}

						queries := benchdata.GenerateQueries(mode.Queries)
						users := benchdata.GenerateUsers(profile.Users)
						if len(queries) == 0 || len(users) == 0 {
							b.Skip("no data")
						}

						rng := benchdata.NewRand()
						step := profile.Window / time.Duration(benchdata.MaxInt(1, profile.Events))
						if step <= 0 {
							step = time.Nanosecond
						}
						start := now.Add(-profile.Window)
						events := benchdata.GenerateEvents(rng, profile.Events, users, queries, start, step)
						if len(events) == 0 {
							b.Skip("no events")
						}
						for _, evt := range events {
							agg.AddAt(evt.Query, evt.Timestamp, now)
						}

						cache, err := New(limit)
						if err != nil {
							b.Fatalf("New() error = %v", err)
						}

						var filter Filter
						if filterMode.enabled {
							words := make([]string, 0, benchdata.MaxInt(1, len(queries)/10))
							for i := 0; i < len(queries); i += 10 {
								words = append(words, queries[i])
							}
							filter = stoplist.New(words)
						}

						b.ReportAllocs()
						b.ResetTimer()
						for i := 0; i < b.N; i++ {
							storeSnapshot(agg, cache, filter)
						}
					})
				}
			}
		}
	}
}
