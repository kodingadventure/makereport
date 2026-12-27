package datasources

import (
	"context"
	"log"

	"github.com/kodingadventure/makereport"
)

// SeedTemplates inserts the example report templates into the given storage.
// It is idempotent: seeding is skipped when the storage already contains
// at least one template.
func SeedTemplates(store makereport.Storage) {
	existing, _ := store.List(context.Background(), 0, 1)
	if len(existing) > 0 {
		log.Println("seed templates: skipped, already seeded")
		return
	}

	templates := []*makereport.Template{
		seedInvoiceFaktur(),
		seedInvoiceList(),
		seedCompanyProfile(),
		seedPaymentReceipt(),
	}

	for _, tpl := range templates {
		if err := store.Create(context.Background(), tpl); err != nil {
			log.Printf("seed template %q: %v", tpl.Name, err)
		}
	}
}

func seedInvoiceFaktur() *makereport.Template {
	tpl := makereport.NewTemplate("Invoice", "invoice-detail")
	tpl.Description = "Single invoice with lines, company info, and payments."
	tpl.Slug = "invoice-default"
	tpl.Config.RawHTML = invoiceFakturHTML()
	tpl.Config.RawCSS = invoiceFakturCSS()
	return tpl
}

func seedInvoiceList() *makereport.Template {
	tpl := makereport.NewTemplate("Invoice List", "invoices-list")
	tpl.Description = "Summary of all invoices with company names."
	tpl.Config.RawHTML = invoiceListHTML()
	tpl.Config.RawCSS = invoiceListCSS()
	return tpl
}

func seedCompanyProfile() *makereport.Template {
	tpl := makereport.NewTemplate("Company Profile", "companies-list")
	tpl.Description = "Company profiles — a list of all companies."
	tpl.Config.RawHTML = companyProfileHTML()
	tpl.Config.RawCSS = companyProfileCSS()
	return tpl
}

func seedPaymentReceipt() *makereport.Template {
	tpl := makereport.NewTemplate("Payment Receipt", "payments-list")
	tpl.Description = "Payment receipts — a list of all payments."
	tpl.Config.RawHTML = paymentReceiptHTML()
	tpl.Config.RawCSS = paymentReceiptCSS()
	return tpl
}

// --- Invoice Faktur ---

func invoiceFakturCSS() string {
	return `@page { size: A4; margin: 20mm 15mm; }
body { font-family: 'Lato', sans-serif; font-size: 10pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 18pt; color: #1a1a2e; margin: 0 0 4pt 0; }
.header { border-bottom: 3px solid #1a1a2e; padding-bottom: 10pt; margin-bottom: 14pt; }
.meta { display: flex; justify-content: space-between; margin-bottom: 14pt; }
.meta-block .label { font-size: 8pt; color: #888; text-transform: uppercase;
  letter-spacing: 1pt; margin-bottom: 2pt; }
.meta-block .value { font-size: 10pt; font-weight: 500; }
.meta-block .value.highlight { color: #e94560; font-weight: 700; }
.parties { display: grid; grid-template-columns: 1fr 1fr; gap: 16pt; margin-bottom: 14pt; }
.party-block { background: #f8f9fa; padding: 10pt; border-radius: 4pt; }
.party-block .party-label { font-size: 8pt; color: #888; text-transform: uppercase;
  letter-spacing: 1pt; margin-bottom: 4pt; }
.party-block .party-name { font-weight: 700; font-size: 11pt; margin-bottom: 2pt; }
.party-block .party-detail { font-size: 9pt; color: #555; line-height: 1.4; }
table { width: 100%; border-collapse: collapse; margin-top: 8pt; }
th { background-color: #1a1a2e; color: white; padding: 7pt 8pt; text-align: left;
  font-size: 9pt; text-transform: uppercase; letter-spacing: 0.5pt; }
th.num, td.num { text-align: right; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd; font-size: 10pt; }
tr:nth-child(even) { background-color: #f8f9fa; }
.totals { width: 250pt; margin-left: auto; margin-top: 10pt; }
.totals-row { display: flex; justify-content: space-between; padding: 4pt 8pt; }
.totals-row.total { border-top: 2px solid #1a1a2e; font-weight: 700;
  font-size: 12pt; color: #1a1a2e; }
.notes { margin-top: 16pt; padding: 10pt; background: #fff3cd;
  border-radius: 4pt; font-size: 9pt; color: #856404; }
.payments-section { margin-top: 16pt; }
.payments-section h3 { font-size: 11pt; color: #16213e;
  border-bottom: 1px solid #e94560; padding-bottom: 3pt; margin-bottom: 6pt; }`
}

