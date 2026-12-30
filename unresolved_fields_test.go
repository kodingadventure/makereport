package makereport

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestFindUnresolvedFields_FlagsMissingPlainPath(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `<p>{{this.company.name}}</p><p>{{this.company.email}}</p>`,
	}, map[string]interface{}{
		"company": map[string]interface{}{"name": "Acme"},
	})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 1 || got[0] != "company.email" {
		t.Errorf("expected [company.email], got %v", got)
	}
}

func TestFindUnresolvedFields_DoesNotFlagLegitimatelyEmptyValue(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `<p>{{this.invoice.notes}}</p>`,
	}, map[string]interface{}{
		"invoice": map[string]interface{}{"notes": ""},
	})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected no unresolved fields for an existing-but-empty key, got %v", got)
	}
}

func TestFindUnresolvedFields_SkipsBareSingleWordPath(t *testing.T) {
	engine := New()

	// {{name}} (no "this." prefix, single part) is ambiguous with a
	// zero-arg helper call — must not be flagged even when missing.
	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `<p>{{name}}</p>`,
	}, map[string]interface{}{})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected bare single-word path to be skipped, got %v", got)
	}
}

func TestFindUnresolvedFields_SkipsHelperCallsAndConditionals(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{uppercase this.missing.field}}{{#if this.missing.flag}}x{{/if}}`,
	}, map[string]interface{}{})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected helper-call args and block conditionals to be skipped, got %v", got)
	}
}

func TestFindUnresolvedFields_ChecksEachBlockItemsBestEffort(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{#each this.items}}{{this.sku}} {{this.qty}}{{/each}}`,
	}, map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"sku": "A1", "qty": 2},
			map[string]interface{}{"sku": "A2"},
		},
	})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 1 || got[0] != "qty" {
		t.Errorf("expected [qty] (missing on second item), got %v", got)
	}
}

func TestFindUnresolvedFields_ChecksEachOverBareThisOnObject(t *testing.T) {
	engine := New()

	// {{#each this}} over a plain (non-array) root object iterates its
	// top-level values, per raymond's #each-on-object semantics.
	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{#each this}}{{this.name}} {{this.tax_foo}}{{/each}}`,
	}, map[string]interface{}{
		"company": map[string]interface{}{"name": "Acme"},
	})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 1 || got[0] != "tax_foo" {
		t.Errorf("expected [tax_foo], got %v", got)
	}
}

func TestFindUnresolvedFields_ChecksEachOverWrappedRows(t *testing.T) {
	engine := New()

	// Array-shaped top-level data gets wrapped as {rows: [...]} (see
	// wrapTemplateContext) — the correctly-authored pattern for iterating
	// it is {{#each this.rows}}, not the bare {{#each this}} (which would
	// iterate the wrapper object itself, not each row).
	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{#each this.rows}}{{this.name}} {{this.tax_foo}}{{/each}}`,
	}, []interface{}{
		map[string]interface{}{"name": "Acme"},
	})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 1 || got[0] != "tax_foo" {
		t.Errorf("expected [tax_foo], got %v", got)
	}
}

func TestFindUnresolvedFields_SkipsEachWhenSourceUnresolved(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{#each this.missingList}}{{this.missingField}}{{/each}}`,
	}, map[string]interface{}{})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected no flags when the each source itself doesn't resolve, got %v", got)
	}
}

func TestFindUnresolvedFields_ChecksHeaderAndFooterToo(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHeaderHTML: `{{this.header.missing}}`,
		RawHTML:       `<p>ok</p>`,
		RawFooterHTML: `{{this.footer.missing}}`,
	}, map[string]interface{}{})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 unresolved fields across header+footer, got %v", got)
	}
}

func TestFindUnresolvedFields_DeduplicatesRepeatedPath(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), &ReportConfig{
		RawHTML: `{{this.company.name}} {{this.company.name}}`,
	}, map[string]interface{}{})
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected duplicate occurrences to collapse to one entry, got %v", got)
	}
}

func TestFindUnresolvedFields_NilConfig(t *testing.T) {
	engine := New()

	got, err := engine.FindUnresolvedFields(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("FindUnresolvedFields failed: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil result for nil config, got %v", got)
	}
}

// Every template is rendered too, so the check cannot drift from raymond.
func TestFindUnresolvedFields_FollowsTheRender(t *testing.T) {
	data := map[string]interface{}{
		"currency": "IDR",
		"rows": []interface{}{
			map[string]interface{}{"customer": "A", "tags": []interface{}{"x", "y"}},
			map[string]interface{}{"customer": "B"},
		},
		"company": map[string]interface{}{"name": "Acme", "address": map[string]interface{}{"city": "Solo"}},
		"empty":   map[string]interface{}{},
	}
	for _, tc := range []struct {
		tpl, prints string
		want        []string
	}{
		{`{{rows.[0].customer}}`, "A", nil},
		{`{{rows.[0].tags.[1]}}`, "y", nil},
		{`{{rows.[0].custmer}}`, "", []string{"rows.[0].custmer"}},
		{`{{rows.[2].customer}}`, "", []string{"rows.[2].customer"}},
		{`{{#each rows.[0].tags}}{{this}}{{/each}}`, "xy", nil},
		{`{{#with company}}{{this.name}}{{/with}}`, "Acme", nil},
		{`{{#with company}}{{address.city}}{{/with}}`, "Solo", nil},
		{`{{#with company}}{{this.nmae}}{{/with}}`, "", []string{"nmae"}},
		{`{{#with company.address}}{{this.city}}{{/with}}`, "Solo", nil},
		{`{{#with rows.[1]}}{{this.customer}}{{/with}}`, "B", nil},
		{`{{#with company}}{{#with this.address}}{{this.city}}{{this.zip}}{{/with}}{{/with}}`, "Solo", []string{"zip"}},
		// raymond falls back to the outer contexts.
		{`{{#with company}}{{this.currency}}{{/with}}`, "IDR", nil},
		{`{{#each rows}}{{this.currency}}{{/each}}`, "IDRIDR", nil},
		{`{{#with company as |c|}}{{c.name}}{{c.nmae}}{{/with}}`, "Acme", []string{"c.nmae"}},
		{`{{#each rows as |r|}}{{r.customer}}{{/each}}`, "AB", nil},
		// A body that is not printed is not checked; its else branch is.
		{`{{#with missing}}{{this.name}}{{else}}{{this.nope}}{{/with}}`, "", []string{"nope"}},
		{`{{#with empty}}{{this.name}}{{else}}{{company.name}}{{/with}}`, "Acme", nil},
		{`{{#with rows}}{{this.customer}}{{/with}}`, "AB", nil},
	} {
		t.Run(tc.tpl, func(t *testing.T) {
			engine := New()
			config := &ReportConfig{RawHTML: "<main>" + tc.tpl + "</main>"}
			got, err := engine.FindUnresolvedFields(context.Background(), config, data)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("unresolved: got %v, want %v", got, tc.want)
			}
			html, err := engine.RenderHTML(context.Background(), config, data)
			if err != nil {
				t.Fatal(err)
			}
			if want := "<main>" + tc.prints + "</main>"; !strings.Contains(html, want) {
				t.Errorf("render: want %s in %s", want, html[strings.Index(html, "<main>"):])
			}
		})
	}
}
