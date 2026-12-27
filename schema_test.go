package makereport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kodingadventure/makereport"
)

func TestInferSchema_Nil(t *testing.T) {
	nodes := makereport.InferSchema(nil)
	assert.Nil(t, nodes)
}

func TestInferSchema_EmptySlice(t *testing.T) {
	nodes := makereport.InferSchema([]interface{}{})
	assert.Nil(t, nodes)
	nodes = makereport.InferSchema([]map[string]interface{}{})
	assert.Nil(t, nodes)
}

func TestInferSchema_Primitives(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"id":     "42",
			"count":  3.0,
			"active": true,
			"note":   nil,
		},
	}
	nodes := makereport.InferSchema(data)

	assert.Len(t, nodes, 1)
	assert.Equal(t, "rows", nodes[0].Path)
	assert.Equal(t, "array", nodes[0].Type)

	children := indexNodes(nodes[0].Children)
	assert.Equal(t, "string", children["rows.[0].id"].Type)
	assert.Empty(t, children["rows.[0].id"].Children)
	assert.Equal(t, "number", children["rows.[0].count"].Type)
	assert.Equal(t, "boolean", children["rows.[0].active"].Type)
	assert.Equal(t, "null", children["rows.[0].note"].Type)
}

func TestInferSchema_NestedObject(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"customer": map[string]interface{}{
				"name": "Jane",
				"address": map[string]interface{}{
					"city": "Jakarta",
				},
			},
		},
	}
	nodes := makereport.InferSchema(data)

	m := flattenNodes(nodes)

	assert.Equal(t, "array", m["rows"].Type)
	assert.Equal(t, "object", m["rows.[0].customer"].Type)
	assert.Len(t, m["rows.[0].customer"].Children, 2)
	assert.Equal(t, "string", m["rows.[0].customer.name"].Type)
	assert.Equal(t, "object", m["rows.[0].customer.address"].Type)
	assert.Equal(t, "string", m["rows.[0].customer.address.city"].Type)
}

func TestInferSchema_Array(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"items": []interface{}{
				map[string]interface{}{
					"sku":   "ABC",
					"price": 15000.0,
				},
			},
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, "array", m["rows.[0].items"].Type)
	assert.Len(t, m["rows.[0].items"].Children, 2)
	assert.Equal(t, "string", m["rows.[0].items.[0].sku"].Type)
	assert.Equal(t, "number", m["rows.[0].items.[0].price"].Type)
}

func TestInferSchema_EmptyArray(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"items": []interface{}{},
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, "array", m["rows.[0].items"].Type)
	assert.Empty(t, m["rows.[0].items"].Children)
}

func TestInferSchema_MultipleRows_UsesFirstOnly(t *testing.T) {
	data := []map[string]interface{}{
		{"id": "1", "name": "Alice"},
		{"id": "2", "name": "Bob", "extra": "should-be-ignored"},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, "string", m["rows.[0].id"].Type)
	assert.Equal(t, "string", m["rows.[0].name"].Type)
	_, hasExtra := m["rows.[0].extra"]
	assert.False(t, hasExtra, "extra field from second row should not appear")
}

func TestInferSchema_FromMapDirect(t *testing.T) {
	data := map[string]interface{}{
		"title": "Report",
		"count": 10.0,
	}
	nodes := makereport.InferSchema(data)

	assert.Len(t, nodes, 2)
	m := indexNodes(nodes)
	assert.Equal(t, "string", m["title"].Type)
	assert.Equal(t, "number", m["count"].Type)
}

func TestInferSchema_FromTypedSlice(t *testing.T) {
	data := []map[string]interface{}{
		{"id": 1, "name": "John", "active": true},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, "number", m["rows.[0].id"].Type)
	assert.Equal(t, "string", m["rows.[0].name"].Type)
	assert.Equal(t, "boolean", m["rows.[0].active"].Type)
}

func TestInferSchema_ChildCount(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"a": map[string]interface{}{
				"x": 1.0,
				"y": 2.0,
			},
			"b": map[string]interface{}{
				"z": "hello",
			},
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, 2, len(m["rows.[0].a"].Children), "object 'a' should have 2 children")
	assert.Equal(t, 1, len(m["rows.[0].b"].Children), "object 'b' should have 1 child")
}

func TestInferSchema_DeepNesting(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"level1": map[string]interface{}{
				"level2": map[string]interface{}{
					"level3": "deep",
				},
			},
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	assert.Equal(t, "object", m["rows.[0].level1"].Type)
	assert.Equal(t, "object", m["rows.[0].level1.level2"].Type)
	assert.Equal(t, "string", m["rows.[0].level1.level2.level3"].Type)
}

