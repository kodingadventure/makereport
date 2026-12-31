package datasources

import (
	"context"
	"errors"
	"fmt"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
	"github.com/kodingadventure/makereport/example/handlers"
)

func InvoicesList(store *handlers.Store) makereport.DataSource {
	return datasource.New(func(ctx context.Context, _ map[string]interface{}) ([]handlers.Invoice, error) {
		invoices, _, err := store.ListInvoices(ctx, handlers.ListParams{})
		return invoices, err
	})
}

type invoiceDetail struct {
	handlers.Invoice
	Company handlers.CompanyDetail `json:"company"`
}

func InvoiceDetail(store *handlers.Store) makereport.DataSource {
	return datasource.New(func(ctx context.Context, params map[string]interface{}) (invoiceDetail, error) {
		id, ok := params["id"]
		var inv handlers.Invoice
		var err error
		if !ok {
			// When called from the designer for field discovery or preview, the
			// "id" param is absent. Return the first available invoice so the
			// designer can still infer the schema and render a sample.
			var invoices []handlers.Invoice
			invoices, _, err = store.ListInvoices(ctx, handlers.ListParams{Limit: 1})
			if err == nil && len(invoices) == 0 {
				err = makereport.PublicError(errors.New(`no invoices yet; run "moon run example:seed"`))
			} else if err == nil {
				inv = invoices[0]
			}
		} else {
			idFloat, typeOK := id.(float64)
			if !typeOK {
				return invoiceDetail{}, fmt.Errorf("invalid id type: %T", id)
			}
			inv, err = store.GetInvoice(ctx, int64(idFloat))
			// The designer shows this to whoever typed the id.
			if errors.Is(err, handlers.ErrNotFound) {
				err = makereport.PublicError(fmt.Errorf("invoice %d not found", int64(idFloat)))
			}
		}
		if err != nil {
			return invoiceDetail{}, err
		}

		company, err := store.GetCompany(ctx, inv.CompanyID)
		if err != nil {
			return invoiceDetail{}, err
		}
		return invoiceDetail{Invoice: inv, Company: company}, nil
	}, datasource.WithParams(makereport.DataSourceParam{Name: "id", Type: makereport.ParamNumber}))
}
