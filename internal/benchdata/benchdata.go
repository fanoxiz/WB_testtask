package benchdata

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"wb_test/internal/domain"
)

type Profile struct {
	Name    string
	Events  int
	Users   int
	Queries int
	Window  time.Duration
	Bucket  time.Duration
}

type QueryMode struct {
	Name    string
	Queries int
}

func Profiles() []Profile {
	base := []Profile{
		{
			Name:    "S_10s",
			Events:  1000,
			Users:   50,
			Queries: 100,
			Window:  5 * time.Minute,
			Bucket:  10 * time.Second,
		},
		{
			Name:    "M_10s",
			Events:  100000,
			Users:   5000,
			Queries: 10000,
			Window:  5 * time.Minute,
			Bucket:  10 * time.Second,
		},
		{
			Name:    "L_10s",
			Events:  1000000,
			Users:   50000,
			Queries: 100000,
			Window:  5 * time.Minute,
			Bucket:  10 * time.Second,
		},
	}

	result := make([]Profile, 0, len(base)*2)
	for _, p := range base {
		result = append(result, p)
		alt := p
		alt.Bucket = time.Second
		alt.Name = p.Name[:1] + "_1s"
		result = append(result, alt)
	}

	return result
}

func QueryModes(profile Profile) []QueryMode {
	return []QueryMode{
		{Name: "low", Queries: MinInt(10, profile.Queries)},
		{Name: "high", Queries: profile.Queries},
	}
}

func TopLimits() []int {
	return []int{10, 50, 100}
}

func SnapshotSizes() []int {
	return []int{1000, 5000, 10000}
}

func IsHeavyProfile(profile Profile) bool {
	return strings.HasPrefix(profile.Name, "L_")
}

func BaseTime() time.Time {
	return time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
}

func NewRand() *rand.Rand {
	return rand.New(rand.NewSource(42))
}

func GenerateQueries(count int) []string {
	if count <= 0 {
		return nil
	}
	items := make([]string, count)
	for i := range items {
		items[i] = fmt.Sprintf("q%06d", i)
	}
	return items
}

func GenerateUsers(count int) []string {
	if count <= 0 {
		return nil
	}
	items := make([]string, count)
	for i := range items {
		items[i] = fmt.Sprintf("u_%d", i)
	}
	return items
}

func GenerateEvents(rng *rand.Rand, total int, users, queries []string, start time.Time, step time.Duration) []domain.Event {
	if total <= 0 || len(users) == 0 || len(queries) == 0 {
		return nil
	}
	if rng == nil {
		rng = NewRand()
	}
	if step <= 0 {
		step = time.Nanosecond
	}

	events := make([]domain.Event, total)
	for i := 0; i < total; i++ {
		events[i] = domain.Event{
			Query:     queries[rng.Intn(len(queries))],
			UserID:    users[rng.Intn(len(users))],
			Timestamp: start.Add(time.Duration(i) * step),
		}
	}
	return events
}

func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
