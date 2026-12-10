package ravasta

import (
	"errors"
	"testing"
	"time"
)

// Vector computed with the algorithm of services/core/internal/webhooks.Sign
// (HMAC-SHA256 over "<unix>.<body>", key = the whole secret string).
const (
	vecSecret = "whsec_testsecret0123456789"
	vecBody   = `{"id":"evt_1","type":"email.delivered"}`
	vecSig    = "v1=e75940b1ca99f98bdf45ae27fa0662cbc4d2baa8f2ba081779190809f71ac549"
)

var vecTime = time.Unix(1700000000, 0)

func TestSignMatchesKnownVector(t *testing.T) {
	if got := SignWebhook(vecSecret, vecTime, []byte(vecBody)); got != vecSig {
		t.Fatalf("got %s", got)
	}
}

func TestVerifyWebhook(t *testing.T) {
	body := []byte(vecBody)
	cases := []struct {
		name, secret, ts, sig string
		body                  []byte
		now                   time.Time
		want                  error
	}{
		{"valid", vecSecret, "1700000000", vecSig, body, vecTime.Add(time.Minute), nil},
		{"rotation list", vecSecret, "1700000000", "v1=00 " + vecSig, body, vecTime, nil},
		{"edge of window", vecSecret, "1700000000", vecSig, body, vecTime.Add(WebhookTolerance), nil},
		{"wrong secret", "whsec_other", "1700000000", vecSig, body, vecTime, ErrWebhookSignature},
		{"tampered body", vecSecret, "1700000000", vecSig, []byte(vecBody + " "), vecTime, ErrWebhookSignature},
		{"timestamp swapped", vecSecret, "1700000001", vecSig, body, vecTime, ErrWebhookSignature},
		{"garbage timestamp", vecSecret, "soon", vecSig, body, vecTime, ErrWebhookSignature},
		{"empty signature", vecSecret, "1700000000", "", body, vecTime, ErrWebhookSignature},
		{"too old", vecSecret, "1700000000", vecSig, body, vecTime.Add(WebhookTolerance + time.Second), ErrWebhookStale},
		{"too far in future", vecSecret, "1700000000", vecSig, body, vecTime.Add(-WebhookTolerance - time.Second), ErrWebhookStale},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyWebhook(tc.secret, tc.ts, tc.sig, tc.body, tc.now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}
