package ravasta

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Header names of a webhook delivery.
const (
	HeaderWebhookID        = "Webhook-Id"
	HeaderWebhookTimestamp = "Webhook-Timestamp"
	HeaderWebhookSignature = "Webhook-Signature"
)

// WebhookTolerance is how far a timestamp may be from now, either way.
const WebhookTolerance = 5 * time.Minute

var (
	ErrWebhookSignature = errors.New("ravasta: webhook signature does not match")
	ErrWebhookStale     = errors.New("ravasta: webhook timestamp is outside the replay window")
)

// SignWebhook returns the Webhook-Signature value ("v1=<hex>") for a body.
// The MAC covers "<unix seconds>.<raw body>"; binding the timestamp is what
// makes the replay window enforceable. The secret is used as is, including
// its "whsec_" prefix. Exposed mainly so tests can sign deliveries.
func SignWebhook(secret string, timestamp time.Time, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp.Unix(), 10)))
	mac.Write([]byte{'.'})
	mac.Write(body)
	return "v1=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhook checks a delivery. Pass the RAW request body (re-encoded
// JSON will not match) and the Webhook-Timestamp and Webhook-Signature
// header values. The signature header may list several space-separated
// signatures while a secret is rotated; one match is enough. Pass a zero
// now to use the current time.
func VerifyWebhook(secret, timestampHeader, signatureHeader string, body []byte, now time.Time) error {
	seconds, err := strconv.ParseInt(timestampHeader, 10, 64)
	if err != nil {
		return ErrWebhookSignature
	}
	ts := time.Unix(seconds, 0)
	expected := SignWebhook(secret, ts, body)
	matched := false
	// No early exit: keep the work independent of which candidate matched.
	for _, candidate := range strings.Fields(signatureHeader) {
		if hmac.Equal([]byte(candidate), []byte(expected)) {
			matched = true
		}
	}
	if !matched {
		return ErrWebhookSignature
	}
	if now.IsZero() {
		now = time.Now()
	}
	if age := now.Sub(ts); age > WebhookTolerance || age < -WebhookTolerance {
		return ErrWebhookStale
	}
	return nil
}
