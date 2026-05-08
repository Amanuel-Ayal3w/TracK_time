package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// DomainSummary represents aggregated time for a domain.
type DomainSummary struct {
	Domain        string
	TotalDuration int
}

// getTodaySummaries queries the database for today's domain summaries.
func getTodaySummaries(db *sql.DB) ([]DomainSummary, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT domain, SUM(duration) AS total_duration
		FROM activity_events
		WHERE recorded_at >= $1 AND recorded_at < $2
		GROUP BY domain
		ORDER BY total_duration DESC
	`

	rows, err := db.Query(query, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []DomainSummary
	for rows.Next() {
		var s DomainSummary
		if err := rows.Scan(&s.Domain, &s.TotalDuration); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}

	return summaries, rows.Err()
}

// formatDuration converts seconds into a human-readable "Xh Ym" string.
func formatDuration(seconds int) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// formatDailyReport creates a formatted Telegram message from domain summaries.
func formatDailyReport(summaries []DomainSummary) string {
	now := time.Now()
	dateStr := now.Format("Jan 2")

	if len(summaries) == 0 {
		return fmt.Sprintf("📊 *Today's Summary — %s*\n\nNo activity tracked today.", dateStr)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📊 *Today's Summary — %s*\n", dateStr))
	sb.WriteString("──────────────────────────\n")

	totalSeconds := 0
	for _, s := range summaries {
		duration := formatDuration(s.TotalDuration)
		sb.WriteString(fmt.Sprintf("%-20s %s\n", s.Domain, duration))
		totalSeconds += s.TotalDuration
	}

	sb.WriteString("──────────────────────────\n")
	sb.WriteString(fmt.Sprintf("Total tracked: %s", formatDuration(totalSeconds)))

	return sb.String()
}
