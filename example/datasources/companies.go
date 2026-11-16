package datasources

import (
	"context"
	"fmt"

	"github.com/kodingadventure/goweasy"
	"github.com/kodingadventure/goweasy/datasource"
	"github.com/kodingadventure/goweasy/example/handlers"
)

func CompaniesList(store *handlers.Store) goweasy.DataSource {
	return datasource.New(func(ctx context.Context, _ map[string]interface{}) ([]handlers.Company, error) {
		return store.ListCompanies(ctx)
	})
}

func CompanyDetail(store *handlers.Store) goweasy.DataSource {
	return datasource.New(func(ctx context.Context, params map[string]interface{}) (handlers.CompanyDetail, error) {
		id, ok := params["id"]
		if !ok {
			companies, err := store.ListCompanies(ctx)
			if err != nil {
				return handlers.CompanyDetail{}, err
			}
			if len(companies) == 0 {
				return handlers.CompanyDetail{}, fmt.Errorf("no default company available")
			}
			return store.GetCompany(ctx, companies[0].ID)
		}
		idFloat, typeOK := id.(float64)
		if !typeOK {
			return handlers.CompanyDetail{}, fmt.Errorf("invalid id type: %T", id)
		}
		return store.GetCompany(ctx, int64(idFloat))
	})
}
