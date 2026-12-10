package ravasta

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

var msg = &SendEmailRequest{From: "a@x.test", To: []string{"b@y.test"}, Subject: "Hi", Text: "yo"}

func TestSendSuccessHeadersAndBody(t *testing.T) {
	m := newMock(t, step{status: 202, headers: map[string]string{"Idempotent-Replayed": "true"},
		body: `{"data":{"id":"e1","status":"queued","stream":"transactional","test_mode":false}}`})
	c, _ := m.client()
	got, err := c.Emails.Send(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "e1" || !got.Replayed {
		t.Fatalf("receipt %+v", got)
	}
	r := m.Reqs[0]
	if r.URL.Path != "/v1/emails" || r.Header.Get("Authorization") != "Bearer ravasta_live_secretkey" {
		t.Fatalf("bad request %s %v", r.URL.Path, r.Header)
	}
	if r.Header.Get("User-Agent") != "ravasta-go/"+Version {
		t.Fatalf("UA %q", r.Header.Get("User-Agent"))
	}
	if !strings.Contains(m.Bodies[0], `"subject":"Hi"`) {
		t.Fatalf("body %s", m.Bodies[0])
	}
}

func TestIdempotencyKeyGivenAndGenerated(t *testing.T) {
	m := newMock(t, ok(202, receipt))
	c, _ := m.client()
	c.Emails.Send(context.Background(), msg, WithIdempotencyKey("order-42"))
	c.Emails.Send(context.Background(), msg)
	if k := m.Reqs[0].Header.Get("Idempotency-Key"); k != "order-42" {
		t.Fatalf("given key lost: %q", k)
	}
	if k := m.Reqs[1].Header.Get("Idempotency-Key"); !strings.HasPrefix(k, "ravasta-go-") || len(k) < 20 {
		t.Fatalf("generated key %q", k)
	}
}

func TestSendBatchAndGet(t *testing.T) {
	m := newMock(t, ok(202, []any{receipt, receipt}))
	c, _ := m.client()
	rs, err := c.Emails.SendBatch(context.Background(), []SendEmailRequest{*msg, *msg})
	if err != nil || len(rs) != 2 {
		t.Fatalf("%v %v", rs, err)
	}
	if !strings.HasPrefix(m.Bodies[0], `{"emails":[`) || m.Reqs[0].URL.Path != "/v1/emails/batch" {
		t.Fatalf("batch body %s", m.Bodies[0])
	}
	m2 := newMock(t, ok(200, map[string]any{"id": "e1", "status": "delivered", "recipient_count": 1,
		"submitted_at": "2026-01-02T03:04:05Z", "recipients": []any{map[string]any{"email": "b@y.test", "delivered_at": "2026-01-02T03:04:09Z"}}}))
	c2, _ := m2.client()
	got, err := c2.Emails.Get(context.Background(), "e1")
	if err != nil || got.Status != "delivered" || got.Recipients[0].DeliveredAt == nil || got.Recipients[0].FailedAt != nil {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestErrorClasses(t *testing.T) {
	cases := []struct {
		status int
		code   string
		check  func(*APIError) bool
	}{
		{400, "invalid_json", (*APIError).IsBadRequest},
		{401, "invalid_api_key", (*APIError).IsAuthentication},
		{403, "insufficient_scope", (*APIError).IsPermission},
		{404, "not_found", (*APIError).IsNotFound},
		{409, "domain_exists", (*APIError).IsConflict},
		{422, "validation_failed", (*APIError).IsValidation},
		{429, "rate_limited", (*APIError).IsRateLimit},
		{500, "internal_error", (*APIError).IsServer},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			m := newMock(t, apiErr(tc.status, tc.code, "boom"))
			c, _ := m.client(WithMaxRetries(0))
			_, err := c.Usage.Get(context.Background())
			var ae *APIError
			if !errors.As(err, &ae) || ae.Code != tc.code || ae.Status != tc.status || ae.RequestID != "req_1" || !tc.check(ae) {
				t.Fatalf("got %#v", err)
			}
		})
	}
}

func TestValidationDetailsAndNonEnvelope(t *testing.T) {
	m := newMock(t, step{status: 422, body: `{"error":{"code":"validation_failed","message":"bad","details":[{"field":"emails[3].to","message":"required"}]}}`})
	c, _ := m.client()
	_, err := c.Emails.Send(context.Background(), msg)
	var ae *APIError
	if !errors.As(err, &ae) || len(ae.Details) != 1 || ae.Details[0].Field != "emails[3].to" {
		t.Fatalf("%#v", err)
	}
	m = newMock(t, step{status: 400, body: "<html>nope</html>", headers: map[string]string{"X-Request-Id": "gw-9"}})
	c, _ = m.client()
	_, err = c.Usage.Get(context.Background())
	if !errors.As(err, &ae) || ae.Code != "unexpected_response" || ae.RequestID != "gw-9" {
		t.Fatalf("%#v", err)
	}
}

func TestRetry429HonoursRetryAfter(t *testing.T) {
	limited := apiErr(429, "rate_limited", "slow")
	limited.headers = map[string]string{"Retry-After": "3"}
	m := newMock(t, limited, ok(200, map[string]any{"emails_sent": 5}))
	c, slept := m.client()
	u, err := c.Usage.Get(context.Background())
	if err != nil || u.EmailsSent != 5 || len(*slept) != 1 || (*slept)[0] != 3*time.Second {
		t.Fatalf("%v %v %v", u, err, *slept)
	}
}

func TestRetry429LongerThanCapIsReported(t *testing.T) {
	limited := apiErr(429, "rate_limited", "slow")
	limited.headers = map[string]string{"Retry-After": "600"}
	m := newMock(t, limited)
	c, slept := m.client()
	_, err := c.Usage.Get(context.Background())
	var ae *APIError
	if !errors.As(err, &ae) || ae.RetryAfter != 600*time.Second || len(*slept) != 0 || len(m.Reqs) != 1 {
		t.Fatalf("%v", err)
	}
}

func TestRetry5xxGetAndKeyedSendReuseKey(t *testing.T) {
	m := newMock(t, apiErr(503, "unavailable", "x"), ok(202, receipt))
	c, slept := m.client()
	if _, err := c.Emails.Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if len(m.Reqs) != 2 || len(*slept) != 1 || (*slept)[0] > backoffBase {
		t.Fatalf("reqs %d slept %v", len(m.Reqs), *slept)
	}
	if m.Reqs[0].Header.Get("Idempotency-Key") == "" || m.Reqs[0].Header.Get("Idempotency-Key") != m.Reqs[1].Header.Get("Idempotency-Key") {
		t.Fatal("retry must reuse the same idempotency key")
	}
	m = newMock(t, apiErr(500, "internal_error", "x"), ok(200, map[string]any{}))
	c, _ = m.client()
	if _, err := c.Usage.Get(context.Background()); err != nil || len(m.Reqs) != 2 {
		t.Fatalf("get retry: %v", err)
	}
}

func TestNoRetryOn5xxForUnkeyedWrites(t *testing.T) {
	m := newMock(t, apiErr(500, "internal_error", "x"), ok(201, map[string]any{}))
	c, _ := m.client()
	if _, err := c.Domains.Create(context.Background(), "a.test"); err == nil || len(m.Reqs) != 1 {
		t.Fatalf("domain create must not repeat after 5xx: %v", err)
	}
	// A 429 was refused before it ran, so it may repeat.
	m = newMock(t, apiErr(429, "rate_limited", "x"), ok(201, map[string]any{"id": "d1"}))
	c, _ = m.client()
	if d, err := c.Domains.Create(context.Background(), "a.test"); err != nil || d.ID != "d1" {
		t.Fatalf("%v", err)
	}
}

func TestNetworkErrorRetriedThenConnectionError(t *testing.T) {
	m := newMock(t, step{drop: true}, ok(200, map[string]any{"emails_sent": 1}))
	c, _ := m.client()
	if _, err := c.Usage.Get(context.Background()); err != nil || len(m.Reqs) != 2 {
		t.Fatalf("%v", err)
	}
	m = newMock(t, step{drop: true})
	c, _ = m.client(WithMaxRetries(1))
	_, err := c.Usage.Get(context.Background())
	var ce *ConnectionError
	if !errors.As(err, &ce) || len(m.Reqs) != 2 {
		t.Fatalf("%v", err)
	}
	if strings.Contains(err.Error(), "secretkey") {
		t.Fatal("API key leaked into error")
	}
}

func TestContextCancelStopsWaiting(t *testing.T) {
	m := newMock(t, apiErr(503, "x", "x"))
	c, _ := m.client()
	c.sleep = func(time.Duration) <-chan time.Time { return nil }
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Usage.Get(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
}