// Complex nested object with arrays, objects, nulls, booleans, and mixed types.
func TestInferSchema_ComplexNested(t *testing.T) {
	data := []map[string]interface{}{
		{
			"id": 1,
			"customer": map[string]interface{}{
				"name": "John",
				"address": map[string]interface{}{
					"city": "Jakarta",
					"zip":  "12345",
				},
			},
			"items": []interface{}{
				map[string]interface{}{
					"sku":   "A-100",
					"price": 25000.0,
				},
				map[string]interface{}{
					"sku":   "B-200",
					"price": 15000.0,
				},
			},
			"notes":    nil,
			"shipped":  true,
			"tags":     []interface{}{},
			"discount": 0.0,
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	// Root array wrapper
	assert.Equal(t, "array", m["rows"].Type)
	assert.Equal(t, "rows", m["rows"].Path)

	// Row-level primitives
	assert.Equal(t, "number", m["rows.[0].id"].Type)
	assert.Equal(t, "boolean", m["rows.[0].shipped"].Type)
	assert.Equal(t, "null", m["rows.[0].notes"].Type)
	assert.Equal(t, "number", m["rows.[0].discount"].Type)

	// Nested object
	assert.Equal(t, "object", m["rows.[0].customer"].Type)
	assert.Equal(t, "string", m["rows.[0].customer.name"].Type)
	assert.Equal(t, "object", m["rows.[0].customer.address"].Type)
	assert.Equal(t, "string", m["rows.[0].customer.address.city"].Type)
	assert.Equal(t, "string", m["rows.[0].customer.address.zip"].Type)

	// Nested array with items
	assert.Equal(t, "array", m["rows.[0].items"].Type)
	assert.Len(t, m["rows.[0].items"].Children, 2)
	assert.Equal(t, "string", m["rows.[0].items.[0].sku"].Type)
	assert.Equal(t, "number", m["rows.[0].items.[0].price"].Type)

	// Empty array
	assert.Equal(t, "array", m["rows.[0].tags"].Type)
	assert.Empty(t, m["rows.[0].tags"].Children)
}

// Two-level-nested array (array field inside each row's items, e.g. dummyjson-products' reviews).
func TestInferSchema_TwoLevelNestedArray(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{
			"category": "beauty",
			"reviews": []interface{}{
				map[string]interface{}{
					"rating":       3.0,
					"comment":      "Would not recommend!",
					"reviewerName": "Eleanor Collins",
				},
			},
		},
	}
	nodes := makereport.InferSchema(data)
	m := flattenNodes(nodes)

	// The reviews array's children are the review's own fields directly,
	// mirroring the root "rows" array's shape at the next nesting level.
	assert.Equal(t, "array", m["rows.[0].reviews"].Type)
	assert.Len(t, m["rows.[0].reviews"].Children, 3)
	assert.Equal(t, "number", m["rows.[0].reviews.[0].rating"].Type)
	assert.Equal(t, "string", m["rows.[0].reviews.[0].comment"].Type)
	assert.Equal(t, "string", m["rows.[0].reviews.[0].reviewerName"].Type)
	_, hasWrapper := m["rows.[0].reviews.[0]"]
	assert.False(t, hasWrapper, "no intermediate wrapper node should exist")

	fields := makereport.SchemaToFields(nodes)
	names := make(map[string]string)
	for _, f := range fields {
		names[f.Name] = f.Type
	}
	assert.Equal(t, "string", names["category"])
	assert.Equal(t, "float", names["reviews.[0].rating"])
	assert.Equal(t, "string", names["reviews.[0].comment"])
	assert.Equal(t, "string", names["reviews.[0].reviewerName"])
	assert.Len(t, fields, 4)
}

// SchemaToFields

func TestSchemaToFields_Flat(t *testing.T) {
	schema := []makereport.SchemaNode{
		{Path: "id", Type: "number"},
		{Path: "name", Type: "string"},
		{Path: "active", Type: "boolean"},
	}
	fields := makereport.SchemaToFields(schema)

	assert.Len(t, fields, 3)
	assert.Equal(t, "id", fields[0].Name)
	assert.Equal(t, "float", fields[0].Type)
	assert.Equal(t, "name", fields[1].Name)
	assert.Equal(t, "string", fields[1].Type)
	assert.Equal(t, "active", fields[2].Name)
	assert.Equal(t, "boolean", fields[2].Type)
}

func TestSchemaToFields_Nested(t *testing.T) {
	schema := []makereport.SchemaNode{
		{Path: "customer", Type: "object", Children: []makereport.SchemaNode{
			{Path: "customer.name", Type: "string"},
			{Path: "customer.age", Type: "number"},
		}},
		{Path: "status", Type: "string"},
	}
	fields := makereport.SchemaToFields(schema)

	assert.Len(t, fields, 3)
	m := make(map[string]string)
	for _, f := range fields {
		m[f.Name] = f.Type
	}
	assert.Equal(t, "string", m["customer.name"])
	assert.Equal(t, "float", m["customer.age"])
	assert.Equal(t, "string", m["status"])
}

func TestSchemaToFields_Null(t *testing.T) {
	schema := []makereport.SchemaNode{
		{Path: "note", Type: "null"},
	}
	fields := makereport.SchemaToFields(schema)

	assert.Len(t, fields, 1)
	assert.Equal(t, "string", fields[0].Type, "null should map to string")
}

func TestSchemaToFields_RowsWrapper(t *testing.T) {
	schema := []makereport.SchemaNode{
		{Path: "rows", Type: "array", Children: []makereport.SchemaNode{
			{Path: "rows.[0].id", Type: "number"},
			{Path: "rows.[0].name", Type: "string"},
			{Path: "rows.[0].active", Type: "boolean"},
		}},
	}
	fields := makereport.SchemaToFields(schema)

	assert.Len(t, fields, 3)
	// Prefix rows.[0]. should be stripped
	m := make(map[string]string)
	for _, f := range fields {
		m[f.Name] = f.Type
	}
	assert.Equal(t, "float", m["id"])
	assert.Equal(t, "string", m["name"])
	assert.Equal(t, "boolean", m["active"])
}

func TestSchemaToFields_RowsWrapperNested(t *testing.T) {
	schema := []makereport.SchemaNode{
		{Path: "rows", Type: "array", Children: []makereport.SchemaNode{
			{Path: "rows.[0].customer", Type: "object", Children: []makereport.SchemaNode{
				{Path: "rows.[0].customer.name", Type: "string"},
				{Path: "rows.[0].customer.age", Type: "number"},
			}},
			{Path: "rows.[0].items", Type: "array", Children: []makereport.SchemaNode{
				{Path: "rows.[0].items.[0].sku", Type: "string"},
				{Path: "rows.[0].items.[0].price", Type: "number"},
			}},
		}},
	}
	fields := makereport.SchemaToFields(schema)

	assert.Len(t, fields, 4)
	m := make(map[string]string)
	for _, f := range fields {
		m[f.Name] = f.Type
	}
	assert.Equal(t, "string", m["customer.name"])
	assert.Equal(t, "float", m["customer.age"])
	assert.Equal(t, "string", m["items.[0].sku"])
	assert.Equal(t, "float", m["items.[0].price"])
}

// Helpers

func indexNodes(nodes []makereport.SchemaNode) map[string]makereport.SchemaNode {
	m := make(map[string]makereport.SchemaNode)
	for _, n := range nodes {
		m[n.Path] = n
	}
	return m
}

func flattenNodes(nodes []makereport.SchemaNode) map[string]makereport.SchemaNode {
	m := make(map[string]makereport.SchemaNode)
	var walk func([]makereport.SchemaNode)
	walk = func(xs []makereport.SchemaNode) {
		for _, n := range xs {
			m[n.Path] = n
			walk(n.Children)
		}
	}
	walk(nodes)
	return m
}

func TestInferSchema_ChildrenSortedAlphabetically(t *testing.T) {
	row := map[string]interface{}{
		"zeta":  "z",
		"alpha": 1.0,
		"mike":  true,
		"bravo": map[string]interface{}{
			"yankee":  "y",
			"charlie": "c",
			"xray":    nil,
			"delta":   "d",
			"echo":    "e",
		},
		"golf":  "g",
		"hotel": []interface{}{map[string]interface{}{"sierra": 1.0, "papa": "p", "lima": "l", "kilo": "k", "juliet": "j"}},
	}

	expectedTop := []string{
		"rows.[0].alpha", "rows.[0].bravo", "rows.[0].golf",
		"rows.[0].hotel", "rows.[0].mike", "rows.[0].zeta",
	}
	expectedNested := []string{
		"rows.[0].bravo.charlie", "rows.[0].bravo.delta", "rows.[0].bravo.echo",
		"rows.[0].bravo.xray", "rows.[0].bravo.yankee",
	}
	expectedArrayItem := []string{
		"rows.[0].hotel.[0].juliet", "rows.[0].hotel.[0].kilo", "rows.[0].hotel.[0].lima",
		"rows.[0].hotel.[0].papa", "rows.[0].hotel.[0].sierra",
	}

	for i := 0; i < 20; i++ {
		nodes := makereport.InferSchema([]map[string]interface{}{row})
		if !assert.Len(t, nodes, 1) {
			return
		}
		top := nodes[0].Children
		paths := make([]string, 0, len(top))
		for _, n := range top {
			paths = append(paths, n.Path)
		}
		assert.Equal(t, expectedTop, paths, "top-level order, call %d", i)

		byPath := indexNodes(top)
		assert.Equal(t, expectedNested, childPaths(byPath["rows.[0].bravo"]), "nested order, call %d", i)
		assert.Equal(t, expectedArrayItem, childPaths(byPath["rows.[0].hotel"]), "array item order, call %d", i)
	}
}

func childPaths(n makereport.SchemaNode) []string {
	paths := make([]string, 0, len(n.Children))
	for _, c := range n.Children {
		paths = append(paths, c.Path)
	}
	return paths
}
