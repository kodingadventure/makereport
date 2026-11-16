package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func listInvoices(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		skip, _ := strconv.Atoi(c.Query("skip", "0"))
		limit, _ := strconv.Atoi(c.Query("limit", "20"))

		invoices, total, err := s.ListInvoices(c.Context(), ListParams{Skip: skip, Limit: limit})
		if err != nil {
			return respondInternalError(c, err, "failed to list invoices")
		}
		if invoices == nil {
			invoices = []Invoice{}
		}
		return c.JSON(fiber.Map{
			"total": total,
			"items": invoices,
		})
	}
}

func createInvoice(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req CreateInvoiceRequest
		if err := c.Bind().JSON(&req); err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid request body")
		}

		if req.CompanyID == 0 {
			return respondError(c, fiber.StatusBadRequest, "company_id is required")
		}
		if req.Date == "" {
			return respondError(c, fiber.StatusBadRequest, "date is required")
		}
		if req.DueDate == "" {
			return respondError(c, fiber.StatusBadRequest, "due_date is required")
		}

		inv, err := s.CreateInvoice(c.Context(), req)
		if err != nil {
			return respondInternalError(c, err, "failed to create invoice")
		}

		return c.Status(fiber.StatusCreated).JSON(inv)
	}
}

func getInvoice(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid invoice id")
		}

		inv, err := s.GetInvoice(c.Context(), id)
		if err == ErrNotFound {
			return respondError(c, fiber.StatusNotFound, "invoice not found")
		}
		if err != nil {
			return respondInternalError(c, err, "failed to get invoice")
		}

		return c.JSON(inv)
	}
}

func updateInvoice(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid invoice id")
		}

		var req UpdateInvoiceRequest
		if err := c.Bind().JSON(&req); err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid request body")
		}

		if req.CompanyID == 0 {
			return respondError(c, fiber.StatusBadRequest, "company_id is required")
		}
		if req.Number == "" {
			return respondError(c, fiber.StatusBadRequest, "number is required")
		}
		if req.Date == "" {
			return respondError(c, fiber.StatusBadRequest, "date is required")
		}
		if req.DueDate == "" {
			return respondError(c, fiber.StatusBadRequest, "due_date is required")
		}
		if req.Status == "" {
			return respondError(c, fiber.StatusBadRequest, "status is required")
		}

		inv, err := s.UpdateInvoice(c.Context(), id, req)
		if err == ErrNotFound {
			return respondError(c, fiber.StatusNotFound, "invoice not found")
		}
		if err != nil {
			return respondInternalError(c, err, "failed to update invoice")
		}

		return c.JSON(inv)
	}
}

func deleteInvoice(s *Store) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return respondError(c, fiber.StatusBadRequest, "invalid invoice id")
		}

		err = s.DeleteInvoice(c.Context(), id)
		if err == ErrNotFound {
			return respondError(c, fiber.StatusNotFound, "invoice not found")
		}
		if err != nil {
			return respondInternalError(c, err, "failed to delete invoice")
		}

		return c.SendStatus(fiber.StatusNoContent)
	}
}
