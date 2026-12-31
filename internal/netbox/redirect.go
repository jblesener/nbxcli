package netbox

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const maxRedirects = 10

// newHTTPClient returns a client that sends requests only to the server the
// caller addressed, including when that server responds with a redirect.
func (c *Client) newHTTPClient(transport http.RoundTripper) *http.Client {
	return &http.Client{Transport: transport, Timeout: c.timeout, CheckRedirect: checkRedirect}
}

// checkRedirect refuses redirects to another origin. Go replays the request
// body on 307 and 308 responses, which would otherwise disclose login
// credentials or resource data to a server the user did not configure.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("stopped after 10 redirects")
	}
	if configured := via[0].URL; origin(req.URL) != origin(configured) {
		return fmt.Errorf("refusing redirect from %s to %s; if you trust the new address, log in again using it as the NetBox URL", origin(configured), origin(req.URL))
	}
	return nil
}

// origin returns the lowercase scheme, host, and explicit port of a URL.
func origin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return strings.ToLower(u.Scheme + "://" + u.Hostname() + ":" + port)
}
