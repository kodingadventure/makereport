package showcase

import (
	"context"
	"log"

	"github.com/kodingadventure/goweasy"
)

// Register adds the showcase data sources to gw.
func Register(gw *goweasy.Goweasy) {
	gw.RegisterDataSource("users", users())
	gw.RegisterDataSource("orders", orders())
	gw.RegisterDataSource("invoice-lines", invoiceLines())
	gw.RegisterDataSource("company-profile", companyProfile())
	gw.RegisterDataSource("employees", employees())
	gw.RegisterDataSource("invoice", invoice())
	gw.RegisterDataSource("products", products())
}

// Seed adds each showcase template whose name is not in store yet. It is safe
// to call repeatedly, and tops up a store that already holds other templates.
func Seed(store goweasy.Storage) {
	ctx := context.Background()

	have, err := templateNames(ctx, store)
	if err != nil {
		log.Printf("seed showcase: list templates: %v", err)
		return
	}

	templates := []*goweasy.Template{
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
func templateNames(ctx context.Context, store goweasy.Storage) (map[string]bool, error) {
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
