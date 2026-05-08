package repository

import (
	"database/sql"
	"time"

	"github.com/Amanuel-Ayal3w/TracK_time/backend/internal/model"
)

// EventRepository handles database operations for activity events.
type EventRepository struct {
	db *sql.DB
}

// NewEventRepository creates a new EventRepository.
func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// InsertEvent inserts a new activity event into the database.
func (r *EventRepository) InsertEvent(url, title, domain string, duration int) error {
	query := `
		INSERT INTO activity_events (url, title, domain, duration, recorded_at)
		VALUES ($1, $2, $3, $4, NOW())
	`
	_, err := r.db.Exec(query, url, title, domain, duration)
	return err
}

// GetTopDomainsByDay returns the top domains by total duration for a given date.
func (r *EventRepository) GetTopDomainsByDay(date time.Time) ([]model.DomainSummary, error) {
	query := `
		SELECT domain, SUM(duration) AS total_duration
		FROM activity_events
		WHERE recorded_at >= $1 AND recorded_at < $2
		GROUP BY domain
		ORDER BY total_duration DESC
	`

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	rows, err := r.db.Query(query, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []model.DomainSummary
	for rows.Next() {
		var s model.DomainSummary
		if err := rows.Scan(&s.Domain, &s.TotalDuration); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}

	return summaries, rows.Err()
}
