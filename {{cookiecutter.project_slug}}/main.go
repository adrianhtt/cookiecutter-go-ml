package main

import (
	"log"

	"{{ cookiecutter.project_slug }}/internal/config"
	"{{ cookiecutter.project_slug }}/internal/handler"
	"{{ cookiecutter.project_slug }}/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

// NewApp wires routes so tests can build the app without starting a listener.
func NewApp(cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "{{ cookiecutter.project_name }}"})
	h := handler.New(cfg)
	app.Get("/health", h.Health)
	app.Get("/ready", h.Ready)
	app.Post("/predict", middleware.RequireToken(cfg.APIToken), h.Predict)
	return app
}

func main() {
	cfg := config.Load()
	app := NewApp(cfg)
	log.Fatal(app.Listen(":" + cfg.Port))
}
