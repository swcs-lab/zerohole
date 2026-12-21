package server

import (
	"io/fs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/swcs/swcs-zerohole/server/config"
	"github.com/swcs/swcs-zerohole/server/handler"
	"github.com/swcs/swcs-zerohole/server/router"
	"github.com/swcs/swcs-zerohole/server/service"
)

// New is the composition root: it wires concrete implementations into the
// interfaces each layer asks for.
func New(cfg config.Config, static fs.FS, db service.Pinger) *fiber.App {
	app := fiber.New()
	app.Use(logger.New())

	api := app.Group("/api")
	api.Get("/health", handler.NewHealthHandler(service.NewHealth(cfg.ServiceName, db)).Check)
	api.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	})

	router.Static(app, static)
	return app
}
