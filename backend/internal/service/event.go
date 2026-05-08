package service

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/Amanuel-Ayal3w/TracK_time/backend/internal/model"
	"github.com/Amanuel-Ayal3w/TracK_time/backend/internal/repository"
)

// EventService handles business logic for activity events.
type EventService struct {
	repo *repository.EventRepository
}

// NewEventService creates a new EventService.
func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

// skipSchemes are URL schemes that should not be tracked.
var skipSchemes = []string{"chrome://", "chrome-extension://", "about:", "edge://", "moz-extension://"}

// CreateEvent validates and stores a new activity event.
func (s *EventService) CreateEvent(req model.EventRequest) error {
	if req.URL == "" {
		return fmt.Errorf("url is required")
	}

	if req.Duration <= 0 || req.Duration > 120 {
		return fmt.Errorf("invalid duration")
	}

	for _, scheme := range skipSchemes {
		if strings.HasPrefix(req.URL, scheme) {
			return fmt.Errorf("skipped url scheme")
		}
	}

	parsedURL, err := url.Parse(req.URL)
	if err != nil || parsedURL.Host == "" {
		return fmt.Errorf("invalid url")
	}

	domain := parsedURL.Hostname()

	return s.repo.InsertEvent(req.URL, req.Title, domain, req.Duration)
}
