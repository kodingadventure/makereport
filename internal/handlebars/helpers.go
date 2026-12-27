// Package handlebars provides the built-in raymond helpers available to raw
// mode templates.
//
// raymond helpers have fixed arity, so multi-value helpers (concat, add, ...)
// take two arguments and compose through subexpressions:
//
//	{{concat (concat firstName " ") lastName}}
//
// Aggregate helpers take the array as the only positional argument and read
// the target field from a hash argument:
//
//	{{sum items field="amount"}}
package handlebars

import (
	"strconv"
	"strings"
	"time"

	"github.com/aymerick/raymond"

	"github.com/kodingadventure/makereport/internal/renderer"
)

// Builtin returns the built-in helper set. The returned map is a fresh copy,
// safe for the caller to extend with custom helpers.
func Builtin() map[string]interface{} {
	m := make(map[string]interface{})
	for k, v := range stringHelpers() {
		m[k] = v
	}
	for k, v := range numberHelpers() {
		m[k] = v
	}
	for k, v := range dateHelpers() {
		m[k] = v
	}
	for k, v := range aggregateHelpers() {
		m[k] = v
	}
	for k, v := range comparisonHelpers() {
		m[k] = v
	}
	for k, v := range continuationNoticeHelpers() {
		m[k] = v
	}
	return m
}

// continuationNoticeHelpers provides the {{#continuationNotice}} block helper
// that raw-mode header/footer templates use to mark content that should be
// suppressed on the document's first page and shown from page 2 onward. The
// default (this) implementation is a pass-through wrapper for use outside a
// header/footer render pass (e.g. a body template); makereport.renderRaw
// overrides it per render pass to implement the actual suppress/show split.
func continuationNoticeHelpers() map[string]interface{} {
	return map[string]interface{}{
		"continuationNotice": func(options *raymond.Options) raymond.SafeString {
			return raymond.SafeString(`<div class="continuation-notice">` + options.Fn() + `</div>`)
		},
	}
}

func stringHelpers() map[string]interface{} {
	// String helpers
	return map[string]interface{}{
		"uppercase": func(s string) string { return strings.ToUpper(s) },
		"lowercase": func(s string) string { return strings.ToLower(s) },
		"trim":      func(s string) string { return strings.TrimSpace(s) },
		"concat":    func(a, b string) string { return a + b },
		"substr": func(s interface{}, start, length interface{}) string {
			str := raymond.Str(s)
			st := toInt(start)
			ln := toInt(length)
			runes := []rune(str)
			if st < 0 || st >= len(runes) {
				return ""
			}
			end := st + ln
			if ln < 0 || end > len(runes) {
				end = len(runes)
			}
			return string(runes[st:end])
		},
		"split": func(s, sep string) []string { return strings.Split(s, sep) },
	}
}

func numberHelpers() map[string]interface{} {
	// Number helpers
	return map[string]interface{}{
		"add":      numericBinary(func(a, b float64) float64 { return a + b }),
		"subtract": numericBinary(func(a, b float64) float64 { return a - b }),
		"multiply": numericBinary(func(a, b float64) float64 { return a * b }),
		"divide": func(a, b interface{}) interface{} {
			fa, oka := renderer.GetFloat64(a)
			fb, okb := renderer.GetFloat64(b)
			if !oka || !okb || fb == 0 {
				return ""
			}
			return formatFloat(fa / fb)
		},
		"round": func(v interface{}) interface{} {
			f, ok := renderer.GetFloat64(v)
			if !ok {
				return ""
			}
			return strconv.FormatFloat(f+0.5*sign(f), 'f', 0, 64)
		},
		"formatNumber": func(v interface{}, options *raymond.Options) string {
			f, ok := renderer.GetFloat64(v)
			if !ok {
				return raymond.Str(v)
			}
			decimals := 0
			if d := options.HashProp("decimals"); d != nil {
				decimals = toInt(d)
			}
			thousandSep := true
			if t := options.HashProp("thousandSeparator"); t != nil {
				thousandSep = raymond.IsTrue(t)
			}
			locale := options.HashStr("locale")
			return renderer.FormatNumeric(f, decimals, thousandSep, locale)
		},
	}
}

func dateHelpers() map[string]interface{} {
	// Date helpers
	return map[string]interface{}{
		"formatDate": func(v interface{}, pattern string) string {
			s := raymond.Str(v)
			t, ok := renderer.ParseDate(s)
			if !ok {
				return s
			}
			return t.Format(renderer.DayjsToGoLayout(pattern))
		},
		"parseDate": func(v interface{}) string {
			s := raymond.Str(v)
			t, ok := renderer.ParseDate(s)
			if !ok {
				return ""
			}
			return t.Format(time.RFC3339)
		},
	}
}