func invoiceFakturHTML() string {
	return invoiceFakturHeader() +
		invoiceFakturTable() +
		invoiceFakturFooter()
}

func invoiceFakturHeader() string {
	return `<div class="header">
  <h1>INVOICE</h1>
</div>

<div class="meta">
  <div class="meta-block">
    <div class="label">Invoice No.</div>
    <div class="value">{{this.number}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Date</div>
    <div class="value">{{this.date}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Due Date</div>
    <div class="value highlight">{{this.due_date}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Status</div>
    <div class="value highlight">{{this.status}}</div>
  </div>
</div>

<div class="parties">
  <div class="party-block">
    <div class="party-label">From</div>
    <div class="party-name">{{this.company.name}}</div>
    <div class="party-detail">
      {{this.company.address}}<br/>
      {{this.company.email}}<br/>
      Telp: {{this.company.phone}}
    </div>
  </div>
</div>`
}

func invoiceFakturTable() string {
	return `<table>
  <thead>
    <tr>
      <th>#</th>
      <th>Description</th>
      <th class="num">Qty</th>
      <th class="num">Unit Price</th>
      <th class="num">Amount</th>
    </tr>
  </thead>
  <tbody>
    {{#each this.lines}}
    <tr>
      <td>{{add @index 1}}</td>
      <td>{{this.description}}</td>
      <td class="num">{{this.quantity}}</td>
      <td class="num">{{formatNumber this.unit_price}}</td>
      <td class="num">{{formatNumber this.amount}}</td>
    </tr>
    {{/each}}
  </tbody>
</table>`
}

func invoiceFakturFooter() string {
	return `<div class="totals">
  <div class="totals-row">
    <span>Subtotal</span>
    <span>{{formatNumber this.subtotal}}</span>
  </div>
  <div class="totals-row">
    <span>Tax ({{multiply this.tax_rate 100}}%)</span>
    <span>{{formatNumber this.tax_amount}}</span>
  </div>
  <div class="totals-row total">
    <span>Total</span>
    <span>{{formatNumber this.total}}</span>
  </div>
</div>

{{#if this.notes}}
<div class="notes">
  <strong>Note:</strong> {{this.notes}}
</div>
{{/if}}

{{#if this.payments}}
<div class="payments-section">
  <h3>Payments</h3>
  <table>
    <thead>
      <tr>
        <th>Date</th>
        <th>Method</th>
        <th>Reference</th>
        <th class="num">Amount</th>
      </tr>
    </thead>
    <tbody>
      {{#each this.payments}}
      <tr>
        <td>{{this.date}}</td>
        <td>{{this.method}}</td>
        <td>{{this.reference}}</td>
        <td class="num">{{formatNumber this.amount}}</td>
      </tr>
      {{/each}}
    </tbody>
  </table>
</div>
{{/if}}`
}

// --- Invoice List ---

func invoiceListCSS() string {
	return `@page { size: A4 landscape; margin: 15mm; }
body { font-family: 'Lato', sans-serif; font-size: 10pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 16pt; color: #1a1a2e; margin: 0 0 4pt 0; }
.subtitle { font-size: 9pt; color: #888; margin-bottom: 12pt; }
table { width: 100%; border-collapse: collapse; }
th { background-color: #1a1a2e; color: white; padding: 7pt 8pt;
  text-align: left; font-size: 8pt; text-transform: uppercase;
  letter-spacing: 0.5pt; }
th.num, td.num { text-align: right; }
td { padding: 5pt 8pt; border-bottom: 1px solid #ddd; font-size: 9pt; }
tr:nth-child(even) { background-color: #f8f9fa; }
.status { display: inline-block; padding: 1pt 6pt; border-radius: 3pt;
  font-size: 8pt; font-weight: 600; text-transform: uppercase; }
.status.paid { background: #d4edda; color: #155724; }
.status.sent { background: #cce5ff; color: #004085; }
.status.draft { background: #e2e3e5; color: #383d41; }
.status.overdue { background: #f8d7da; color: #721c24; }`
}

