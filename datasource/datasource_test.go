package datasource_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kodingadventure/makereport"

	"github.com/kodingadventure/makereport/datasource"
)

type testRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type testDetail struct {
	testRow
	Extra string `json:"extra"`
}

func TestNew_Fetch_SliceOfStructs(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]testRow, error) {
		return []testRow{
			{ID: "1", Name: "Alice"},
			{ID: "2", Name: "Bob"},
		}, nil
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.NoError(t, err)

	rows, ok := result.([]map[string]interface{})
	assert.True(t, ok, "expected []map[string]interface{}, got %T", result)
	assert.Len(t, rows, 2)
	assert.Equal(t, "1", rows[0]["id"])
	assert.Equal(t, "Alice", rows[0]["name"])
	assert.Equal(t, "2", rows[1]["id"])
	assert.Equal(t, "Bob", rows[1]["name"])
}

func TestNew_Fetch_SingleStruct(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) (testRow, error) {
		return testRow{ID: "42", Name: "Widget"}, nil
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.NoError(t, err)

	obj, ok := result.(map[string]interface{})
	assert.True(t, ok, "expected map[string]interface{}, got %T", result)
	assert.Equal(t, "42", obj["id"])
	assert.Equal(t, "Widget", obj["name"])
}

func TestNew_Fetch_ErrorPropagatedUnchanged(t *testing.T) {
	sentinel := errors.New("fetch boom")
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]testRow, error) {
		return nil, sentinel
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.Nil(t, result)
	assert.True(t, errors.Is(err, sentinel), "expected sentinel error, got %v", err)
}

func TestNew_Fetch_UnsupportedShape(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "slice of non-objects",
			run: func(t *testing.T) {
				ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]int, error) {
					return []int{1, 2, 3}, nil
				})
				result, err := ds.Fetch(context.Background(), nil)
				assert.Nil(t, result)
				assert.ErrorContains(t, err, "row 0")
				assert.ErrorContains(t, err, "float64")
			},
		},
		{
			name: "bare scalar",
			run: func(t *testing.T) {
				ds := datasource.New(func(_ context.Context, _ map[string]interface{}) (string, error) {
					return "not an object", nil
				})
				result, err := ds.Fetch(context.Background(), nil)
				assert.Nil(t, result)
				assert.ErrorContains(t, err, "string")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestNew_Fetch_UnsupportedShapeIsPublic(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]int, error) {
		return []int{1}, nil
	})
	engine := makereport.New()
	engine.RegisterDataSource("numbers", ds)

	req := httptest.NewRequest(http.MethodPost, "/api/data-sources/numbers/test-fetch", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.Handler().ServeHTTP(rec, req)

	assert.Contains(t, rec.Body.String(), "row 0: expected an object, got float64")
}

func TestNew_TestConnection_DefaultsToNoOp(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]testRow, error) {
		return nil, nil
	})

	assert.NoError(t, ds.TestConnection(context.Background()))
}

func TestNew_TestConnection_WithOptionError(t *testing.T) {
	sentinel := errors.New("connection boom")
	ds := datasource.New(
		func(_ context.Context, _ map[string]interface{}) ([]testRow, error) { return nil, nil },
		datasource.WithTestConnection(func(_ context.Context) error { return sentinel }),
	)

	assert.True(t, errors.Is(ds.TestConnection(context.Background()), sentinel))
}

func TestNew_TestConnection_WithOptionSuccess(t *testing.T) {
	ds := datasource.New(
		func(_ context.Context, _ map[string]interface{}) ([]testRow, error) { return nil, nil },
		datasource.WithTestConnection(func(_ context.Context) error { return nil }),
	)

	assert.NoError(t, ds.TestConnection(context.Background()))
}

func TestNew_Fetch_EmbeddedStructFieldPromotion(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) (testDetail, error) {
		return testDetail{
			testRow: testRow{ID: "7", Name: "Gadget"},
			Extra:   "bonus",
		}, nil
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.NoError(t, err)

	obj, ok := result.(map[string]interface{})
	assert.True(t, ok, "expected map[string]interface{}, got %T", result)
	assert.Equal(t, "7", obj["id"])
	assert.Equal(t, "Gadget", obj["name"])
	assert.Equal(t, "bonus", obj["extra"])
}

func TestNew_Fetch_NilSliceIsNoRows(t *testing.T) {
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]testRow, error) {
		return nil, nil
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.NoError(t, err)
	assert.Equal(t, []map[string]interface{}{}, result)
}

func TestNew_Fetch_NilPointerAndMapStayErrors(t *testing.T) {
	pointer := datasource.New(func(_ context.Context, _ map[string]interface{}) (*testRow, error) {
		return nil, nil
	})
	object := datasource.New(func(_ context.Context, _ map[string]interface{}) (map[string]string, error) {
		return nil, nil
	})

	for _, ds := range []makereport.DataSource{pointer, object} {
		result, err := ds.Fetch(context.Background(), nil)
		assert.Nil(t, result)
		assert.Error(t, err)
	}
}

func TestNew_Fetch_KeepsLargeIntegersExact(t *testing.T) {
	type row struct {
		ID    int64          `json:"id"`
		Max   uint64         `json:"max"`
		Small int            `json:"small"`
		Price float64        `json:"price"`
		Sub   map[string]any `json:"sub"`
	}
	ds := datasource.New(func(_ context.Context, _ map[string]interface{}) ([]row, error) {
		return []row{{
			ID: 9007199254740993, Max: 18446744073709551615, Small: 7, Price: 1.5,
			Sub: map[string]any{"ids": []int64{-9007199254740993}},
		}}, nil
	})

	result, err := ds.Fetch(context.Background(), nil)
	assert.NoError(t, err)
	assert.Equal(t, []map[string]interface{}{{
		"id":    json.Number("9007199254740993"),
		"max":   json.Number("18446744073709551615"),
		"small": 7.0,
		"price": 1.5,
		"sub":   map[string]interface{}{"ids": []interface{}{json.Number("-9007199254740993")}},
	}}, result)
}
