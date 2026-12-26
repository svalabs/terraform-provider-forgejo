package provider

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// maxRedirects mirrors the redirect limit of Go's default HTTP client policy,
// which no longer applies once a custom CheckRedirect function is set.
const maxRedirects = 10

// newHTTPClient returns the HTTP client used by the Forgejo SDK client.
//
// Go's HTTP client follows 301, 302 and 303 redirects of non-GET requests by
// re-sending them as GET requests without a body. A Forgejo host that
// redirects (e.g. from HTTP to HTTPS) would therefore turn create requests
// into "405 Method Not Allowed" errors, and update requests into silent
// no-ops that only surface as "inconsistent result after apply" errors.
// The returned client refuses such redirects with an actionable error.
func newHTTPClient() *http.Client {
	return &http.Client{
		CheckRedirect: checkRedirect,
	}
}

// checkRedirect implements http.Client.CheckRedirect. It follows redirects
// that preserve the request method (any GET redirect, and 307/308 redirects
// of other methods) and rejects redirects that would change it.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	if len(via) == 0 {
		return nil
	}

	orig := via[0]
	if req.Method == orig.Method {
		return nil
	}

	status := "a redirect"
	if req.Response != nil {
		status = fmt.Sprintf("a '%s' redirect", req.Response.Status)
	}

	return fmt.Errorf(
		"the Forgejo host responded with %s to '%s' "+
			"('%s' request would be re-sent as '%s' without its body); "+
			"set the provider 'host' to the redirect target (e.g. '%s') "+
			"or the FORGEJO_HOST environment variable accordingly",
		status, req.URL.Redacted(), orig.Method, req.Method, redirectBaseURL(req.URL),
	)
}

// redirectBaseURL derives the Forgejo base URL from a redirected API request
// URL by stripping the API path (and everything after it).
func redirectBaseURL(u *url.URL) string {
	base := url.URL{
		Scheme: u.Scheme,
		Host:   u.Host,
	}
	if idx := strings.Index(u.Path, "/api/v1/"); idx >= 0 {
		base.Path = u.Path[:idx]
	}

	return base.String()
}

// isInsecureHost reports whether host is a plain HTTP URL pointing to
// a non-loopback address, i.e. whether credentials would be sent over
// the network unencrypted. Unparseable hosts are reported as secure, as the
// Forgejo SDK client reports those separately.
func isInsecureHost(host string) bool {
	u, err := url.Parse(host)
	if err != nil || !strings.EqualFold(u.Scheme, "http") {
		return false
	}

	hostname := strings.ToLower(u.Hostname())
	if hostname == "localhost" || strings.HasSuffix(hostname, ".localhost") {
		return false
	}
	if ip := net.ParseIP(hostname); ip != nil && ip.IsLoopback() {
		return false
	}

	return true
}

// redactHost returns host with any password in its userinfo redacted, for
// use in diagnostics.
func redactHost(host string) string {
	u, err := url.Parse(host)
	if err != nil {
		return host
	}

	return u.Redacted()
}
