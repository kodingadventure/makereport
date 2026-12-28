package handlebars

import (
	"testing"

	"github.com/aymerick/raymond"
)

func TestRound(t *testing.T) {
	cases := map[string]string{
		"1.4": "1", "2.2": "2", "2.5": "3", "2.6": "3", "0.49999999999999994": "0", "7": "7",
		"-1.4": "-1", "-2.5": "-3", "-0.4": "0", "1234567.8": "1234568",
	}
	for in, want := range cases {
		tpl, err := raymond.Parse("{{round v}}")
		if err != nil {
			t.Fatal(err)
		}
		tpl.RegisterHelpers(Builtin())
		got, err := tpl.Exec(map[string]string{"v": in})
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("round %s: got %s, want %s", in, got, want)
		}
	}
}
