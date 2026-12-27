package makereport

import (
	"reflect"
	"strings"
	"testing"
)

func TestPreviewCSP(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		hosts   []string
		want    string
	}{
		{
			name: "no baseURL, no hosts",
			want: "default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'",
		},
		{
			name:    "absolute baseURL",
			baseURL: "https://app.example.com:8443/designer",
			want: "default-src 'none'; img-src data: https://app.example.com:8443; " +
				"font-src data: https://app.example.com:8443; " +
				"style-src 'unsafe-inline' https://app.example.com:8443",
		},
		{
			name:    "relative baseURL ignored",
			baseURL: "/designer",
			want:    "default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'",
		},
		{
			name:  "wildcard and port hosts",
			hosts: []string{"*.x.com", "cdn.y.com:8080"},
			want: "default-src 'none'; " +
				"img-src data: http://*.x.com:* https://*.x.com:* http://cdn.y.com:8080 https://cdn.y.com:8080; " +
				"font-src data: http://*.x.com:* https://*.x.com:* http://cdn.y.com:8080 https://cdn.y.com:8080; " +
				"style-src 'unsafe-inline' http://*.x.com:* https://*.x.com:* http://cdn.y.com:8080 https://cdn.y.com:8080",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := previewCSP(tt.baseURL, tt.hosts); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestInjectPreviewCSP(t *testing.T) {
	doc := `<!DOCTYPE html><html><head><meta charset="utf-8"></head><body></body></html>`
	got := injectPreviewCSP(doc, `default-src 'none'; x="y"`)
	want := `<head><meta http-equiv="Content-Security-Policy" ` +
		`content="default-src &#39;none&#39;; x=&#34;y&#34;"><meta charset`
	if !strings.Contains(got, want) {
		t.Errorf("unexpected injection: %s", got)
	}
}

func TestFindBlockedURLs(t *testing.T) {
	policy := previewPolicy("https://app.example.com", []string{"*.cdn.com"})
	const evil = "https://evil.com"
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			"allowed and data",
			`<img src="data:image/png;base64,AAA"><img src="https://app.example.com/a.png">` +
				`<img src="https://img.cdn.com/a.png">`,
			nil,
		},
		{"blocked img", `<img src="` + evil + `/a.png">`, []string{evil + "/a.png"}},
		{"link href", `<link rel="stylesheet" href="` + evil + `/s.css">`, []string{evil + "/s.css"}},
		{"anchor ignored", `<a href="` + evil + `/x">x</a>`, nil},
		{"fragment ignored", `<img src="#frag">`, nil},
		{
			"srcset",
			`<img srcset="` + evil + `/1.png 1x, https://evil2.com/2.png 2x">`,
			[]string{evil + "/1.png", "https://evil2.com/2.png"},
		},
		{
			"css url and import",
			`<style>@import "` + evil + `/i.css"; a{background:url('` + evil + `/b.png')} ` +
				`b{background:url(` + evil + `/c.png)}</style>`,
			[]string{evil + "/i.css", evil + "/b.png", evil + "/c.png"},
		},
		{
			"dedupe",
			`<img src="` + evil + `/a.png"><img src="` + evil + `/a.png">`,
			[]string{evil + "/a.png"},
		},
		{
			"userinfo trick",
			`<img src="http://app.example.com@evil.com/a.png">`,
			[]string{"http://app.example.com@evil.com/a.png"},
		},
		{
			"entity decoded",
			`<img src="` + evil + `/a?x=1&amp;y=2">`,
			[]string{evil + "/a?x=1&y=2"},
		},
		{"file scheme", `<img src="file:///etc/passwd">`, []string{"file:///etc/passwd"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findBlockedURLs(tt.html, policy)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v want %v", got, tt.want)
			}
		})
	}
}
