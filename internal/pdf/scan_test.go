package pdf

import (
	"reflect"
	"testing"
)

func TestScanRefs(t *testing.T) {
	doc := `<img src="a.png"><link rel="stylesheet" href='s.css'><link rel=icon href=i.ico>` +
		`<img srcset="x1.png 1x, x2.png 2x"><svg><image xlink:href="p.svg"/><image href=q.svg /></svg>` +
		`<style>@import "i.css"; @import url(j.css); a{background:url( 'b.png' )} @font-face{src:url(f.woff2)}</style>`
	type want struct {
		raw   string
		kind  RefKind
		sheet bool
	}
	wants := []want{
		{"a.png", RefAttr, false},
		{"s.css", RefAttr, true},
		{"i.ico", RefAttr, false},
		{"x1.png", RefSrcset, false},
		{"x2.png", RefSrcset, false},
		{"p.svg", RefAttr, false},
		{"q.svg", RefAttr, false},
		{"i.css", RefCSS, true},
		{"j.css", RefCSS, true},
		{"b.png", RefCSS, false},
		{"f.woff2", RefCSS, false},
	}
	refs := ScanRefs(doc)
	var got []want
	for _, r := range refs {
		if doc[r.Start:r.End] != r.Raw {
			t.Errorf("range [%d:%d] = %q, Raw = %q", r.Start, r.End, doc[r.Start:r.End], r.Raw)
		}
		got = append(got, want{r.Raw, r.Kind, r.Stylesheet})
	}
	if !reflect.DeepEqual(got, wants) {
		t.Errorf("got  %+v\nwant %+v", got, wants)
	}
}

func TestScanCSSOnly(t *testing.T) {
	refs := ScanCSS(`<img src="a.png"> a{background:url(b.png)}`)
	if len(refs) != 1 || refs[0].Raw != "b.png" {
		t.Errorf("got %+v", refs)
	}
}
