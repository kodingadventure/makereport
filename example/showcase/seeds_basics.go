package showcase

import "github.com/kodingadventure/makereport"

func seedContinuationNoticeDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Continuation Notice Demo", "invoice-lines")
	tpl.Description = "Demonstrates raw-mode's {{#continuationNotice}} header/footer marker across a multi-page invoice."
	tpl.Config.Layout.HeaderMargin = "8mm 15mm 0 15mm"
	tpl.Config.Layout.FooterMargin = "0 15mm 8mm 15mm"
	tpl.Config.RawHeaderHTML = `<div class="demo-header">` +
		`<strong>Invoice Line Items</strong>` +
		`{{#continuationNotice}} <em>(continued from previous page)</em>{{/continuationNotice}}` +
		`</div>`
	tpl.Config.RawHTML = `<table>` +
		`<thead><tr><th>#</th><th>Item</th><th>Qty</th><th>Amount</th></tr></thead>` +
		`<tbody>` +
		`{{#each rows}}<tr class="{{#if @first}}avoid-break{{/if}}">` +
		`<td>{{this.line}}</td><td>{{this.item}}</td>` +
		`<td>{{this.qty}}</td><td>{{formatNumber this.amount decimals=2}}</td></tr>` +
		`{{#if this.pageBreak}}</tbody></table><div class="page-break-before"></div>` +
		`<table><tbody>{{/if}}{{/each}}` +
		`</tbody></table>`
	tpl.Config.RawFooterHTML = `<div class="demo-footer">Page {{#page}} of {{#totalPages}}</div>`
	return tpl
}

func seedFontShowcaseDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Font Showcase", "users")
	tpl.Description = "Demonstrates filesystem-registered fonts in a styled document."

	tpl.Config.RawCSS = fontShowcaseCSS()
	tpl.Config.RawHTML = fontShowcaseHTML()

	return tpl
}

func fontShowcaseCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 11pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 22pt; color: #1a1a2e; margin-bottom: 4pt; }
h2 { font-family: 'Roboto', sans-serif; font-weight: 500;
  font-size: 14pt; color: #16213e; border-bottom: 2px solid #e94560;
  padding-bottom: 4pt; margin-top: 16pt; }
.subtitle { font-family: 'Montserrat', sans-serif; font-weight: 300;
  font-size: 11pt; color: #666; margin-bottom: 20pt; }
table { width: 100%; border-collapse: collapse; margin-top: 8pt; }
th { background-color: #1a1a2e; color: white; padding: 8pt;
  text-align: left; font-family: 'Roboto', sans-serif; font-weight: 500; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd; }
tr:nth-child(even) { background-color: #f8f9fa; }
.font-sample { margin-top: 20pt; padding: 12pt;
  background: #f8f9fa; border-left: 4px solid #e94560; }
.font-sample .label { font-family: 'Roboto', sans-serif; font-size: 9pt;
  color: #888; text-transform: uppercase; letter-spacing: 1pt; }
.font-sample .text-lato { font-family: 'Lato', sans-serif; font-size: 14pt; }
.font-sample .text-roboto { font-family: 'Roboto', sans-serif; font-size: 14pt; }
.font-sample .text-montserrat { font-family: 'Montserrat', sans-serif;
  font-size: 14pt; }`
}

func fontShowcaseHTML() string {
	return `<h1>Font Showcase</h1>
<p class="subtitle">Demonstration of filesystem-registered Google Fonts</p>
<h2>User Directory</h2>
<table>
  <thead>
    <tr><th>Name</th><th>Email</th><th>Status</th></tr>
  </thead>
  <tbody>
    {{#each rows}}
    <tr>
      <td>{{this.name}}</td>
      <td>{{this.email}}</td>
      <td>{{this.status}}</td>
    </tr>
    {{/each}}
  </tbody>
</table>
<h2>Font Samples</h2>
<div class="font-sample">
  <div class="label">Lato Regular</div>
  <div class="text-lato">The quick brown fox jumps over the lazy dog</div>
</div>
<div class="font-sample">
  <div class="label">Roboto Regular</div>
  <div class="text-roboto">The quick brown fox jumps over the lazy dog</div>
</div>
<div class="font-sample">
  <div class="label">Montserrat Bold</div>
  <div class="text-montserrat" style="font-weight:700;">
    The quick brown fox jumps over the lazy dog</div>
</div>`
}

func seedConditionalCSSDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Conditional CSS Formatting", "orders")
	tpl.Description = "Demonstrates conditional CSS classes via {{#if}} helpers" +
		" — status-based row coloring, amount-based font styling."

	tpl.Config.RawCSS = `.status-pending {
  background-color: #fff3cd;
  color: #856404;
}
.status-completed {
  background-color: #d4edda;
  color: #155724;
}
.amount-high {
  font-weight: bold;
  color: #dc3545;
}
.amount-low {
  color: #28a745;
}
.text-center {
  text-align: center;
}`
	tpl.Config.RawHTML = `<table>
  <thead>
    <tr>
      <th>Order</th>
      <th>Customer</th>
      <th class="text-center">Qty</th>
      <th>Amount</th>
      <th class="text-center">Status</th>
    </tr>
  </thead>
  <tbody>
{{#each rows}}
    <tr class="{{#if (eq this.status "pending")}}status-pending{{/if}}
               {{#if (eq this.status "completed")}}status-completed{{/if}}">
      <td>{{this.id}}</td>
      <td>{{this.customer}}</td>
      <td class="text-center">{{this.qty}}</td>
      <td class="{{#if (gt this.amount 1000)}}amount-high{{else}}amount-low{{/if}}">
        {{formatNumber this.amount decimals=2}}
      </td>
      <td class="text-center">{{this.status}}</td>
    </tr>
{{/each}}
  </tbody>
</table>`

	return tpl
}
