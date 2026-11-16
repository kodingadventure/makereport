package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

// Store provides database operations for the invoicing domain.
type Store struct {
	db *sql.DB
}

// NewStore creates a Store backed by the given database.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// ListInvoices returns paginated invoices with company names.
func (s *Store) ListInvoices(ctx context.Context, p ListParams) ([]Invoice, int, error) {
	if p.Limit <= 0 {
		p.Limit = 20
	}

	var total int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoices").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count invoices: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT i.id, i.company_id, c.name, i.number, i.date, i.due_date,
		       i.status, i.subtotal, i.tax_rate, i.tax_amount, i.total,
		       i.notes, i.created_at, i.updated_at
		FROM invoices i
		JOIN companies c ON c.id = i.company_id
		ORDER BY i.id DESC
		LIMIT ? OFFSET ?
	`, p.Limit, p.Skip)
	if err != nil {
		return nil, 0, fmt.Errorf("query invoices: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		if err := rows.Scan(
			&inv.ID, &inv.CompanyID, &inv.CompanyName, &inv.Number,
			&inv.Date, &inv.DueDate, &inv.Status, &inv.Subtotal,
			&inv.TaxRate, &inv.TaxAmount, &inv.Total, &inv.Notes,
			&inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan invoice: %w", err)
		}
		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate invoices: %w", err)
	}

	return invoices, total, nil
}

// CreateInvoice inserts a new invoice with its lines.
func (s *Store) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (Invoice, error) {
	if req.Number == "" {
		num, err := s.nextInvoiceNumber(ctx)
		if err != nil {
			return Invoice{}, err
		}
		req.Number = num
	}

	subtotal := calcSubtotal(req.Lines)
	taxRate := 0.11
	taxAmount := subtotal * taxRate

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Invoice{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO invoices
		 (company_id, number, date, due_date, status,
		  subtotal, tax_rate, tax_amount, total, notes)
		 VALUES (?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?)`,
		req.CompanyID, req.Number, req.Date, req.DueDate,
		subtotal, taxRate, taxAmount, subtotal+taxAmount, req.Notes,
	)
	if err != nil {
		return Invoice{}, fmt.Errorf("insert invoice: %w", err)
	}

	invoiceID, err := res.LastInsertId()
	if err != nil {
		return Invoice{}, fmt.Errorf("last insert id: %w", err)
	}

	lines, err := s.insertLines(ctx, tx, invoiceID, req.Lines)
	if err != nil {
		return Invoice{}, err
	}

	if err := tx.Commit(); err != nil {
		return Invoice{}, fmt.Errorf("commit: %w", err)
	}

	return Invoice{
		ID:        invoiceID,
		CompanyID: req.CompanyID,
		Number:    req.Number,
		Date:      req.Date,
		DueDate:   req.DueDate,
		Status:    "draft",
		Subtotal:  subtotal,
		TaxRate:   taxRate,
		TaxAmount: taxAmount,
		Total:     subtotal + taxAmount,
		Notes:     req.Notes,
		Lines:     lines,
	}, nil
}

// GetInvoice returns an invoice with its lines and payments.
func (s *Store) GetInvoice(ctx context.Context, id int64) (Invoice, error) {
	var inv Invoice
	err := s.db.QueryRowContext(ctx, `
		SELECT i.id, i.company_id, c.name, i.number, i.date,
		       i.due_date, i.status, i.subtotal, i.tax_rate,
		       i.tax_amount, i.total, i.notes,
		       i.created_at, i.updated_at
		FROM invoices i
		JOIN companies c ON c.id = i.company_id
		WHERE i.id = ?
	`, id).Scan(
		&inv.ID, &inv.CompanyID, &inv.CompanyName, &inv.Number,
		&inv.Date, &inv.DueDate, &inv.Status, &inv.Subtotal,
		&inv.TaxRate, &inv.TaxAmount, &inv.Total, &inv.Notes,
		&inv.CreatedAt, &inv.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return Invoice{}, ErrNotFound
	}
	if err != nil {
		return Invoice{}, fmt.Errorf("query invoice: %w", err)
	}

	lines, err := s.getLines(ctx, id)
	if err != nil {
		return Invoice{}, err
	}
	inv.Lines = lines

	payments, err := s.getPaymentsForInvoice(ctx, id)
	if err != nil {
		return Invoice{}, err
	}
	inv.Payments = payments

	return inv, nil
}

// UpdateInvoice replaces an invoice header and its lines.
func (s *Store) UpdateInvoice(ctx context.Context, id int64, req UpdateInvoiceRequest) (Invoice, error) {
	subtotal := calcSubtotal(req.Lines)
	taxRate := 0.11
	taxAmount := subtotal * taxRate

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Invoice{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := s.execUpdateInvoice(ctx, tx, id, req, subtotal, taxRate, taxAmount); err != nil {
		return Invoice{}, err
	}

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM invoice_lines WHERE invoice_id=?", id,
	); err != nil {
		return Invoice{}, fmt.Errorf("delete old lines: %w", err)
	}

	lines, err := s.insertLines(ctx, tx, id, req.Lines)
	if err != nil {
		return Invoice{}, err
	}

	if err := tx.Commit(); err != nil {
		return Invoice{}, fmt.Errorf("commit: %w", err)
	}

	return Invoice{
		ID:        id,
		CompanyID: req.CompanyID,
		Number:    req.Number,
		Date:      req.Date,
		DueDate:   req.DueDate,
		Status:    req.Status,
		Subtotal:  subtotal,
		TaxRate:   taxRate,
		TaxAmount: taxAmount,
		Total:     subtotal + taxAmount,
		Notes:     req.Notes,
		Lines:     lines,
	}, nil
}

