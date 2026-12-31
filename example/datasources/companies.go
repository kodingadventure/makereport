package datasources

import (
	"context"
	"errors"
	"fmt"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
	"github.com/kodingadventure/makereport/example/handlers"
)

func CompaniesList(store *handlers.Store) makereport.DataSource {
	return datasource.New(func(ctx context.Context, _ map[string]interface{}) ([]handlers.Company, error) {
		return store.ListCompanies(ctx)
	})
}

func CompanyDetail(store *handlers.Store) makereport.DataSource {
	return datasource.New(func(ctx context.Context, params map[string]interface{}) (handlers.CompanyDetail, error) {
		id, ok := params["id"]
		if !ok {
			companies, err := store.ListCompanies(ctx)
			if err != nil {
				return handlers.CompanyDetail{}, err
			}
			if len(companies) == 0 {
				return handlers.CompanyDetail{}, makereport.PublicError(errors.New(`no companies yet; run "moon run example:seed"`))
			}
			return store.GetCompany(ctx, companies[0].ID)
		}
		idFloat, typeOK := id.(float64)
		if !typeOK {
			return handlers.CompanyDetail{}, fmt.Errorf("invalid id type: %T", id)
		}
		company, err := store.GetCompany(ctx, int64(idFloat))
		// The designer shows this to whoever typed the id.
		if errors.Is(err, handlers.ErrNotFound) {
			err = makereport.PublicError(fmt.Errorf("company %d not found", int64(idFloat)))
		}
		return company, err
	}, datasource.WithParams(makereport.DataSourceParam{Name: "id", Type: makereport.ParamNumber}))
}
