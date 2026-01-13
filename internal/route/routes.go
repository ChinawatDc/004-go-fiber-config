package route

import (
	"github.com/ChinawatDc/004-go-fiber-config/internal/handler"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App) {
	h := handler.NewHealthHandler()

	app.Get("/health", h.Health)
}