// DeleteInvoice removes an invoice and its lines.
func (s *Store) DeleteInvoice(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM invoice_lines WHERE invoice_id=?", id,
	); err != nil {
		return fmt.Errorf("delete lines: %w", err)
	}

	res, err := tx.ExecContext(ctx, "DELETE FROM invoices WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("delete invoice: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return tx.Commit()
}

// ListCompanies returns all companies.
func (s *Store) ListCompanies(ctx context.Context) ([]Company, error) {
	const cols = `id, name, email, address, phone,
		tax_id, created_at, updated_at`
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+cols+" FROM companies ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query companies: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var companies []Company
	for rows.Next() {
		var c Company
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Email, &c.Address,
			&c.Phone, &c.TaxID, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan company: %w", err)
		}
		companies = append(companies, c)
	}
	return companies, rows.Err()
}

// GetCompany returns a company with its invoice count.
func (s *Store) GetCompany(ctx context.Context, id int64) (CompanyDetail, error) {
	var c CompanyDetail
	const cols = `id, name, email, address, phone,
		tax_id, created_at, updated_at`
	err := s.db.QueryRowContext(ctx,
		"SELECT "+cols+" FROM companies WHERE id = ?", id,
	).Scan(
		&c.ID, &c.Name, &c.Email, &c.Address,
		&c.Phone, &c.TaxID, &c.CreatedAt, &c.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return CompanyDetail{}, ErrNotFound
	}
	if err != nil {
		return CompanyDetail{}, fmt.Errorf("query company: %w", err)
	}

	err = s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM invoices WHERE company_id = ?", id,
	).Scan(&c.InvoiceCount)
	if err != nil {
		return CompanyDetail{}, fmt.Errorf("count invoices: %w", err)
	}

	return c, nil
}

// ListPayments returns all payments with invoice references.
func (s *Store) ListPayments(ctx context.Context) ([]Payment, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.invoice_id, i.number,
		       p.date, p.amount, p.method,
		       p.reference, p.created_at
		FROM payments p
		JOIN invoices i ON i.id = p.invoice_id
		ORDER BY p.id`)
	if err != nil {
		return nil, fmt.Errorf("query payments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var payments []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(
			&p.ID, &p.InvoiceID, &p.InvoiceNumber,
			&p.Date, &p.Amount, &p.Method,
			&p.Reference, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func (s *Store) execUpdateInvoice(
	ctx context.Context, tx *sql.Tx, id int64,
	req UpdateInvoiceRequest,
	subtotal, taxRate, taxAmount float64,
) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE invoices
		 SET company_id=?, number=?, date=?, due_date=?, status=?,
		     subtotal=?, tax_rate=?, tax_amount=?, total=?, notes=?,
		     updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		req.CompanyID, req.Number, req.Date, req.DueDate,
		req.Status, subtotal, taxRate, taxAmount,
		subtotal+taxAmount, req.Notes, id,
	)
	if err != nil {
		return fmt.Errorf("update invoice: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) insertLines(
	ctx context.Context, tx *sql.Tx,
	invoiceID int64, lines []CreateInvoiceLineRequest,
) ([]InvoiceLine, error) {
	var result []InvoiceLine
	for _, l := range lines {
		amount := l.Quantity * l.UnitPrice
		res, err := tx.ExecContext(ctx,
			`INSERT INTO invoice_lines
			 (invoice_id, description, quantity, unit_price, amount)
			 VALUES (?, ?, ?, ?, ?)`,
			invoiceID, l.Description, l.Quantity, l.UnitPrice, amount,
		)
		if err != nil {
			return nil, fmt.Errorf("insert line: %w", err)
		}
		lineID, _ := res.LastInsertId()
		result = append(result, InvoiceLine{
			ID:          lineID,
			InvoiceID:   invoiceID,
			Description: l.Description,
			Quantity:    l.Quantity,
			UnitPrice:   l.UnitPrice,
			Amount:      amount,
		})
	}
	return result, nil
}

func (s *Store) getLines(ctx context.Context, invoiceID int64) ([]InvoiceLine, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, invoice_id, description,
		        quantity, unit_price, amount
		 FROM invoice_lines WHERE invoice_id = ?`,
		invoiceID)
	if err != nil {
		return nil, fmt.Errorf("query lines: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var lines []InvoiceLine
	for rows.Next() {
		var l InvoiceLine
		if err := rows.Scan(
			&l.ID, &l.InvoiceID, &l.Description,
			&l.Quantity, &l.UnitPrice, &l.Amount,
		); err != nil {
			return nil, fmt.Errorf("scan line: %w", err)
		}
		lines = append(lines, l)
	}
	return lines, rows.Err()
}

func (s *Store) getPaymentsForInvoice(ctx context.Context, invoiceID int64) ([]Payment, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, invoice_id, date, amount,
		        method, reference, created_at
		 FROM payments WHERE invoice_id = ?`,
		invoiceID)
	if err != nil {
		return nil, fmt.Errorf("query payments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var payments []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(
			&p.ID, &p.InvoiceID, &p.Date, &p.Amount,
			&p.Method, &p.Reference, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func calcSubtotal(lines []CreateInvoiceLineRequest) float64 {
	subtotal := 0.0
	for _, l := range lines {
		subtotal += l.Quantity * l.UnitPrice
	}
	return subtotal
}

func (s *Store) nextInvoiceNumber(ctx context.Context) (string, error) {
	var maxNum int
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(
			CAST(SUBSTR(number, 5) AS INTEGER), 0)
		 FROM invoices ORDER BY id DESC LIMIT 1`,
	).Scan(&maxNum)
	if err != nil && err != sql.ErrNoRows {
		return "", fmt.Errorf("query max invoice number: %w", err)
	}
	return fmt.Sprintf("INV-%04d", maxNum+1), nil
}
