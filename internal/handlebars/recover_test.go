package handlebars

import (
	"errors"
	"strings"
	"testing"
)

func TestExec_ReturnsPanicsAsErrors(t *testing.T) {
	helpers := Builtin()
	helpers["explode"] = func() string { panic("secret detail") }
	for name, source := range map[string]string{
		"block helper without #":  "{{continuationNotice z}}",
		"helper panics with text": "{{explode}}",
	} {
		t.Run(name, func(t *testing.T) {
			tpl, err := Parse(source)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			tpl.RegisterHelpers(helpers)
			out, err := Exec(tpl, map[string]interface{}{})
			var pe *PanicError
			if !errors.As(err, &pe) {
				t.Fatalf("want a PanicError, got %v", err)
			}
			if out != "" || pe.Value == nil || len(pe.Stack) == 0 {
				t.Errorf("out %q, value %v, stack %d bytes", out, pe.Value, len(pe.Stack))
			}
			if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "nil pointer") {
				t.Errorf("message shows the panic: %q", err)
			}
		})
	}
}

func TestSubstr(t *testing.T) {
	for args, want := range map[string]string{
		"0 3":                   "hél",
		"1 9223372036854775807": "éllo",
		"3 99":                  "lo",
		"2 -1":                  "llo",
		"9 1":                   "",
		"-1 2":                  "",
	} {
		tpl, err := Parse("{{substr s " + args + "}}")
		if err != nil {
			t.Fatal(err)
		}
		tpl.RegisterHelpers(Builtin())
		got, err := Exec(tpl, map[string]interface{}{"s": "héllo"})
		if err != nil {
			t.Errorf("substr %s: %v", args, err)
		}
		if got != want {
			t.Errorf("substr %s: got %q, want %q", args, got, want)
		}
	}
}
