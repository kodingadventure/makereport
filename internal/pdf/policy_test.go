package pdf

import (
	"reflect"
	"testing"
)

func TestFetchPolicy_Allows(t *testing.T) {
	p := FetchPolicy{
		AllowedHosts: []string{"allowed.com", "port.com:8080", "*.wild.com"},
		AllowedURLs: []string{
			"file:///tmp/assets/my file.png",
			"http://localhost:9/asset.png",
		},
	}
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"data uri", "data:image/png;base64,AAAA", true},
		{"allowed host http", "http://allowed.com/x.png", true},
		{"allowed host https any port", "https://allowed.com:9999/x.png", true},
		{"case insensitive", "HTTPS://ALLOWED.COM/x.png", true},
		{"other host", "http://other.com/x.png", false},
		{"userinfo trick", "http://allowed.com@evil.com/x.png", false},
		{"prefix trick", "http://allowed.com.evil.com/x.png", false},
		{"host with port required ok", "http://port.com:8080/x", true},
		{"host with port wrong port", "http://port.com:9090/x", false},
		{"host with port no port", "http://port.com/x", false},
		{"wildcard subdomain", "https://a.wild.com/x", true},
		{"wildcard deep subdomain", "https://a.b.wild.com/x", true},
		{"wildcard apex rejected", "https://wild.com/x", false},
		{"wildcard lookalike", "https://evilwild.com/x", false},
		{"exact allowed url", "http://localhost:9/asset.png", true},
		{"exact url different path", "http://localhost:9/other.png", false},
		{"file exact", "file:///tmp/assets/my file.png", true},
		{"file escaped", "file:///tmp/assets/my%20file.png", true},
		{"other file", "file:///etc/passwd", false},
		{"ftp", "ftp://allowed.com/x", false},
		{"relative", "images/x.png", false},
		{"invalid", "http://%zz", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.Allows(tt.url); got != tt.want {
				t.Errorf("Allows(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestFetchPolicy_EmptyAllowsOnlyData(t *testing.T) {
	var p FetchPolicy
	if !p.Allows("data:text/plain,hi") {
		t.Error("data: must be allowed")
	}
	if p.Allows("https://example.com/x") {
		t.Error("http must be denied with empty policy")
	}
}

func TestNormalizeHosts(t *testing.T) {
	got, err := NormalizeHosts([]string{"  CDN.Example.com ", "", "*.Foo.com", "a.com:8443"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cdn.example.com", "*.foo.com", "a.com:8443"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for _, bad := range []string{
		"http://a.com", "a.com/x", "u@a.com", "a.*.com", "*", "*.", "*a.com", "a.com*",
		"a.com:", "a.com:abc", "a.com:99999",
	} {
		if _, err := NormalizeHosts([]string{bad}); err == nil {
			t.Errorf("NormalizeHosts(%q) expected error", bad)
		}
	}
}
