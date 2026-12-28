package makereport

import (
	"context"
	"fmt"
	"strings"

	"github.com/aymerick/raymond/ast"

	"github.com/kodingadventure/makereport/internal/handlebars"
)

// FindUnresolvedFields walks the report's raw templates (header, body,
// footer) for plain Handlebars field-access expressions — {{this.x.y}}
// style, including such paths referenced inside {{#each}} blocks — and
// returns the dotted paths that have no matching key anywhere in data.
//
// This is a best-effort check, not a full resolvability analysis: helper
// calls, block conditionals (#if/#unless/...), and computed-field
// expressions are not evaluated, since "did this resolve" is ambiguous for
// them in general. A path that resolves to an existing key holding an
// empty/null/falsy value is not reported — only genuinely missing keys are,
// so legitimately-empty optional fields don't produce noise.
func (e *Engine) FindUnresolvedFields(_ context.Context, config *ReportConfig, data interface{}) ([]string, error) {
	if config == nil {
		return nil, nil
	}

	normalized, err := normalizeData(data)
	if err != nil {
		return nil, fmt.Errorf("makereport: normalize data: %w", err)
	}
	tplCtx := wrapTemplateContext(normalized)

	w := newFieldWalker()
	for _, tpl := range []string{config.RawHeaderHTML, config.RawHTML, config.RawFooterHTML} {
		w.walk(tpl, tplCtx)
	}
	return w.paths, nil
}

// wrapTemplateContext mirrors renderRaw's handling of array data: a bare
// array is wrapped under "rows" so field paths are checked against the same
// shape the Handlebars context actually has during a real render.
func wrapTemplateContext(data interface{}) interface{} {
	if arr, ok := data.([]interface{}); ok {
		return map[string]interface{}{"rows": arr}
	}
	return data
}

// fieldWalker accumulates unresolved field paths found while walking a
// parsed Handlebars program against a data context.
type fieldWalker struct {
	seen  map[string]bool
	paths []string
}

func newFieldWalker() *fieldWalker {
	return &fieldWalker{seen: map[string]bool{}}
}

func (w *fieldWalker) walk(tplStr string, ctx interface{}) {
	if strings.TrimSpace(tplStr) == "" {
		return
	}
	tplStr = pageTokens.Replace(tplStr)
	program, err := handlebars.ParseAST(tplStr)
	if err != nil {
		return // syntax errors surface via RenderHTML; nothing to check here
	}
	w.walkProgram(program, ctx)
}

func (w *fieldWalker) flag(path string) {
	if w.seen[path] {
		return
	}
	w.seen[path] = true
	w.paths = append(w.paths, path)
}

func (w *fieldWalker) walkProgram(program *ast.Program, ctx interface{}) {
	if program == nil {
		return
	}
	for _, stmt := range program.Body {
		switch node := stmt.(type) {
		case *ast.MustacheStatement:
			w.checkMustache(node.Expression, ctx)
		case *ast.BlockStatement:
			w.walkBlock(node, ctx)
		}
	}
}

// checkMustache flags a mustache's field path when it has no arguments (a
// plain field access, not a helper call) and doesn't resolve in ctx.
func (w *fieldWalker) checkMustache(expr *ast.Expression, ctx interface{}) {
	if expr == nil || len(expr.Params) > 0 || expr.Hash != nil {
		return
	}
	path, ok := expr.Path.(*ast.PathExpression)
	if !ok || path.Data || path.Depth > 0 || len(path.Parts) == 0 {
		return
	}
	// A single bare part with no explicit "this." prefix (e.g. {{foo}}) is
	// indistinguishable from a zero-arg helper call — skip to avoid false
	// positives on custom helpers.
	if len(path.Parts) == 1 && !path.Scoped {
		return
	}
	if _, found := resolveFieldPath(ctx, path.Parts); !found {
		w.flag(strings.Join(path.Parts, "."))
	}
}

// walkBlock recurses into a block statement's body. #each rebinds `this` to
// each iterated item (best-effort: only attempted when the source path
// itself resolves to an array or object); every other block helper — #if,
// #unless, custom helpers — keeps the current context, and its own
// controlling expression is never checked (ambiguous: could be a helper
// call, a literal, or a field).
func (w *fieldWalker) walkBlock(block *ast.BlockStatement, ctx interface{}) {
	if block.Expression != nil && block.Expression.HelperName() == "each" {
		w.walkEach(block, ctx)
		return
	}
	w.walkProgram(block.Program, ctx)
	w.walkProgram(block.Inverse, ctx)
}

func (w *fieldWalker) walkEach(block *ast.BlockStatement, ctx interface{}) {
	if len(block.Expression.Params) != 1 {
		return
	}
	path, ok := block.Expression.Params[0].(*ast.PathExpression)
	if !ok || path.Data || path.Depth > 0 {
		return
	}

	// A bare `this` (e.g. {{#each this}}, iterating the root array itself)
	// parses to an empty Parts slice — raymond only sets Scoped for it, it
	// never appends "this" to Parts. Distinguish that from an unresolvable
	// path instead of skipping both the same way.
	value, found := ctx, true
	if len(path.Parts) > 0 {
		value, found = resolveFieldPath(ctx, path.Parts)
	}
	if !found {
		return // can't determine the loop's item shape — skip rather than guess
	}
	for _, item := range iterableValues(value) {
		w.walkProgram(block.Program, item)
	}
}

// resolveFieldPath walks parts as successive map keys, returning found=false
// as soon as a key is genuinely absent at any level.
func resolveFieldPath(ctx interface{}, parts []string) (interface{}, bool) {
	current := ctx
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil, false
		}
		val, exists := m[part]
		if !exists {
			return nil, false
		}
		current = val
	}
	return current, true
}

// iterableValues returns the items a Handlebars {{#each}} would iterate:
// array elements in order, or an object's values in unspecified order.
func iterableValues(value interface{}) []interface{} {
	switch v := value.(type) {
	case []interface{}:
		return v
	case map[string]interface{}:
		items := make([]interface{}, 0, len(v))
		for _, val := range v {
			items = append(items, val)
		}
		return items
	}
	return nil
}
