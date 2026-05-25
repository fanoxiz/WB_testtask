package domain

import "time"

type Event struct {
	EventID   string    `json:"event_id,omitempty"`
	Query     string    `json:"query"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
