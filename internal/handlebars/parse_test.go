package handlebars

import (
	"strings"
	"testing"
)

func TestParse_RejectsDeepNesting(t *testing.T) {
	const deep = 5_000
	cases := map[string]string{
		"unclosed subexpressions": "{{a " + strings.Repeat("(a ", deep),
		"blocks":                  strings.Repeat("{{#if a}}", deep),
		"inverse blocks":          strings.Repeat("{{^a}}", deep),
		"else if chain":           "{{#if a}}" + strings.Repeat("{{else if a}}", deep) + "{{/if}}",
		"hash values":             "{{a " + strings.Repeat("b=(a ", deep),
		"one level too many":      nestedConcat(maxNesting + 1),
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(source); err == nil || !strings.Contains(err.Error(), "nest deeper") {
				t.Errorf("Parse: want a nesting error, got %v", err)
			}
			if _, err := ParseAST(source); err == nil || !strings.Contains(err.Error(), "nest deeper") {
				t.Errorf("ParseAST: want a nesting error, got %v", err)
			}
		})
	}
}

func TestParse_RendersUpToTheLimit(t *testing.T) {
	cases := map[string]struct{ source, want string }{
		"subexpressions": {nestedConcat(maxNesting), strings.Repeat("x", maxNesting+1) + "y"},
		"blocks": {
			strings.Repeat("{{#if a}}", maxNesting) + "x" + strings.Repeat("{{/if}}", maxNesting), "x",
		},
		// Many siblings do not nest.
		"siblings": {
			strings.Repeat("{{#if a}}{{concat (concat a a) a}}{{else if a}}{{/if}}", maxNesting),
			strings.Repeat("yyy", maxNesting),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tpl, err := Parse(tc.source)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			tpl.RegisterHelpers(Builtin())
			got, err := tpl.Exec(map[string]interface{}{"a": "y"})
			if err != nil {
				t.Fatalf("Exec: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// nestedConcat nests depth subexpressions inside one concat call.
func nestedConcat(depth int) string {
	return "{{" + strings.Repeat(`concat "x" (`, depth) + `concat "x" a` + strings.Repeat(")", depth) + "}}"
}
