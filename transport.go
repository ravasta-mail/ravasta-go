package ravasta

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"time"
)

const (
	backoffBase   = 500 * time.Millisecond
	backoffCap    = 8 * time.Second
	maxRetryAfter = 60 * time.Second // a longer wait is reported, not slept through
)

type call struct {
	method, path   string
	query          map[string]string
	body           any
	idempotencyKey string
	// repeatable: the same request may be sent again after a 5xx or a
	// network error (GETs, and sends carrying an idempotency key).
	repeatable bool
}

// do sends the request and decodes the envelope's "data" member into out.
func (c *Client) do(ctx context.Context, r call, out any) (http.Header, error) {
	h, raw, err := c.send(ctx, r)
	if err != nil {
		return h, err
	}
	return h, decodeData(raw, out)
}

// send runs the request with retries and returns the raw 2xx body.
func (c *Client) send(ctx context.Context, r call) (http.Header, []byte, error) {
	var payload []byte
	if r.body != nil {
		var err error
		if payload, err = json.Marshal(r.body); err != nil {
			return nil, nil, err
		}
	}
	for attempt := 0; ; attempt++ {
		header, status, raw, err := c.attempt(ctx, r, payload)
		var wait time.Duration
		var retry bool
		switch {
		case err != nil:
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			err = &ConnectionError{Err: err}
			retry = r.repeatable
		case status >= 200 && status < 300:
			return header, raw, nil
		default:
			ae := parseError(status, header, raw)
			err = ae
			// A 429 was refused before it ran, so any request may repeat.
			retry = (status == 429 && ae.RetryAfter <= maxRetryAfter) || (status >= 500 && r.repeatable)
			wait = ae.RetryAfter
		}
		if !retry || attempt >= c.maxRetries {
			return header, nil, err
		}
		if wait == 0 {
			wait = backoff(attempt)
		}
		select {
		case <-c.sleep(wait):
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
}

func (c *Client) attempt(ctx context.Context, r call, payload []byte) (http.Header, int, []byte, error) {
	url := c.baseURL + "/v1" + r.path
	req, err := http.NewRequestWithContext(ctx, r.method, url, bytes.NewReader(payload))
	if err != nil {
		return nil, 0, nil, err
	}
	q := req.URL.Query()
	for k, v := range r.query {
		q.Set(k, v)
	}
	req.URL.RawQuery = q.Encode()
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "ravasta-go/"+Version)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", r.idempotencyKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, nil, redactKey(err, c.apiKey)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, 0, nil, err
	}
	return resp.Header, resp.StatusCode, raw, nil
}

// redactKey is belt and braces: net/http errors carry the URL, never the
// headers, but the key must not leak from any error text.
func redactKey(err error, key string) error {
	if key == "" || !bytes.Contains([]byte(err.Error()), []byte(key)) {
		return err
	}
	return errors.New("request failed (details withheld: they contained the API key)")
}

func decodeData(raw []byte, out any) error {
	if out == nil {
		return nil
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	return json.Unmarshal(env.Data, out)
}

func parseError(status int, h http.Header, raw []byte) *APIError {
	e := &APIError{Status: status, Code: "unexpected_response", Message: http.StatusText(status), RequestID: h.Get("X-Request-Id")}
	var env struct {
		Error struct {
			Code       string       `json:"code"`
			Message    string       `json:"message"`
			RequestID  string       `json:"request_id"`
			Details    []FieldError `json:"details"`
			ResourceID string       `json:"resource_id"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &env) == nil && env.Error.Code != "" {
		e.Code, e.Message, e.Details, e.ResourceID = env.Error.Code, env.Error.Message, env.Error.Details, env.Error.ResourceID
		if env.Error.RequestID != "" {
			e.RequestID = env.Error.RequestID
		}
	}
	if secs, err := strconv.Atoi(h.Get("Retry-After")); err == nil && secs > 0 {
		e.RetryAfter = time.Duration(secs) * time.Second
	}
	return e
}

// backoff is exponential with full jitter, so clients that failed together
// do not retry together.
func backoff(attempt int) time.Duration {
	d := backoffBase << attempt
	if d > backoffCap || d <= 0 {
		d = backoffCap
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(d)+1))
	if err != nil {
		return d
	}
	return time.Duration(n.Int64())
}

func newIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "ravasta-go-" + hex.EncodeToString(b)
}
