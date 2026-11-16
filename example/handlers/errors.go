package handlers

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

type apiError struct {
	Error string `json:"error"`
}

func respondError(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(apiError{Error: msg})
}

func respondInternalError(c fiber.Ctx, err error, msg string) error {
	log.Printf("internal error: %v", err)
	return c.Status(fiber.StatusInternalServerError).JSON(apiError{Error: msg})
}
