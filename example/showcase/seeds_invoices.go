package showcase

import "github.com/kodingadventure/makereport"

func seedInvoiceLetterheadDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Invoice with Letterhead", "invoice")
	tpl.Description = "Complex invoice with letterhead — logo, company info, items with nested objects."

	tpl.Config.RawCSS = invoiceLetterheadCSS()
	tpl.Config.RawHTML = invoiceLetterheadHTML()

	return tpl
}

func invoiceLetterheadCSS() string {
	return `@page { size: A4; margin: 20mm 25mm; }
body { font-family: 'Lato', sans-serif; font-size: 10pt; color: #333; }
.letterhead { border-bottom: 3px solid #1a1a2e;
  padding-bottom: 12pt; margin-bottom: 16pt; }
.letterhead-inner { display: flex; align-items: center; gap: 14pt; }
.letterhead-logo { width: 60pt; height: 60pt; }
.letterhead-text h1 { font-family: 'Montserrat', sans-serif;
  font-weight: 700; font-size: 16pt; color: #1a1a2e; margin: 0; }
.letterhead-text .tagline { font-size: 9pt; color: #888;
  margin: 2pt 0 6pt 0; }
.letterhead-text .address { font-size: 9pt; color: #555;
  line-height: 1.4; }
.meta { display: flex; justify-content: space-between;
  margin-bottom: 16pt; }
.meta-block .label { font-size: 8pt; color: #888;
  text-transform: uppercase; letter-spacing: 1pt; margin-bottom: 2pt; }
.meta-block .value { font-size: 10pt; font-weight: 500; }
.meta-block .value.highlight { color: #e94560; font-weight: 700; }
.parties { display: grid; grid-template-columns: 1fr 1fr;
  gap: 20pt; margin-bottom: 16pt; }
.party-block { background: #f8f9fa; padding: 10pt;
  border-radius: 4pt; }
.party-block .party-label { font-size: 8pt; color: #888;
  text-transform: uppercase; letter-spacing: 1pt;
  margin-bottom: 4pt; }
.party-block .party-name { font-weight: 700; font-size: 11pt;
  margin-bottom: 2pt; }
.party-block .party-detail { font-size: 9pt; color: #555;
  line-height: 1.4; }
table { width: 100%; border-collapse: collapse; margin-top: 8pt; }
th, td { border-left-width: 1.5pt; border-right-width: 1.5pt; }
th { background-color: #1a1a2e; color: white; padding: 7pt 8pt;
  text-align: left; font-size: 9pt; text-transform: uppercase;
  letter-spacing: 0.5pt; }
th.num, td.num { text-align: right; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd;
  font-size: 10pt; }
tr:nth-child(even) { background-color: #f8f9fa; }
.item-detail { font-size: 9pt; color: #666; margin-top: 2pt; }
.item-detail .tag { display: inline-block; background: #e9ecef;
  padding: 1pt 5pt; border-radius: 3pt; font-size: 8pt;
  color: #555; margin-right: 3pt; }
.totals { width: 250pt; margin-left: auto; margin-top: 10pt; }
.totals-row { display: flex; justify-content: space-between;
  padding: 4pt 8pt; }
.totals-row.total { border-top: 2px solid #1a1a2e;
  font-weight: 700; font-size: 12pt; color: #1a1a2e; }
.notes { margin-top: 20pt; padding: 10pt; background: #fff3cd;
  border-radius: 4pt; font-size: 9pt; color: #856404; }`
}

func invoiceLetterheadHTML() string {
	return invoiceLetterheadHeader() +
		invoiceLetterheadTable() +
		invoiceLetterheadFooter()
}

func invoiceLetterheadHeader() string {
	return `<div class="letterhead">
  <div class="letterhead-inner">
    <img class="letterhead-logo"
      src="{{asset "logo"}}" />
    <div class="letterhead-text">
      <h1>{{this.company.name}}</h1>
      <div class="tagline">Solusi Teknologi Terpercaya</div>
      <div class="address">
        {{this.company.address}}<br/>
        Telp: {{this.company.phone}}
        &bull; Email: {{this.company.email}}
      </div>
    </div>
  </div>
</div>

<div class="meta">
  <div class="meta-block">
    <div class="label">Invoice No.</div>
    <div class="value">{{this.invoiceNo}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Date</div>
    <div class="value">{{this.date}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Due Date</div>
    <div class="value highlight">{{this.dueDate}}</div>
  </div>
  <div class="meta-block">
    <div class="label">Status</div>
    <div class="value highlight">{{this.status}}</div>
  </div>
</div>

<div class="parties">
  <div class="party-block">
    <div class="party-label">Bill To</div>
    <div class="party-name">{{this.customer.name}}</div>
    <div class="party-detail">
      {{this.customer.address}}<br/>
      {{this.customer.email}}
    </div>
  </div>
</div>`
}

func invoiceLetterheadTable() string {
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
    {{#each this.items}}
    <tr class="{{#if @first}}avoid-break{{/if}}">
      <td>{{add @index 1}}</td>
      <td>
        {{this.description}}
        {{#if this.category}}
        <div class="item-detail">
          <span class="tag">{{this.category.name}}</span>
          {{#each this.tags}}
            <span class="tag">{{this}}</span>
          {{/each}}
        </div>
        {{/if}}
      </td>
      <td class="num">{{this.qty}}</td>
      <td class="num">
        {{formatNumber this.unitPrice}}
      </td>
      <td class="num">
        {{formatNumber this.amount}}
      </td>
    </tr>
    {{/each}}
  </tbody>
</table>`
}

func invoiceLetterheadFooter() string {
	return `<div class="totals">
  <div class="totals-row">
    <span>Subtotal</span>
    <span>{{formatNumber subtotal}}</span>
  </div>
  <div class="totals-row">
    <span>Tax ({{multiply taxRate 100}}%)</span>
    <span>{{formatNumber tax}}</span>
  </div>
  <div class="totals-row total">
    <span>Total</span>
    <span>{{formatNumber total}}</span>
  </div>
</div>

<div class="notes">
  <strong>Note:</strong> {{notes}}
</div>`
}
