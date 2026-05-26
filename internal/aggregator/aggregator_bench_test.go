package aggregator

import (
	"fmt"
	"testing"
	"time"

	"wb_test/internal/benchdata"
)

func BenchmarkAggregatorAdd(b *testing.B) {
	profiles := benchdata.Profiles()
	for _, profile := range profiles {
		for _, mode := range benchdata.QueryModes(profile) {
			label := fmt.Sprintf("profile/%s/mode/%s", profile.Name, mode.Name)
			b.Run(label, func(b *testing.B) {
				if testing.Short() && benchdata.IsHeavyProfile(profile) {
					b.Skip("skip heavy profile in short mode")
				}
				agg, err := New(profile.Window, profile.Bucket)
				if err != nil {
					b.Fatalf("New() error = %v", err)
				}
				rng := benchdata.NewRand()
				queries := benchdata.GenerateQueries(mode.Queries)
				users := benchdata.GenerateUsers(profile.Users)
				start := benchdata.BaseTime()
				events := benchdata.GenerateEvents(rng, profile.Events, users, queries, start, time.Second)
				if len(events) == 0 {
					b.Skip("no events")
				}

				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					evt := events[i%len(events)]
					agg.AddAt(evt.Query, evt.Timestamp, evt.Timestamp)
				}
			})
		}
	}
}

func BenchmarkAggregatorComputeTop(b *testing.B) {
	profiles := benchdata.Profiles()
	limits := benchdata.TopLimits()

	for _, profile := range profiles {
		for _, mode := range benchdata.QueryModes(profile) {
			for _, limit := range limits {
				label := fmt.Sprintf("profile/%s/mode/%s/n/%d", profile.Name, mode.Name, limit)
				b.Run(label, func(b *testing.B) {
					if testing.Short() && benchdata.IsHeavyProfile(profile) {
						b.Skip("skip heavy profile in short mode")
					}
					agg, err := New(profile.Window, profile.Bucket)
					if err != nil {
						b.Fatalf("New() error = %v", err)
					}
					rng := benchdata.NewRand()
					queries := benchdata.GenerateQueries(mode.Queries)
					users := benchdata.GenerateUsers(profile.Users)
					now := benchdata.BaseTime()
					step := profile.Window / time.Duration(benchdata.MaxInt(1, profile.Events))
					if step <= 0 {
						step = time.Nanosecond
					}
					start := now.Add(-profile.Window / 2)
					events := benchdata.GenerateEvents(rng, profile.Events, users, queries, start, step)
					for _, evt := range events {
						agg.AddAt(evt.Query, evt.Timestamp, now)
					}

					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						_ = agg.ComputeTopAt(limit, now)
					}
				})
			}
		}
	}
}

func BenchmarkAggregatorAddParallel(b *testing.B) {
	profiles := benchdata.Profiles()
	for _, profile := range profiles {
		for _, mode := range benchdata.QueryModes(profile) {
			label := fmt.Sprintf("profile/%s/mode/%s", profile.Name, mode.Name)
			b.Run(label, func(b *testing.B) {
				if testing.Short() && benchdata.IsHeavyProfile(profile) {
					b.Skip("skip heavy profile in short mode")
				}
				agg, err := New(profile.Window, profile.Bucket)
				if err != nil {
					b.Fatalf("New() error = %v", err)
				}
				rng := benchdata.NewRand()
				queries := benchdata.GenerateQueries(mode.Queries)
				users := benchdata.GenerateUsers(profile.Users)
				now := benchdata.BaseTime()
				step := profile.Window / time.Duration(benchdata.MaxInt(1, profile.Events))
				if step <= 0 {
					step = time.Nanosecond
				}
				start := now.Add(-profile.Window)
				events := benchdata.GenerateEvents(rng, profile.Events, users, queries, start, step)
				if len(events) == 0 {
					b.Skip("no events")
				}

				b.ReportAllocs()
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					idx := 0
					for pb.Next() {
						evt := events[idx%len(events)]
						agg.AddAt(evt.Query, evt.Timestamp, evt.Timestamp)
						idx++
					}
				})
			})
		}
	}
}
