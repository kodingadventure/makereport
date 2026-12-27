package pdf

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// FetchPolicy decides which URLs a render may fetch.
type FetchPolicy struct {
	AllowedHosts []string `json:"allowedHosts"` // normalized: lowercase; "host", "host:port" or "*.domain"
	AllowedURLs  []string `json:"allowedURLs"`  // exact URLs makereport itself emitted in this render (assets, font faces)
}

// NormalizeHosts lowercases and trims host entries and drops empty ones.
// It returns an error for entries containing "://", "/", "@", or a "*" that
// is not the "*." prefix.
func NormalizeHosts(hosts []string) ([]string, error) {
	out := make([]string, 0, len(hosts))
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" {
			continue
		}
		if strings.Contains(h, "://") || strings.Contains(h, "/") || strings.Contains(h, "@") {
			return nil, fmt.Errorf("invalid allowed host %q: must be a bare host, not a URL", h)
		}
		rest := strings.TrimPrefix(h, "*.")
		if strings.Contains(rest, "*") {
			return nil, fmt.Errorf("invalid allowed host %q: '*' is only allowed as a leading '*.'", h)
		}
		if rest == "" || strings.HasPrefix(rest, ":") {
			return nil, fmt.Errorf("invalid allowed host %q: missing hostname", h)
		}
		if i := strings.LastIndex(rest, ":"); i >= 0 {
			if _, err := strconv.ParseUint(rest[i+1:], 10, 16); err != nil {
				return nil, fmt.Errorf("invalid allowed host %q: port must be a number", h)
			}
		}
		out = append(out, h)
	}
	return out, nil
}

// Allows reports whether the policy permits fetching rawURL.
func (p FetchPolicy) Allows(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "data" {
		return true
	}
	for _, allowed := range p.AllowedURLs {
		if sameURL(rawURL, u, allowed) {
			return true
		}
	}
	if scheme != "http" && scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return false
	}
	port := u.Port()
	for _, entry := range p.AllowedHosts {
		if hostMatches(entry, host, port) {
			return true
		}
	}
	return false
}

// sameURL compares two URLs exactly; file URLs compare by unescaped path.
func sameURL(rawA string, a *url.URL, rawB string) bool {
	if rawA == rawB {
		return true
	}
	b, err := url.Parse(rawB)
	if err != nil {
		return false
	}
	if strings.EqualFold(a.Scheme, "file") && strings.EqualFold(b.Scheme, "file") {
		return a.Path != "" && a.Path == b.Path && a.Host == b.Host
	}
	return false
}

// hostMatches matches one normalized entry against a parsed hostname and port.
func hostMatches(entry, host, port string) bool {
	name, wantPort := entry, ""
	if i := strings.LastIndex(entry, ":"); i >= 0 {
		name, wantPort = entry[:i], entry[i+1:]
	}
	if wantPort != "" && wantPort != port {
		return false
	}
	if suffix, ok := strings.CutPrefix(name, "*."); ok {
		return strings.HasSuffix(host, "."+suffix)
	}
	return host == name
}
