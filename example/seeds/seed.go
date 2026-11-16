// Package seeds provides example data for the invoicing application.
package seeds

import (
	"database/sql"
	"fmt"
)

// Run clears all tables and inserts minimal example data.
// It is idempotent — safe to call multiple times.
func Run(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}

	if err := clearTables(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	companyIDs, err := seedCompanies(tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	invoiceIDs, err := seedInvoices(tx, companyIDs)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := seedPayments(tx, invoiceIDs); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

func clearTables(tx *sql.Tx) error {
	for _, table := range []string{"payments", "invoice_lines", "invoices", "companies"} {
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			return fmt.Errorf("clear %s: %w", table, err)
		}
	}
	return nil
}

func seedCompanies(tx *sql.Tx) ([]int64, error) {
	type company struct {
		name, email, address, phone, taxID string
	}

	companies := []company{
		{"Acme Corp", "billing@acme.example", "123 Main St, Jakarta", "+62-21-555-0100", "PKP-001"},
		{"Globex Inc", "ap@globex.example", "456 Oak Ave, Bandung", "+62-22-555-0200", "PKP-002"},
		{"Initech LLC", "finance@initech.example", "789 Pine Rd, Surabaya", "+62-31-555-0300", "PKP-003"},
	}

	ids := make([]int64, len(companies))
	for i, c := range companies {
		res, err := tx.Exec(
			"INSERT INTO companies (name, email, address, phone, tax_id) VALUES (?, ?, ?, ?, ?)",
			c.name, c.email, c.address, c.phone, c.taxID,
		)
		if err != nil {
			return nil, fmt.Errorf("insert company %s: %w", c.name, err)
		}
		ids[i], _ = res.LastInsertId()
	}
	return ids, nil
}

type invoiceLine struct {
	description string
	quantity    float64
	unitPrice   float64
}

type invoice struct {
	companyIdx int
	number     string
	date       string
	dueDate    string
	status     string
	subtotal   float64
	taxRate    float64
	notes      string
	lines      []invoiceLine
}

func seedInvoices(tx *sql.Tx, companyIDs []int64) ([]int64, error) {
	invoices := []invoice{
		{0, "INV-2025-001", "2025-01-15", "2025-02-14", "paid", 5000000, 0.11, "Consulting services Q1", []invoiceLine{
			{"Web development - January", 1, 3000000},
			{"UI/UX design - January", 1, 2000000},
		}},
		{0, "INV-2025-002", "2025-03-01", "2025-03-31", "paid", 7500000, 0.11, "Consulting services Q2", []invoiceLine{
			{"Web development - March", 1, 4500000},
			{"API integration", 1, 3000000},
		}},
		{1, "INV-2025-003", "2025-04-10", "2025-05-10", "sent", 2000000, 0.11, "Software license annual", []invoiceLine{
			{"Software license - Annual", 2, 1000000},
		}},
		{1, "INV-2025-004", "2025-05-20", "2025-06-19", "overdue", 12000000, 0.11, "Infrastructure setup", []invoiceLine{
			{"Server setup", 1, 8000000},
			{"Network configuration", 1, 4000000},
		}},
		{2, "INV-2025-005", "2025-06-01", "2025-07-01", "draft", 3500000, 0.11, "Training sessions", []invoiceLine{
			{"Go workshop - 2 days", 2, 1000000},
			{"Materials", 1, 1500000},
		}},
		{2, "INV-2025-006", "2025-06-15", "2025-07-15", "sent", 4200000, 0.11, "Maintenance contract", []invoiceLine{
			{"Monthly maintenance - Jun", 1, 2100000},
			{"Monthly maintenance - Jul", 1, 2100000},
		}},
	}

	ids := make([]int64, len(invoices))
	for i, inv := range invoices {
		taxAmount := inv.subtotal * inv.taxRate
		total := inv.subtotal + taxAmount

		res, err := tx.Exec(
			`INSERT INTO invoices
			(company_id, number, date, due_date, status, subtotal, tax_rate, tax_amount, total, notes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			companyIDs[inv.companyIdx], inv.number, inv.date, inv.dueDate,
			inv.status, inv.subtotal, inv.taxRate, taxAmount, total, inv.notes,
		)
		if err != nil {
			return nil, fmt.Errorf("insert invoice %s: %w", inv.number, err)
		}
		ids[i], _ = res.LastInsertId()

		for _, line := range inv.lines {
			amount := line.quantity * line.unitPrice
			if _, err := tx.Exec(
				"INSERT INTO invoice_lines (invoice_id, description, quantity, unit_price, amount) VALUES (?, ?, ?, ?, ?)",
				ids[i], line.description, line.quantity, line.unitPrice, amount,
			); err != nil {
				return nil, fmt.Errorf("insert line for %s: %w", inv.number, err)
			}
		}
	}
	return ids, nil
}

func seedPayments(tx *sql.Tx, invoiceIDs []int64) error {
	type payment struct {
		invoiceIdx int
		date       string
		amount     float64
		method     string
		reference  string
	}

	payments := []payment{
		{0, "2025-02-05", 3000000, "bank_transfer", "TRF-20250205-001"},
		{0, "2025-02-10", 2550000, "bank_transfer", "TRF-20250210-001"},
		{1, "2025-03-20", 5000000, "bank_transfer", "TRF-20250320-001"},
		{1, "2025-03-25", 3325000, "credit_card", "CC-20250325-001"},
	}

	for _, p := range payments {
		if _, err := tx.Exec(
			"INSERT INTO payments (invoice_id, date, amount, method, reference) VALUES (?, ?, ?, ?, ?)",
			invoiceIDs[p.invoiceIdx], p.date, p.amount, p.method, p.reference,
		); err != nil {
			return fmt.Errorf("insert payment: %w", err)
		}
	}
	return nil
}
