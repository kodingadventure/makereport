package handlers

import "github.com/gofiber/fiber/v3"

func listPayments(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		payments, err := s.ListPayments(c.Context())
		if err != nil {
			return respondInternalError(c, err, "failed to list payments")
		}
		if payments == nil {
			payments = []Payment{}
		}
		return c.JSON(payments)
	}
}
