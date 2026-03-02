package handler

import "github.com/gofiber/fiber/v2"

type HTTPHandler struct {
	uc UsecaseInterface
}

func NewHTTPHandler(uc UsecaseInterface) *HTTPHandler {
	return &HTTPHandler{
		uc: uc,
	}
}

type UsecaseInterface interface {
}

func (h *HTTPHandler) Register(app *fiber.App) {
	api := app.Group("/v1")

	api.Get("/health", h.HealthCheck)
}
