# goweasy PDF render script, run as: python3 -c <this script> input.html output.pdf
# The FetchPolicy (JSON) is read from stdin.
#
# Requires WeasyPrint >= 70.0 (URL fetcher security release; 68.0 introduced
# weasyprint.urls.URLFetcher). The URLFetcher signature with allow_redirects
# is verified on 70.0.
import json
import sys
from urllib.parse import unquote, urlsplit

try:
    from weasyprint import HTML
    from weasyprint.urls import URLFetcher
except ImportError as e:
    sys.exit(f"goweasy: WeasyPrint with URLFetcher is required: {e}")

policy = json.load(sys.stdin)
allowed_hosts = policy.get("allowedHosts") or []
allowed_urls = policy.get("allowedURLs") or []


def split_hostport(netloc):
    """Return (lowercase hostname, port string) from a netloc, or None when invalid.

    Mirrors Go's url.URL.Hostname/Port: userinfo is dropped (after the last '@'),
    the port is kept as the original string, and a non-numeric port is invalid.
    """
    hostinfo = netloc.rpartition("@")[2]
    if hostinfo.startswith("["):
        end = hostinfo.find("]")
        if end < 0:
            return None
        host, rest = hostinfo[1:end], hostinfo[end + 1:]
        if rest and not rest.startswith(":"):
            return None
        port = rest[1:]
    else:
        if hostinfo.count(":") > 1:
            return None
        host, _, port = hostinfo.partition(":")
    if port and not port.isascii():
        return None
    if port and not port.isdigit():
        return None
    return host.lower(), port


def same_url(raw, parts, other):
    if raw == other:
        return True
    try:
        o = urlsplit(other)
    except ValueError:
        return False
    if parts.scheme.lower() == "file" and o.scheme.lower() == "file":
        path = unquote(parts.path)
        return path != "" and path == unquote(o.path) and parts.netloc == o.netloc
    return False


def host_matches(entry, host, port):
    name, want_port = entry, ""
    if ":" in entry:
        name, _, want_port = entry.rpartition(":")
    if want_port and want_port != port:
        return False
    if name.startswith("*."):
        return host.endswith("." + name[2:])
    return host == name


def allowed(url):
    """Same rules as internal/pdf/policy.go FetchPolicy.Allows."""
    # Go's url.Parse rejects control characters; urlsplit would silently strip
    # some of them. A backslash is never valid in a Go-parsed authority.
    if any(ord(c) < 0x20 or ord(c) == 0x7F or c == "\\" for c in url):
        return False
    try:
        parts = urlsplit(url)
    except ValueError:
        return False
    if " " in parts.netloc:  # Go rejects spaces in the host; they are fine in a path
        return False
    scheme = parts.scheme.lower()
    if scheme == "data":
        return True
    if any(same_url(url, parts, other) for other in allowed_urls):
        return True
    if scheme not in ("http", "https"):
        return False
    hostport = split_hostport(parts.netloc)
    if hostport is None or hostport[0] == "":
        return False
    host, port = hostport
    return any(host_matches(entry, host, port) for entry in allowed_hosts)


class PolicyFetcher(URLFetcher):
    def fetch(self, url, headers=None):
        if not allowed(url):
            raise ValueError(f"goweasy: blocked URL: {url}")
        return super().fetch(url, headers)


# Redirects are disabled rather than re-checked per hop so an allowed host
# cannot bounce the render to an internal one.
fetcher = PolicyFetcher(
    allowed_protocols={"data", "file", "http", "https"},
    allow_redirects=False,
)
with open(sys.argv[1], encoding="utf-8") as f:
    html = f.read()
# presentational_hints makes HTML attributes such as <img width> and
# <p align> apply, as they do in the browser preview.
HTML(string=html, base_url=None, url_fetcher=fetcher).write_pdf(
    sys.argv[2], presentational_hints=True
)
