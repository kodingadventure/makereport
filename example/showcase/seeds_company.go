package showcase

import "github.com/kodingadventure/makereport"

func seedCompanyProfileDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Company Profile (nested data)", "company-profile")
	tpl.Description = "Single-object datasource with nested objects and arrays — company info, departments with members."

	tpl.Config.RawCSS = companyProfileCSS()
	tpl.Config.RawHTML = companyProfileHTML()

	return tpl
}

func companyProfileCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 11pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 20pt; color: #1a1a2e; margin-bottom: 2pt; }
.tagline { font-style: italic; color: #666; margin-bottom: 16pt; }
h2 { font-family: 'Roboto', sans-serif; font-weight: 500;
  font-size: 13pt; color: #16213e; border-bottom: 2px solid #e94560;
  padding-bottom: 4pt; margin-top: 18pt; margin-bottom: 8pt; }
h3 { font-size: 11pt; color: #333; margin: 10pt 0 4pt 0; }
.info-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16pt; }
.info-card { background: #f8f9fa; padding: 12pt; border-radius: 4pt; }
.info-card .label { font-size: 9pt; color: #888; text-transform: uppercase;
  letter-spacing: 1pt; margin-bottom: 4pt; }
.info-card .value { font-size: 11pt; }
table { width: 100%; border-collapse: collapse; margin-top: 8pt; }
th { background-color: #1a1a2e; color: white; padding: 8pt; text-align: left; }
td { padding: 6pt 8pt; border-bottom: 1px solid #ddd; }
tr:nth-child(even) { background-color: #f8f9fa; }
.dept-section { margin-bottom: 14pt; page-break-inside: avoid; }
.dept-header { font-weight: 700; font-size: 11pt; color: #16213e;
  margin-bottom: 4pt; }
.dept-meta { font-size: 9pt; color: #888; margin-bottom: 6pt; }
.member-list { margin-left: 12pt; width: calc(100% - 12pt); }
.member-list td { padding: 3pt 8pt; font-size: 10pt; }`
}

func companyProfileHTML() string {
	return companyProfileInfo() + companyProfileDepartments()
}

func companyProfileInfo() string {
	return `<h1>{{this.companyName}}</h1>
<p class="tagline">{{this.tagline}}</p>

<h2>Address</h2>
<div class="info-grid">
  <div class="info-card">
    <div class="label">Street</div>
    <div class="value">{{this.address.street}}</div>
  </div>
  <div class="info-card">
    <div class="label">City</div>
    <div class="value">
      {{this.address.city}},
      {{this.address.province}}
      {{this.address.postalCode}}
    </div>
  </div>
  <div class="info-card">
    <div class="label">Country</div>
    <div class="value">{{this.address.country}}</div>
  </div>
</div>

<h2>Contact</h2>
<div class="info-grid">
  <div class="info-card">
    <div class="label">Phone</div>
    <div class="value">{{this.contact.phone}}</div>
  </div>
  <div class="info-card">
    <div class="label">Email</div>
    <div class="value">{{this.contact.email}}</div>
  </div>
  <div class="info-card">
    <div class="label">Website</div>
    <div class="value">{{this.contact.website}}</div>
  </div>
</div>`
}

func companyProfileDepartments() string {
	return `<h2>Departments</h2>
{{#each this.departments}}
<div class="dept-section">
  <div class="dept-header">{{this.name}}</div>
  <div class="dept-meta">
    Head: {{this.head}} &bull;
    {{this.headcount}} members
  </div>
  {{#if this.members}}
  <table class="member-list">
    <thead>
      <tr><th>Name</th><th>Role</th><th>Email</th></tr>
    </thead>
    <tbody>
    {{#each this.members}}
      <tr>
        <td>{{this.name}}</td>
        <td>{{this.role}}</td>
        <td>{{this.email}}</td>
      </tr>
    {{/each}}
    </tbody>
  </table>
  {{/if}}
</div>
{{/each}}`
}
