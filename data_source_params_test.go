package makereport_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
)

// plainSource is a hand-written DataSource that does not name its parameters.
type plainSource struct{}

func (plainSource) Fetch(context.Context, map[string]interface{}) (interface{}, error) {
	return map[string]interface{}{}, nil
}

func (plainSource) TestConnection(context.Context) error { return nil }

// describedSource is a hand-written DataSource that does.
type describedSource struct {
	plainSource
	params []makereport.DataSourceParam
}

func (s describedSource) Params() []makereport.DataSourceParam { return s.params }

func listDataSources(t *testing.T, sources map[string]makereport.DataSource) string {
	t.Helper()
	engine := makereport.New()
	for name, source := range sources {
		engine.RegisterDataSource(name, source)
	}
	w := httptest.NewRecorder()
	engine.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/data-sources", nil))
	require.Equal(t, http.StatusOK, w.Code)
	return w.Body.String()
}

func TestListDataSources_DeclaredParams(t *testing.T) {
	fetch := func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
		return nil, nil
	}
	own := describedSource{params: []makereport.DataSourceParam{
		{Name: "who"},
		{Name: "paid", Type: makereport.ParamBoolean},
	}}

	for name, tc := range map[string]struct {
		source makereport.DataSource
		want   string
	}{
		"hand-written without the interface": {plainSource{}, `{}`},
		"adapter without WithParams":         {datasource.New(fetch), `{}`},
		"interface naming nothing":           {describedSource{}, `{}`},
		"adapter with WithParams": {
			datasource.New(fetch, datasource.WithParams(makereport.DataSourceParam{Name: "id", Type: makereport.ParamNumber})),
			`{"orders":[{"name":"id","type":"number"}]}`,
		},
		"hand-written with the interface, empty type is text": {
			own, `{"orders":[{"name":"who","type":"text"},{"name":"paid","type":"boolean"}]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			body := listDataSources(t, map[string]makereport.DataSource{"orders": tc.source})
			assert.JSONEq(t, `{"data":["orders"],"params":`+tc.want+`}`, body)
		})
	}
	assert.Empty(t, own.params[0].Type, "the data source's own slice must not change")
}

func TestListDataSources_NoSources(t *testing.T) {
	assert.JSONEq(t, `{"data":[],"params":{}}`, listDataSources(t, nil))
}
