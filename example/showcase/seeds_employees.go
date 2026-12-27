package showcase

import "github.com/kodingadventure/makereport"

func seedEmployeeProfileDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Employee Profiles", "employees")
	tpl.Description = "Array of objects with nested data — cards with address, skills, and work experience."

	tpl.Config.RawCSS = employeeProfileCSS()
	tpl.Config.RawHTML = employeeProfileHTML()

	return tpl
}

func employeeProfileCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 11pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 20pt; color: #1a1a2e; margin-bottom: 12pt; }
.employee-card { border: 1px solid #ddd; border-radius: 6pt;
  padding: 14pt; margin-bottom: 14pt; page-break-inside: avoid; }
.employee-card h2 { font-family: 'Roboto', sans-serif; font-weight: 500;
  font-size: 14pt; color: #16213e; margin: 0 0 4pt 0; border: none;
  padding: 0; }
.role { color: #e94560; font-weight: 500; margin-bottom: 8pt; }
.detail-grid { display: grid; grid-template-columns: 1fr 1fr;
  gap: 6pt 16pt; margin-bottom: 8pt; }
.detail-item .label { font-size: 9pt; color: #888;
  text-transform: uppercase; letter-spacing: 0.5pt; }
.detail-item .value { font-size: 10pt; }
.skills { display: flex; flex-wrap: wrap; gap: 4pt; margin-top: 6pt; }
.skill-tag { background: #1a1a2e; color: white; padding: 2pt 8pt;
  border-radius: 10pt; font-size: 9pt; }
.section-label { font-size: 9pt; color: #888; text-transform: uppercase;
  letter-spacing: 0.5pt; margin: 10pt 0 4pt 0; }
table { width: 100%; border-collapse: collapse; }
table th { background-color: #16213e; color: white; padding: 5pt 8pt;
  text-align: left; font-size: 9pt; }
table td { padding: 4pt 8pt; border-bottom: 1px solid #eee;
  font-size: 10pt; }`
}

func employeeProfileHTML() string {
	return `<h1>Employee Directory</h1>
{{#each rows}}
<div class="employee-card">
  ` + employeeCardInfo() + `
  ` + employeeCardExtras() + `
</div>
{{/each}}`
}

func employeeCardInfo() string {
	return `<h2>{{this.name}}</h2>
<div class="role">{{this.role}}</div>
<div class="detail-grid">
  <div class="detail-item">
    <div class="label">Email</div>
    <div class="value">{{this.email}}</div>
  </div>
  <div class="detail-item">
    <div class="label">Phone</div>
    <div class="value">{{this.phone}}</div>
  </div>
  <div class="detail-item">
    <div class="label">Hired</div>
    <div class="value">{{this.hired}}</div>
  </div>
  <div class="detail-item">
    <div class="label">Status</div>
    <div class="value">
      {{#if this.active}}Active{{else}}Inactive{{/if}}
    </div>
  </div>
</div>
<div class="detail-item" style="margin-bottom:6pt;">
  <div class="label">Address</div>
  <div class="value">
    {{this.address.street}},
    {{this.address.city}},
    {{this.address.state}}
    {{this.address.zip}}
  </div>
</div>`
}

func employeeCardExtras() string {
	return `<div class="section-label">Skills</div>
<div class="skills">
  {{#each this.skills}}
    <span class="skill-tag">{{this}}</span>
  {{/each}}
</div>
{{#if this.experience}}
<div class="section-label">Experience</div>
<table>
  <thead>
    <tr>
      <th>Company</th>
      <th>Title</th>
      <th>Years</th>
    </tr>
  </thead>
  <tbody>
  {{#each this.experience}}
    <tr>
      <td>{{this.company.name}}</td>
      <td>{{this.title}}</td>
      <td>{{this.years}}</td>
    </tr>
  {{/each}}
  </tbody>
</table>
{{/if}}`
}
