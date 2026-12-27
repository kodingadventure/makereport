package datasources

import (
	"context"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
	"github.com/kodingadventure/makereport/example/handlers"
)

func PaymentsList(store *handlers.Store) makereport.DataSource {
	return datasource.New(func(ctx context.Context, _ map[string]interface{}) ([]handlers.Payment, error) {
		return store.ListPayments(ctx)
	})
}
