package showcase

import (
	"context"
	"log"

	"github.com/kodingadventure/makereport"
)

// Register adds the showcase data sources to engine.
func Register(engine *makereport.Engine) {
	engine.RegisterDataSource("users", users())
	engine.RegisterDataSource("orders", orders())
	engine.RegisterDataSource("invoice-lines", invoiceLines())
	engine.RegisterDataSource("company-profile", companyProfile())
	engine.RegisterDataSource("employees", employees())
	engine.RegisterDataSource("invoice", invoice())
	engine.RegisterDataSource("products", products())
}

// Seed adds each showcase template whose name is not in store yet. It is safe
// to call repeatedly, and tops up a store that already holds other templates.
func Seed(store makereport.Storage) {
	ctx := context.Background()

	have, err := templateNames(ctx, store)
	if err != nil {
		log.Printf("seed showcase: list templates: %v", err)
		return
	}

	templates := []*makereport.Template{
		seedContinuationNoticeDemo(),
		seedConditionalCSSDemo(),
		seedFontShowcaseDemo(),
		seedCompanyProfileDemo(),
		seedEmployeeProfileDemo(),
		seedInvoiceLetterheadDemo(),
		seedProductReviewsDemo(),
	}
	for _, tpl := range templates {
		if have[tpl.Name] {
			continue
		}
		if err := store.Create(ctx, tpl); err != nil {
			log.Printf("seed showcase template %q: %v", tpl.Name, err)
		}
	}
}

// templateNames pages through store.List, since a storage may cap the page
// size when no limit is given.
func templateNames(ctx context.Context, store makereport.Storage) (map[string]bool, error) {
	const pageSize = 100
	names := make(map[string]bool)
	for skip := 0; ; skip += pageSize {
		page, err := store.List(ctx, skip, pageSize)
		if err != nil {
			return nil, err
		}
		for _, t := range page {
			names[t.Name] = true
		}
		if len(page) < pageSize {
			return names, nil
		}
	}
}
