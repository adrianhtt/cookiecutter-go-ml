package handler

import (
	"{{ cookiecutter.project_slug }}/internal/config"
	"{{ cookiecutter.project_slug }}/internal/model"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	cfg   config.Config
	model *model.Model
}

func New(cfg config.Config) *Handler {
	return &Handler{cfg: cfg, model: model.New()}
}

func (h *Handler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *Handler) Ready(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ready", "model_version": h.model.Version})
}

type PredictRequest struct {
	Features []float64 `json:"features"`
}

type PredictResponse struct {
	Prediction   float64 `json:"prediction"`
	ModelVersion string  `json:"model_version"`
}

func (h *Handler) Predict(c *fiber.Ctx) error {
	var req PredictRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	return c.JSON(PredictResponse{
		Prediction:   h.model.Predict(req.Features),
		ModelVersion: h.model.Version,
	})
}
