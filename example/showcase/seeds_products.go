package showcase

import "github.com/kodingadventure/makereport"

// seedProductReviewsDemo exists to manually verify an {{#each}} nested
// inside another {{#each}} two levels deep. Each product's "reviews" field is
// itself an array of objects, so this is a real-world nested-array schema: the
// field autocomplete must offer each review's own fields inside the inner
// {{#each}}.
func seedProductReviewsDemo() *makereport.Template {
	tpl := makereport.NewTemplate("Product Reviews (nested array test)", "products")
	tpl.Description = "Nested array-in-array — each product's reviews, two levels of {{#each}} deep."

	tpl.Config.RawCSS = productReviewsCSS()
	tpl.Config.RawHTML = productReviewsHTML()

	return tpl
}

func productReviewsCSS() string {
	return `@page { size: A4; margin: 20mm; }
body { font-family: 'Lato', sans-serif; font-size: 11pt; color: #333; }
h1 { font-family: 'Montserrat', sans-serif; font-weight: 700;
  font-size: 20pt; color: #1a1a2e; margin-bottom: 12pt; }
.product-card { border: 1px solid #ddd; border-radius: 6pt;
  padding: 14pt; margin-bottom: 14pt; page-break-inside: avoid; }
.product-card h2 { font-family: 'Roboto', sans-serif; font-weight: 500;
  font-size: 14pt; color: #16213e; margin: 0 0 4pt 0; }
.category { color: #e94560; font-weight: 500; margin-bottom: 8pt;
  text-transform: capitalize; }
.section-label { font-size: 9pt; color: #888; text-transform: uppercase;
  letter-spacing: 0.5pt; margin: 10pt 0 4pt 0; }
table { width: 100%; border-collapse: collapse; }
table th { background-color: #16213e; color: white; padding: 5pt 8pt;
  text-align: left; font-size: 9pt; }
table td { padding: 4pt 8pt; border-bottom: 1px solid #eee;
  font-size: 10pt; }`
}

func productReviewsHTML() string {
	return `<h1>Product Reviews</h1>
{{#each rows}}
<div class="product-card">
  <h2>{{this.title}}</h2>
  <div class="category">{{this.category}}</div>

  <div class="section-label">Reviews</div>
  <table>
    <thead>
      <tr>
        <th>Rating</th>
        <th>Reviewer</th>
        <th>Comment</th>
      </tr>
    </thead>
    <tbody>
    {{#each this.reviews}}
      <tr>
        <td>{{this.rating}}</td>
        <td>{{this.reviewerName}}</td>
        <td>{{this.comment}}</td>
      </tr>
    {{/each}}
    </tbody>
  </table>
</div>
{{/each}}`
}
