// Package ravasta is a client for the Ravasta developer API (the /v1 routes,
// authenticated with an API key).
package ravasta

import (
	"net/http"
	"strings"
	"time"
)

// Version is sent in the User-Agent as ravasta-go/<Version>.
const Version = "0.1.0"

// DefaultBaseURL is the host of the developer API; the client adds "/v1".
const DefaultBaseURL = "https://api.ravasta.com"

// Client talks to the developer API. It is safe for concurrent use.
type Client struct {
	Emails   *EmailsService
	Events   *EventsService
	Usage    *UsageService
	Domains  *DomainsService
	Webhooks *WebhooksService

	apiKey     string // never logged or included in errors
	baseURL    string
	http       *http.Client
	maxRetries int
	sleep      func(time.Duration) <-chan time.Time // replaced in tests
}

// Option configures New.
type Option func(*Client)

// WithBaseURL points the client at another host, e.g. http://localhost:8090.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient replaces the default HTTP client (and so its timeout).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithTimeout sets the per-attempt timeout of the default HTTP client.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.http = newHTTPClient(d) }
}

// WithMaxRetries sets how many times a request may be repeated (default 2;
// 0 turns retries off).
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// New returns a client for the given API key.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		http:       newHTTPClient(30 * time.Second),
		maxRetries: 2,
		sleep:      time.After,
	}
	for _, o := range opts {
		o(c)
	}
	c.Emails = &EmailsService{c}
	c.Events = &EventsService{c}
	c.Usage = &UsageService{c}
	c.Domains = &DomainsService{c}
	c.Webhooks = &WebhooksService{c}
	return c
}

// RequestOption adjusts one call.
type RequestOption func(*requestOptions)

type requestOptions struct{ idempotencyKey string }

// WithIdempotencyKey sets the Idempotency-Key of a send. Without it the
// client generates a random one, so a retry can never send twice.
func WithIdempotencyKey(key string) RequestOption {
	return func(o *requestOptions) { o.idempotencyKey = key }
}

func applyOptions(opts []RequestOption) requestOptions {
	var o requestOptions
	for _, f := range opts {
		f(&o)
	}
	return o
}

// newHTTPClient never follows redirects: a redirect would resend the key.
func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// String and GoString keep the API key out of logs that print a client.
func (c *Client) String() string   { return "ravasta.Client{apiKey: ***}" }
func (c *Client) GoString() string { return c.String() }
