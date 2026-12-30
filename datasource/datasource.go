// Package datasource adapts plain Go functions into makereport.DataSource implementations.
package datasource

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/kodingadventure/makereport"
)

// New adapts fetchFn into a makereport.DataSource. T is inferred from fetchFn
// and may be a single struct (Fetch returns it as one object) or a slice
// (Fetch returns it as rows) — New tells the two apart at runtime via a
// JSON round-trip of the result. params is passed to fetchFn unexamined;
// New makes no assumption about param names or shapes.
func New[T any](
	fetchFn func(ctx context.Context, params map[string]interface{}) (T, error),
	opts ...Option,
) makereport.DataSource {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}
	return &adapter[T]{
		fetch:          fetchFn,
		testConnection: cfg.testConnection,
		params:         cfg.params,
	}
}

// Option configures a DataSource built by New.
type Option func(*config)

// WithTestConnection overrides the default no-op TestConnection with fn.
func WithTestConnection(fn func(ctx context.Context) error) Option {
	return func(c *config) { c.testConnection = fn }
}

// WithParams names the parameters fetchFn reads, so the designer can show them.
// They are only information: nothing checks or fills a parameter against them.
func WithParams(params ...makereport.DataSourceParam) Option {
	declared := slices.Clone(params)
	return func(c *config) { c.params = declared }
}

type config struct {
	testConnection func(ctx context.Context) error
	params         []makereport.DataSourceParam
}

type adapter[T any] struct {
	fetch          func(ctx context.Context, params map[string]interface{}) (T, error)
	testConnection func(ctx context.Context) error
	params         []makereport.DataSourceParam
}

// Params implements makereport.ParamDescriber. It is empty without WithParams.
func (a *adapter[T]) Params() []makereport.DataSourceParam {
	return slices.Clone(a.params)
}

func (a *adapter[T]) Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	v, err := a.fetch(ctx, params)
	if err != nil {
		return nil, err
	}
	return toFetchShape(v)
}

func (a *adapter[T]) TestConnection(ctx context.Context) error {
	if a.testConnection == nil {
		return nil
	}
	return a.testConnection(ctx)
}

// toFetchShape converts v into the shape makereport.DataSource.Fetch requires:
// []map[string]interface{} for rows, map[string]interface{} for a single
// object. It round-trips v through encoding/json (matching what
// earlier hand-written toMap/toSliceOfMaps helpers did) so that
// json tags, omitempty, embedded-field promotion, and custom MarshalJSON
// all behave exactly as they would for any other JSON encoding of v.
//
// A wrong shape is a PublicError, so the designer can say what is wrong. A
// marshal error is not: a custom MarshalJSON may put private text in it.
func toFetchShape(v interface{}) (interface{}, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal fetch result: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var probe interface{}
	if err := dec.Decode(&probe); err != nil {
		return nil, fmt.Errorf("unmarshal fetch result: %w", err)
	}
	probe = decodeNumbers(probe)
	switch t := probe.(type) {
	case []interface{}:
		rows := make([]map[string]interface{}, len(t))
		for i, row := range t {
			m, ok := row.(map[string]interface{})
			if !ok {
				return nil, makereport.PublicError(fmt.Errorf("row %d: expected an object, got %T", i, row))
			}
			rows[i] = m
		}
		return rows, nil
	case nil:
		// A nil slice encodes as null; it means no rows.
		if reflect.ValueOf(v).Kind() == reflect.Slice {
			return []map[string]interface{}{}, nil
		}
		return nil, unsupportedShape(probe)
	case map[string]interface{}:
		return t, nil
	default:
		return nil, unsupportedShape(probe)
	}
}

func unsupportedShape(v interface{}) error {
	return makereport.PublicError(fmt.Errorf("unsupported fetch result shape: %T", v))
}

// decodeNumbers replaces every json.Number with a float64, except an integer
// that a float64 would change, such as a 64-bit id: it stays a json.Number.
func decodeNumbers(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, e := range t {
			t[k] = decodeNumbers(e)
		}
	case []interface{}:
		for i, e := range t {
			t[i] = decodeNumbers(e)
		}
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return t
		}
		isInteger := !strings.ContainsAny(t.String(), ".eE")
		if isInteger && strconv.FormatFloat(f, 'f', 0, 64) != t.String() {
			return t
		}
		return f
	}
	return v
}