func invoiceListHTML() string {
	return `<h1>Invoice List</h1>
<p class="subtitle">Summary of all invoices</p>

<table>
  <thead>
    <tr>
      <th>No.</th>
      <th>Company</th>
      <th>Date</th>
      <th>Due Date</th>
      <th>Status</th>
      <th class="num">Subtotal</th>
      <th class="num">Tax</th>
      <th class="num">Total</th>
    </tr>
  </thead>
  <tbody>
    {{#each this.rows}}
    <tr>
      <td>{{this.number}}</td>
      <td>{{this.company_name}}</td>
      <td>{{this.date}}</td>
      <td>{{this.due_date}}</td>
      <td><span class="status {{this.status}}">{{this.status}}</span></td>
      <td class="num">{{formatNumber this.subtotal}}</td>
      <td class="num">{{formatNumber this.tax_amount}}</td>
      <td class="num">{{formatNumber this.total}}</td>
    </tr>
    {{/each}}
  </tbody>
</table>`
}

// --- Company Profile ---

func companyProfileCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 10pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 16pt; color: #1a1a2e; margin: 0 0 4pt 0; }
.subtitle { font-size: 9pt; color: #888; margin-bottom: 14pt; }
table { width: 100%; border-collapse: collapse; margin-bottom: 16pt; }
th { background-color: #1a1a2e; color: white; padding: 7pt 8pt;
  text-align: left; font-size: 9pt; text-transform: uppercase;
  letter-spacing: 0.5pt; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd; font-size: 10pt; }
tr:nth-child(even) { background-color: #f8f9fa; }
.company-card { background: #f8f9fa; padding: 12pt; border-radius: 4pt;
  margin-bottom: 12pt; page-break-inside: avoid; }
.company-card h3 { font-size: 11pt; color: #1a1a2e; margin: 0 0 4pt 0; }
.company-card .detail { font-size: 9pt; color: #555; line-height: 1.4; }
.company-card .meta { font-size: 8pt; color: #888; margin-top: 4pt; }`
}

func companyProfileHTML() string {
	return `<h1>Company Profile</h1>
<p class="subtitle">Daftar semua perusahaan</p>

{{#each this.rows}}
<div class="company-card">
  <h3>{{this.name}}</h3>
  <div class="detail">
    {{this.address}}<br/>
    Email: {{this.email}} &bull; Telp: {{this.phone}}
  </div>
  <div class="meta">Tax ID: {{this.tax_id}}</div>
</div>
{{/each}}`
}

// --- Payment Receipt ---

func paymentReceiptCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 10pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 16pt; color: #1a1a2e; margin: 0 0 4pt 0; }
.subtitle { font-size: 9pt; color: #888; margin-bottom: 14pt; }
table { width: 100%; border-collapse: collapse; }
th { background-color: #1a1a2e; color: white; padding: 7pt 8pt;
  text-align: left; font-size: 9pt; text-transform: uppercase;
  letter-spacing: 0.5pt; }
th.num, td.num { text-align: right; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd; font-size: 10pt; }
tr:nth-child(even) { background-color: #f8f9fa; }
.method { display: inline-block; padding: 1pt 6pt; border-radius: 3pt;
  font-size: 8pt; font-weight: 600; background: #e2e3e5; color: #383d41; }`
}

func paymentReceiptHTML() string {
	return `<h1>Payment Receipt</h1>
<p class="subtitle">Daftar semua pembayaran</p>

<table>
  <thead>
    <tr>
      <th>Invoice</th>
      <th>Date</th>
      <th>Method</th>
      <th>Reference</th>
      <th class="num">Amount</th>
    </tr>
  </thead>
  <tbody>
    {{#each this.rows}}
    <tr>
      <td>{{this.invoice_number}}</td>
      <td>{{this.date}}</td>
      <td><span class="method">{{this.method}}</span></td>
      <td>{{this.reference}}</td>
      <td class="num">{{formatNumber this.amount}}</td>
    </tr>
    {{/each}}
  </tbody>
</table>`
}
