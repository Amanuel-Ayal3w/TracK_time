package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Amanuel-Ayal3w/TracK_time/backend/internal/model"
	"github.com/Amanuel-Ayal3w/TracK_time/backend/internal/service"
)

// EventHandler handles HTTP requests for activity events.
type EventHandler struct {
	svc *service.EventService
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(svc *service.EventService) *EventHandler {
	return &EventHandler{svc: svc}
}

// CreateEvent handles POST /events requests.
func (h *EventHandler) CreateEvent(c *fiber.Ctx) error {
	var req model.EventRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.svc.CreateEvent(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
	})
}
