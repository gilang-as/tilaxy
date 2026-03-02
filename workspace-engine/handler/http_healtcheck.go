package handler

import "github.com/gofiber/fiber/v2"

func (h *HTTPHandler) HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"error_code": 0,
		"message":    "OK",
	})
}
