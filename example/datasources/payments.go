package datasources

import (
	"context"

	"github.com/kodingadventure/goweasy"
	"github.com/kodingadventure/goweasy/datasource"
	"github.com/kodingadventure/goweasy/example/handlers"
)

func PaymentsList(store *handlers.Store) goweasy.DataSource {
	return datasource.New(func(ctx context.Context, _ map[string]interface{}) ([]handlers.Payment, error) {
		return store.ListPayments(ctx)
	})
}
