package handlers

import "github.com/gofiber/fiber/v3"

// RegisterRoutes mounts all example API routes on the given Fiber app.
func RegisterRoutes(app *fiber.App, s *Store) {
	api := app.Group("/api")

	api.Get("/invoices", listInvoices(s))
	api.Post("/invoices", createInvoice(s))
	api.Get("/invoices/:id", getInvoice(s))
	api.Put("/invoices/:id", updateInvoice(s))
	api.Delete("/invoices/:id", deleteInvoice(s))

	api.Get("/companies", listCompanies(s))
	api.Get("/companies/:id", getCompany(s))

	api.Get("/payments", listPayments(s))
}
