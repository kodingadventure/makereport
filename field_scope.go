package makereport

import (
	"strconv"
	"strings"

	"github.com/aymerick/raymond/ast"
)

// fieldScope is the chain of contexts that raymond looks a field path up in,
// innermost first. Each #each item and #with value adds one.
type fieldScope struct {
	parent *fieldScope
	ctx    interface{}
	// blockParam is the name from {{#with x as |name|}}, empty when unused.
	blockParam string
}

// enter returns the scope inside a block whose body is program and whose
// `this` is ctx. Like raymond, a null value does not become a context.
func (s *fieldScope) enter(program *ast.Program, ctx interface{}) *fieldScope {
	if ctx == nil {
		return s
	}
	inner := &fieldScope{parent: s, ctx: ctx}
	if program != nil && len(program.BlockParams) > 0 {
		inner.blockParam = program.BlockParams[0]
	}
	return inner
}

// resolve looks parts up the way raymond does: block parameters win, then the
// innermost context that has the first part decides, even when a later part is
// missing there. No parts at all is `this`.
func (s *fieldScope) resolve(parts []string) (interface{}, bool) {
	if len(parts) == 0 {
		if s == nil {
			return nil, false
		}
		return s.ctx, true
	}
	for scope := s; scope != nil; scope = scope.parent {
		if scope.blockParam != "" && scope.blockParam == parts[0] {
			value, _, found := resolveInContext(scope.ctx, parts[1:])
			return value, found
		}
	}
	for scope := s; scope != nil; scope = scope.parent {
		if value, decided, found := resolveInContext(scope.ctx, parts); decided {
			return value, found
		}
	}
	return nil, false
}

// resolveInContext resolves parts against one context. decided is false when
// not even the first part exists, so an outer context may still have it.
// raymond applies a path to every item of a context that is an array.
func resolveInContext(ctx interface{}, parts []string) (value interface{}, decided, found bool) {
	if len(parts) == 0 {
		return ctx, true, true
	}
	items, isArray := ctx.([]interface{})
	if !isArray {
		value, depth := resolveFieldPath(ctx, parts)
		return value, depth > 0, depth == len(parts)
	}
	var values []interface{}
	for _, item := range items {
		if value, depth := resolveFieldPath(item, parts); depth == len(parts) {
			values = append(values, value)
		}
	}
	return values, true, len(values) > 0
}

// resolveFieldPath walks parts as successive map keys and array indexes. depth
// is how many of them exist; value is only set when all do.
func resolveFieldPath(ctx interface{}, parts []string) (value interface{}, depth int) {
	current := ctx
	for i, part := range parts {
		next, ok := fieldValue(current, part)
		if !ok {
			return nil, i
		}
		current = next
	}
	return current, len(parts)
}

func fieldValue(container interface{}, part string) (interface{}, bool) {
	// "[0]" and "[foo bar]" are Handlebars' literal segments.
	if len(part) >= 2 && strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
		part = part[1 : len(part)-1]
	}
	switch c := container.(type) {
	case map[string]interface{}:
		value, ok := c[part]
		return value, ok
	case []interface{}:
		i, err := strconv.Atoi(part)
		if err != nil || i < 0 || i >= len(c) {
			return nil, false
		}
		return c[i], true
	}
	return nil, false
}
