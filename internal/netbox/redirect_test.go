package netbox

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRequestsRefuseCrossOriginRedirects(t *testing.T) {
	requests := map[string]func(*Client, string) error{
		"login": func(c *Client, baseURL string) error {
			_, err := c.Provision(context.Background(), baseURL, "ada", "hunter2", "")
			return err
		},
		"read": func(c *Client, baseURL string) error {
			_, err := c.ListResources(context.Background(), baseURL, "nbt_key.secret", "")
			return err
		},
		"write": func(c *Client, baseURL string) error {
			_, _, err := c.request(context.Background(), baseURL, "nbt_key.secret", "", http.MethodPost, baseURL+"/api/dcim/sites/", json.RawMessage(`{"name":"x"}`), "")
			return err
		},
	}
	for name, send := range requests {
		for _, status := range []int{301, 302, 303, 307, 308} {
			t.Run(name+"/"+strconv.Itoa(status), func(t *testing.T) {
				var reached atomic.Int32
				target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Add(1) }))
				defer target.Close()
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target.URL+r.URL.Path, status)
				}))
				defer server.Close()

				err := send(NewClient(), server.URL)
				if err == nil || !strings.Contains(err.Error(), "refusing redirect") {
					t.Fatalf("error = %v, want refused redirect", err)
				}
				if strings.Contains(err.Error(), "hunter2") || strings.Contains(err.Error(), "secret") {
					t.Fatalf("error exposes a credential: %v", err)
				}
				if got := reached.Load(); got != 0 {
					t.Fatalf("redirect target received %d requests, want 0", got)
				}
			})
		}
	}
}

func TestProvisionFollowsSameOriginRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == provisionPath {
			http.Redirect(w, r, "/netbox"+provisionPath, http.StatusPermanentRedirect)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "hunter2") {
			t.Errorf("redirected body = %q", body)
		}
		_, _ = io.WriteString(w, `{"id":1,"key":"legacy"}`)
	}))
	defer server.Close()
	if _, err := NewClient().Provision(context.Background(), server.URL, "ada", "hunter2", ""); err != nil {
		t.Fatal(err)
	}
}

func TestOrigin(t *testing.T) {
	for _, test := range []struct {
		a, b string
		same bool
	}{
		{"https://netbox.example/a", "https://NETBOX.example:443/b", true},
		{"http://netbox.example", "http://netbox.example:80", true},
		{"http://netbox.example", "https://netbox.example", false},
		{"https://netbox.example", "http://netbox.example", false},
		{"https://netbox.example", "https://netbox.example:8443", false},
		{"https://netbox.example", "https://sub.netbox.example", false},
	} {
		a, _ := url.Parse(test.a)
		b, _ := url.Parse(test.b)
		if got := origin(a) == origin(b); got != test.same {
			t.Errorf("origin(%s) == origin(%s) is %t, want %t", test.a, test.b, got, test.same)
		}
	}
}
