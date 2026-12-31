package datasource_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
)

func fetchRow(context.Context, map[string]interface{}) (testRow, error) {
	return testRow{}, nil
}

func TestWithParams(t *testing.T) {
	declared := []makereport.DataSourceParam{
		{Name: "id", Type: makereport.ParamNumber},
		{Name: "who"},
	}
	ds := datasource.New(fetchRow, datasource.WithParams(declared...))
	declared[0].Name = "changed by the caller"

	describer, ok := ds.(makereport.ParamDescriber)
	require.True(t, ok)
	want := []makereport.DataSourceParam{{Name: "id", Type: makereport.ParamNumber}, {Name: "who"}}
	assert.Equal(t, want, describer.Params())

	describer.Params()[0].Name = "changed by a reader"
	assert.Equal(t, want, describer.Params())
}

func TestNew_WithoutParamsDeclaresNone(t *testing.T) {
	describer, ok := datasource.New(fetchRow).(makereport.ParamDescriber)
	require.True(t, ok)
	assert.Empty(t, describer.Params())
}
