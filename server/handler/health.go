package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/swcs/swcs-zerohole/server/service"
)

// HealthChecker is the dependency the handler needs; depending on the interface
// keeps this layer decoupled from the service implementation.
type HealthChecker interface {
	Check(ctx context.Context) service.Health
}

type HealthHandler struct {
	health HealthChecker
}

func NewHealthHandler(health HealthChecker) *HealthHandler {
	return &HealthHandler{health: health}
}

func (h *HealthHandler) Check(c *fiber.Ctx) error {
	return c.JSON(h.health.Check(c.UserContext()))
}
