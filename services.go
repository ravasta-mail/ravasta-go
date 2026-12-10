package ravasta

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// EmailsService covers /v1/emails.
type EmailsService struct{ c *Client }

// Send queues one email. Unless WithIdempotencyKey is given, a random key is
// generated: the API replays the stored answer for a repeated key, so the
// automatic retry can never send the message twice.
func (s *EmailsService) Send(ctx context.Context, req *SendEmailRequest, opts ...RequestOption) (*EmailReceipt, error) {
	var out EmailReceipt
	h, err := s.c.do(ctx, s.sendCall("/emails", req, opts), &out)
	if err != nil {
		return nil, err
	}
	out.Replayed = h.Get("Idempotent-Replayed") == "true"
	return &out, nil
}

// SendBatch queues up to 100 emails, all or nothing. One receipt per
// message is returned, in order.
func (s *EmailsService) SendBatch(ctx context.Context, emails []SendEmailRequest, opts ...RequestOption) ([]EmailReceipt, error) {
	var out []EmailReceipt
	body := map[string]any{"emails": emails}
	if _, err := s.c.do(ctx, s.sendCall("/emails/batch", body, opts), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *EmailsService) sendCall(path string, body any, opts []RequestOption) call {
	key := applyOptions(opts).idempotencyKey
	if key == "" {
		key = newIdempotencyKey()
	}
	return call{method: http.MethodPost, path: path, body: body, idempotencyKey: key, repeatable: true}
}

// Get returns an email with the status of each recipient.
func (s *EmailsService) Get(ctx context.Context, id string) (*Message, error) {
	var out Message
	if _, err := s.c.do(ctx, getCall("/emails/"+url.PathEscape(id), nil), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UsageService covers /v1/usage.
type UsageService struct{ c *Client }

// Get returns this month's sending against the quota.
func (s *UsageService) Get(ctx context.Context) (*Usage, error) {
	var out Usage
	if _, err := s.c.do(ctx, getCall("/usage", nil), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DomainsService covers /v1/domains.
type DomainsService struct{ c *Client }

// Create registers a sending domain and returns the DNS records to publish.
// It is not retried after a 5xx or a network error: the API has no
// idempotency key for it, so a repeat could hit domain_exists.
func (s *DomainsService) Create(ctx context.Context, name string) (*Domain, error) {
	var out Domain
	r := call{method: http.MethodPost, path: "/domains", body: map[string]string{"name": name}}
	if _, err := s.c.do(ctx, r, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a domain with its DNS records.
func (s *DomainsService) Get(ctx context.Context, id string) (*Domain, error) {
	var out Domain
	if _, err := s.c.do(ctx, getCall("/domains/"+url.PathEscape(id), nil), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DNS returns only the records a domain needs.
func (s *DomainsService) DNS(ctx context.Context, id string) ([]DNSRecord, error) {
	var out []DNSRecord
	if _, err := s.c.do(ctx, getCall("/domains/"+url.PathEscape(id)+"/dns", nil), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WebhooksService covers /v1/webhooks.
type WebhooksService struct{ c *Client }

// Create registers an endpoint. The returned SigningSecret is shown once.
// Like Domains.Create it is not retried after a 5xx or network error.
func (s *WebhooksService) Create(ctx context.Context, req *CreateWebhookRequest) (*Webhook, error) {
	var out Webhook
	if _, err := s.c.do(ctx, call{method: http.MethodPost, path: "/webhooks", body: req}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func getCall(path string, query map[string]string) call {
	return call{method: http.MethodGet, path: path, query: query, repeatable: true}
}

// ListEventsParams filters and pages the event ledger. Zero values are left out.
type ListEventsParams struct {
	EmailID string
	Limit   int // 1 to 100, server default 25
	Cursor  string
}

func (p *ListEventsParams) query() map[string]string {
	q := map[string]string{}
	if p == nil {
		return q
	}
	if p.EmailID != "" {
		q["email_id"] = p.EmailID
	}
	if p.Limit > 0 {
		q["limit"] = strconv.Itoa(p.Limit)
	}
	if p.Cursor != "" {
		q["cursor"] = p.Cursor
	}
	return q
}
