package renderer

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// dayjsToGoLayout converts a dayjs format pattern to a Go time layout string.
// It processes the pattern character-by-character to avoid partial replacement
// of already-emitted tokens (e.g. the "a" in "Jan" must not become "pm").
func dayjsToGoLayout(pattern string) string {
	tokens := []struct{ from, to string }{
		{"MMMM", "January"},
		{"MMM", "Jan"},
		{"MM", "01"},
		{"YYYY", "2006"},
		{"YY", "06"},
		{"DD", "02"},
		{"dddd", "Monday"},
		{"ddd", "Mon"},
		{"HH", "15"},
		{"hh", "03"},
		{"mm", "04"},
		{"ss", "05"},
		{"A", "PM"},
		{"a", "pm"},
	}
	var result strings.Builder
	i := 0
	for i < len(pattern) {
		matched := false
		for _, t := range tokens {
			if strings.HasPrefix(pattern[i:], t.from) {
				result.WriteString(t.to)
				i += len(t.from)
				matched = true
				break
			}
		}
		if !matched {
			result.WriteByte(pattern[i])
			i++
		}
	}
	return result.String()
}

// DayjsToGoLayout is the exported version used by the handlebars helpers.
func DayjsToGoLayout(pattern string) string {
	return dayjsToGoLayout(pattern)
}

// GetFloat64 extracts a float64 from common JSON-decoded numeric types.
func GetFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(val, 64)
		return f, err == nil
	}
	return 0, false
}

// isoInputFormats are tried in order when parsing a date/time string.
var isoInputFormats = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02",
	"02/01/2006",
	"01/02/2006",
}

// ParseDate parses a date string using the known input layouts.
func ParseDate(s string) (time.Time, bool) {
	for _, layout := range isoInputFormats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// FormatNumeric formats a float64 with given decimal places and optional thousand separator.
// Locale affects separator style: "id", "de", "nl", "fr" etc. use period for thousands
// and comma for decimal; most others use comma for thousands and period for decimal.
func FormatNumeric(f float64, decimals int, thousandSep bool, locale string) string {
	isEuropean := false
	if locale != "" {
		lang := strings.ToLower(strings.Split(locale, "-")[0])
		switch lang {
		case "id", "de", "nl", "fr", "it", "pt", "es", "pl", "sv", "da", "nb", "fi":
			isEuropean = true
		}
	}
	decSep := "."
	groupSep := ","
	if isEuropean {
		decSep = ","
		groupSep = "."
	}

	negative := f < 0
	abs := math.Abs(f)
	formatted := strconv.FormatFloat(abs, 'f', decimals, 64)

	dotIdx := strings.Index(formatted, ".")
	intPart, fracPart := formatted, ""
	if dotIdx >= 0 {
		intPart = formatted[:dotIdx]
		fracPart = formatted[dotIdx+1:]
	}

	if thousandSep && len(intPart) > 3 {
		n := len(intPart)
		start := n % 3
		if start == 0 {
			start = 3
		}
		var buf strings.Builder
		buf.WriteString(intPart[:start])
		for i := start; i < n; i += 3 {
			buf.WriteString(groupSep)
			buf.WriteString(intPart[i : i+3])
		}
		intPart = buf.String()
	}

	result := intPart
	if fracPart != "" {
		result += decSep + fracPart
	}
	if negative {
		result = "-" + result
	}
	return result
}

// RawPageNumberSpan generates a <span> with inline <style> for CSS counter-based
// page numbering, used by raw mode's {{#page}} and {{#totalPages}} tokens.
// token is "page" or "totalPages", id is a unique integer for element ID.
func RawPageNumberSpan(token string, id int) string {
	cssToken := "counter(page)"
	if token == "totalPages" {
		cssToken = "counter(pages)"
	}
	elemID := fmt.Sprintf("pn-raw-%d", id)
	styleTag := fmt.Sprintf(`<style>#%s::after { content: %s; }</style>`, elemID, cssToken)
	pageSpan := fmt.Sprintf(`<span id="%s" class="page-number"></span>`, elemID)
	return styleTag + pageSpan
}
