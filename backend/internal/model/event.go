package model

import "time"

// ActivityEvent represents a single browser activity tracking event.
type ActivityEvent struct {
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	Title      string    `json:"title"`
	Domain     string    `json:"domain"`
	Duration   int       `json:"duration"`
	RecordedAt time.Time `json:"recorded_at"`
}

// EventRequest represents the incoming JSON payload from the extension.
type EventRequest struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
}

// DomainSummary represents aggregated time spent on a domain for reporting.
type DomainSummary struct {
	Domain        string `json:"domain"`
	TotalDuration int    `json:"total_duration"`
}
