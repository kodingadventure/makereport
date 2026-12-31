package datasources_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/example/datasources"
	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
	"github.com/kodingadventure/makereport/example/handlers"
)

// testFetch reads the fields of a data source the way the designer does, on an
// empty database, and returns the status and body of the answer.
func testFetch(
	t *testing.T, source func(*handlers.Store) makereport.DataSource, params string,
) (int, string) {
	t.Helper()
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("..", "db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	engine := makereport.New()
	engine.RegisterDataSource("source", source(handlers.NewStore(database)))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/data-sources/source/test-fetch", strings.NewReader(`{"params":`+params+`}`))
	res := httptest.NewRecorder()
	engine.Handler().ServeHTTP(res, req)
	return res.Code, res.Body.String()
}

func TestInvoiceDetail_UnknownIDSaysWhichInvoice(t *testing.T) {
	code, body := testFetch(t, datasources.InvoiceDetail, `{"id":500}`)
	if code != http.StatusInternalServerError || !strings.Contains(body, "invoice 500 not found") {
		t.Errorf("got %d %s", code, body)
	}
}

func TestInvoiceDetail_OtherErrorsStayPrivate(t *testing.T) {
	_, body := testFetch(t, datasources.InvoiceDetail, `{"id":"500"}`)
	if strings.Contains(body, "invalid id type") {
		t.Errorf("private error reached the caller: %s", body)
	}
}
