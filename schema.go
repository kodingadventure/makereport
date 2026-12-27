package makereport

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// InferSchema derives a schema tree from sample data rows. It inspects only
// the first row (all rows are assumed to share the same shape). The returned
// SchemaNode slice is ready for field pickers and autocomplete.
//
// When data is an array (the common case from DataSource.Fetch), the tree is
// wrapped in a "rows" array node matching the renderer's data shape. Leaf
// paths use the "[0]" convention for array items, e.g. "rows.[0].items.[0].id".
func InferSchema(data interface{}) []SchemaNode {
	if data == nil {
		return nil
	}
	switch v := data.(type) {
	case []map[string]interface{}:
		if len(v) == 0 {
			return nil
		}
		children := rowFields(v[0], "rows.[0].")
		return []SchemaNode{{
			Path:     "rows",
			Type:     "array",
			Children: children,
		}}
	case []interface{}:
		if len(v) == 0 {
			return nil
		}
		if m, ok := v[0].(map[string]interface{}); ok {
			children := rowFields(m, "rows.[0].")
			return []SchemaNode{{
				Path:     "rows",
				Type:     "array",
				Children: children,
			}}
		}
		return nil
	default:
		m, ok := data.(map[string]interface{})
		if !ok {
			return nil
		}
		return rowFields(m, "")
	}
}

// rowFields builds a flat schema from a single row map, prefixing every path.
func rowFields(m map[string]interface{}, prefix string) []SchemaNode {
	// Go maps have no insertion order, so keys are visited alphabetically to
	// keep Children order stable across calls.
	nodes := make([]SchemaNode, 0, len(m))
	for _, key := range slices.Sorted(maps.Keys(m)) {
		nodes = append(nodes, inferNode(key, m[key], prefix))
	}
	return nodes
}

// inferNode recursively builds a single SchemaNode from a key and its value.
// parentPath is the dot-separated path prefix (including the trailing dot for
// non-root calls, e.g. "rows.[0].", "rows.[0].customer.").
func inferNode(key string, val interface{}, parentPath string) SchemaNode {
	path := parentPath + key
	node := SchemaNode{Path: path}

	switch v := val.(type) {
	case nil:
		node.Type = "null"
	case bool:
		node.Type = "boolean"
	case float64:
		node.Type = "number"
	case int:
		node.Type = "number"
	case int64:
		node.Type = "number"
	case json.Number:
		node.Type = "number"
	case string:
		node.Type = "string"
	case map[string]interface{}:
		node.Type = "object"
		prefix := path + "."
		children := make([]SchemaNode, 0, len(v))
		for _, k := range slices.Sorted(maps.Keys(v)) {
			children = append(children, inferNode(k, v[k], prefix))
		}
		node.Children = children
	case []interface{}:
		node.Type = "array"
		prefix := path + "."
		if len(v) > 0 {
			if m, ok := v[0].(map[string]interface{}); ok {
				node.Children = rowFields(m, prefix+"[0].")
			} else {
				node.Children = []SchemaNode{inferNode("[0]", v[0], prefix)}
			}
		}
	default:
		node.Type = fmt.Sprintf("%T", val)
	}

	return node
}

// SchemaToFields flattens a SchemaNode tree into the legacy []Field format.
// Only leaf nodes (string, number, boolean, null) produce entries.
// When the tree is a single "rows" array node (from InferSchema on array data),
// the "rows.[0]." prefix is stripped so field names stay flat (e.g. "id"
// instead of "rows.[0].id", "customer.name" instead of "rows.[0].customer.name").
func SchemaToFields(schema []SchemaNode) []Field {
	if len(schema) == 1 && schema[0].Type == "array" && schema[0].Path == "rows" {
		return flattenNodes(schema[0].Children, "rows.[0].")
	}
	return flattenNodes(schema, "")
}

func flattenNodes(nodes []SchemaNode, stripPrefix string) []Field {
	var fields []Field
	for _, n := range nodes {
		switch n.Type {
		case "object", "array":
			if len(n.Children) > 0 {
				fields = append(fields, flattenNodes(n.Children, stripPrefix)...)
			}
		default:
			name := n.Path
			if stripPrefix != "" && strings.HasPrefix(name, stripPrefix+".") {
				name = name[len(stripPrefix)+1:]
			} else if stripPrefix != "" && strings.HasPrefix(name, stripPrefix) {
				name = name[len(stripPrefix):]
			}
			ft := n.Type
			if ft == "number" {
				ft = "float"
			}
			if ft == "null" {
				ft = "string"
			}
			fields = append(fields, Field{
				Name:  name,
				Type:  ft,
				Label: name,
			})
		}
	}
	return fields
}
