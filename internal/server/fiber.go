package server

import (
	"github.com/ChinawatDc/004-go-fiber-config/internal/config"
	"github.com/gofiber/fiber/v2"
)

func NewFiber() *fiber.App {
	cfg := config.Cfg

	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
		Prefork: cfg.Server.Prefork,
	})

	return app
}
