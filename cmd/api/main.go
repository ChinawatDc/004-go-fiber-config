package main

import (
	"fmt"
	"log"

	"github.com/ChinawatDc/004-go-fiber-config/internal/config"
	"github.com/ChinawatDc/004-go-fiber-config/internal/route"
	"github.com/ChinawatDc/004-go-fiber-config/internal/server"
)

func main() {
	config.Load()

	app := server.NewFiber()
	route.RegisterRoutes(app)

	port := config.Cfg.App.Port
	log.Printf("🚀 %s running on :%d\n", config.Cfg.App.Name, port)

	if err := app.Listen(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatal(err)
	}
}
