package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func listCompanies(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		companies, err := s.ListCompanies(c.Context())
		if err != nil {
			return respondInternalError(c, err, "failed to list companies")
		}
		if companies == nil {
			companies = []Company{}
		}
		return c.JSON(companies)
	}
}

func getCompany(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid company id")
		}

		company, err := s.GetCompany(c.Context(), id)
		if err == ErrNotFound {
			return respondError(c, fiber.StatusNotFound, "company not found")
		}
		if err != nil {
			return respondInternalError(c, err, "failed to get company")
		}

		return c.JSON(company)
	}
}