func aggregateHelpers() map[string]interface{} {
	// Aggregate helpers — array as positional arg, field via hash.
	return map[string]interface{}{
		"sum": aggregate(func(vals []float64) float64 { return sumOf(vals) }),
		"avg": aggregate(func(vals []float64) float64 {
			if len(vals) == 0 {
				return 0
			}
			return sumOf(vals) / float64(len(vals))
		}),
		"min": aggregate(func(vals []float64) float64 {
			if len(vals) == 0 {
				return 0
			}
			m := vals[0]
			for _, v := range vals[1:] {
				if v < m {
					m = v
				}
			}
			return m
		}),
		"max": aggregate(func(vals []float64) float64 {
			if len(vals) == 0 {
				return 0
			}
			m := vals[0]
			for _, v := range vals[1:] {
				if v > m {
					m = v
				}
			}
			return m
		}),
		"count": func(items interface{}, options *raymond.Options) string {
			return strconv.Itoa(len(toSlice(items)))
		},
	}
}

func comparisonHelpers() map[string]interface{} {
	// Comparison helpers — usable inline or in {{#if (eq a b)}} blocks.
	return map[string]interface{}{
		"eq":  func(a, b interface{}) bool { return raymond.Str(a) == raymond.Str(b) },
		"gt":  compareHelper(func(a, b float64) bool { return a > b }),
		"gte": compareHelper(func(a, b float64) bool { return a >= b }),
		"lt":  compareHelper(func(a, b float64) bool { return a < b }),
		"lte": compareHelper(func(a, b float64) bool { return a <= b }),
	}
}

// numericBinary wraps a float64 binary operation as a two-argument helper.
func numericBinary(op func(a, b float64) float64) func(a, b interface{}) interface{} {
	return func(a, b interface{}) interface{} {
		fa, oka := renderer.GetFloat64(a)
		fb, okb := renderer.GetFloat64(b)
		if !oka || !okb {
			return ""
		}
		return formatFloat(op(fa, fb))
	}
}

// compareHelper wraps a float64 comparison as a two-argument helper.
// Falls back to string comparison when either side is not numeric.
func compareHelper(op func(a, b float64) bool) func(a, b interface{}) bool {
	return func(a, b interface{}) bool {
		fa, oka := renderer.GetFloat64(a)
		fb, okb := renderer.GetFloat64(b)
		if oka && okb {
			return op(fa, fb)
		}
		return false
	}
}

// aggregate wraps a float64 slice reducer as an (items, options) helper.
// The values are taken from the hash "field" of each item when set, or the
// items themselves when they are plain numbers.
func aggregate(reduce func(vals []float64) float64) func(items interface{}, options *raymond.Options) string {
	return func(items interface{}, options *raymond.Options) string {
		field := options.HashStr("field")
		var vals []float64
		for _, item := range toSlice(items) {
			v := item
			if field != "" {
				v = valueAtPath(item, field)
			}
			if f, ok := renderer.GetFloat64(v); ok {
				vals = append(vals, f)
			}
		}
		return formatFloat(reduce(vals))
	}
}

func sumOf(vals []float64) float64 {
	total := 0.0
	for _, v := range vals {
		total += v
	}
	return total
}

// formatFloat renders a float without a trailing ".000000" noise: integers
// print without decimals, other values keep their natural representation.
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func sign(f float64) float64 {
	if f < 0 {
		return -1
	}
	return 1
}

func toInt(v interface{}) int {
	if f, ok := renderer.GetFloat64(v); ok {
		return int(f)
	}
	return 0
}

func toSlice(items interface{}) []interface{} {
	switch v := items.(type) {
	case []interface{}:
		return v
	case []map[string]interface{}:
		out := make([]interface{}, len(v))
		for i, m := range v {
			out[i] = m
		}
		return out
	case []string:
		out := make([]interface{}, len(v))
		for i, s := range v {
			out[i] = s
		}
		return out
	case []float64:
		out := make([]interface{}, len(v))
		for i, f := range v {
			out[i] = f
		}
		return out
	}
	return nil
}

// valueAtPath resolves a dot-separated path against a map value.
func valueAtPath(data interface{}, path string) interface{} {
	current := data
	for _, key := range strings.Split(path, ".") {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current = m[key]
	}
	return current
}
