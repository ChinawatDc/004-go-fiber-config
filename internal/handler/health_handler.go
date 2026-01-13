package handler

import (
	"github.com/ChinawatDc/004-go-fiber-config/internal/config"
	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
		"app":    config.Cfg.App.Name,
		"debug":  config.Cfg.App.Debug,
	})
}
