// Package handlers provides HTTP handlers for the invoicing example API.
package handlers

// Company represents a business entity.
type Company struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	TaxID     string `json:"tax_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CompanyDetail includes invoice count.
type CompanyDetail struct {
	Company
	InvoiceCount int `json:"invoice_count"`
}

// Invoice represents a billing document.
type Invoice struct {
	ID          int64         `json:"id"`
	CompanyID   int64         `json:"company_id"`
	CompanyName string        `json:"company_name,omitempty"`
	Number      string        `json:"number"`
	Date        string        `json:"date"`
	DueDate     string        `json:"due_date"`
	Status      string        `json:"status"`
	Subtotal    float64       `json:"subtotal"`
	TaxRate     float64       `json:"tax_rate"`
	TaxAmount   float64       `json:"tax_amount"`
	Total       float64       `json:"total"`
	Notes       string        `json:"notes"`
	CreatedAt   string        `json:"created_at"`
	UpdatedAt   string        `json:"updated_at"`
	Lines       []InvoiceLine `json:"lines,omitempty"`
	Payments    []Payment     `json:"payments,omitempty"`
}

// InvoiceLine represents a line item on an invoice.
type InvoiceLine struct {
	ID          int64   `json:"id"`
	InvoiceID   int64   `json:"invoice_id"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	Amount      float64 `json:"amount"`
}

// Payment represents a payment made against an invoice.
type Payment struct {
	ID            int64   `json:"id"`
	InvoiceID     int64   `json:"invoice_id"`
	InvoiceNumber string  `json:"invoice_number,omitempty"`
	Date          string  `json:"date"`
	Amount        float64 `json:"amount"`
	Method        string  `json:"method"`
	Reference     string  `json:"reference"`
	CreatedAt     string  `json:"created_at"`
}

// CreateInvoiceRequest is the request body for creating an invoice.
type CreateInvoiceRequest struct {
	CompanyID int64                      `json:"company_id"`
	Number    string                     `json:"number"`
	Date      string                     `json:"date"`
	DueDate   string                     `json:"due_date"`
	Notes     string                     `json:"notes"`
	Lines     []CreateInvoiceLineRequest `json:"lines"`
}

// CreateInvoiceLineRequest is a line item in a create invoice request.
type CreateInvoiceLineRequest struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
}

// UpdateInvoiceRequest is the request body for updating an invoice.
type UpdateInvoiceRequest struct {
	CompanyID int64                      `json:"company_id"`
	Number    string                     `json:"number"`
	Date      string                     `json:"date"`
	DueDate   string                     `json:"due_date"`
	Status    string                     `json:"status"`
	Notes     string                     `json:"notes"`
	Lines     []CreateInvoiceLineRequest `json:"lines"`
}

// ListParams holds pagination query parameters.
type ListParams struct {
	Skip  int
	Limit int
}

// ListResult holds paginated response metadata.
type ListResult struct {
	Total int `json:"total"`
}
