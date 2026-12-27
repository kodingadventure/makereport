package makereport

import (
	"context"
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
