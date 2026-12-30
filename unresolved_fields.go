package makereport

import (
	"context"
	"fmt"
	"strings"

	"github.com/aymerick/raymond"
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
	w.walkProgram(program, (*fieldScope)(nil).enter(nil, ctx))
}

func (w *fieldWalker) flag(path string) {
	if w.seen[path] {
		return
	}
	w.seen[path] = true
	w.paths = append(w.paths, path)
}

func (w *fieldWalker) walkProgram(program *ast.Program, scope *fieldScope) {
	if program == nil {
		return
	}
	for _, stmt := range program.Body {
		switch node := stmt.(type) {
		case *ast.MustacheStatement:
			w.checkMustache(node.Expression, scope)
		case *ast.BlockStatement:
			w.walkBlock(node, scope)
		}
	}
}

// checkMustache flags a mustache's field path when it has no arguments (a
// plain field access, not a helper call) and doesn't resolve in scope.
func (w *fieldWalker) checkMustache(expr *ast.Expression, scope *fieldScope) {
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
	if _, found := scope.resolve(path.Parts); !found {
		w.flag(strings.Join(path.Parts, "."))
	}
}

// walkBlock recurses into a block statement's body. #each and #with rebind
// `this`; every other block helper — #if, #unless, custom helpers — keeps the
// current context. The controlling expression itself is never checked
// (ambiguous: could be a helper call, a literal, or a field).
func (w *fieldWalker) walkBlock(block *ast.BlockStatement, scope *fieldScope) {
	if block.Expression != nil {
		switch block.Expression.HelperName() {
		case "each":
			w.walkEach(block, scope)
			return
		case "with":
			w.walkWith(block, scope)
			return
		}
	}
	w.walkProgram(block.Program, scope)
	w.walkProgram(block.Inverse, scope)
}

// walkEach checks the body once per item, and only when the source path
// itself resolves to an array or object.
func (w *fieldWalker) walkEach(block *ast.BlockStatement, scope *fieldScope) {
	value, known := blockSource(block, scope)
	if !known {
		return // can't determine the loop's item shape — skip rather than guess
	}
	for _, item := range iterableValues(value) {
		w.walkProgram(block.Program, scope.enter(block.Program, item))
	}
}

// walkWith checks the branch that a render would print: the body for a truthy
// value, the {{else}} branch, in the outer context, for the rest.
func (w *fieldWalker) walkWith(block *ast.BlockStatement, scope *fieldScope) {
	value, known := blockSource(block, scope)
	if known && raymond.IsTrue(value) {
		w.walkProgram(block.Program, scope.enter(block.Program, value))
		return
	}
	w.walkProgram(block.Inverse, scope)
}

// blockSource resolves the only argument of an #each or #with block. It
// reports false for a missing field and for anything but a plain path.
func blockSource(block *ast.BlockStatement, scope *fieldScope) (interface{}, bool) {
	if len(block.Expression.Params) != 1 {
		return nil, false
	}
	path, ok := block.Expression.Params[0].(*ast.PathExpression)
	if !ok || path.Data || path.Depth > 0 {
		return nil, false
	}
	return scope.resolve(path.Parts)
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
