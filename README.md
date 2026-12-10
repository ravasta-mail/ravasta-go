# ravasta-go

Go client for the Ravasta developer API (`/v1`, API-key authenticated). Standard
library only.

```
go get github.com/ravasta-mail/ravasta-go
```

## Quick start

```go
c := ravasta.New(os.Getenv("RAVASTA_API_KEY")) // optional: WithBaseURL, WithTimeout, WithHTTPClient, WithMaxRetries

receipt, err := c.Emails.Send(ctx, &ravasta.SendEmailRequest{
    From: "Shop <orders@shop.example>", To: []string{"ann@example.org"},
    Subject: "Your order", Text: "Thanks!",
}, ravasta.WithIdempotencyKey("order-42"))
```

The base URL is the host only (`http://localhost:8090`); the client adds `/v1`.

## Surface

| Call | Endpoint |
| --- | --- |
| `Emails.Send`, `Emails.SendBatch`, `Emails.Get` | `POST /v1/emails`, `POST /v1/emails/batch`, `GET /v1/emails/{id}` |
| `Events.List`, `Events.Iter` | `GET /v1/events` |
| `Usage.Get` | `GET /v1/usage` |
| `Domains.Create`, `Domains.Get`, `Domains.DNS` | `POST /v1/domains`, `GET /v1/domains/{id}`, `.../dns` |
| `Webhooks.Create` | `POST /v1/webhooks` |
| `VerifyWebhook`, `SignWebhook` | signature helpers |

The API has no domain list or webhook list on `/v1`, so the SDK has none.

## Idempotency and retries

Sends always carry an `Idempotency-Key` (yours, or a random one). Requests are
repeated up to `MaxRetries` (default 2) times with exponential backoff and
full jitter on: 429 (waiting `Retry-After`; if it exceeds 60 s the error is
returned instead), 5xx and network errors for GETs and sends. `Domains.Create`
and `Webhooks.Create` are not repeated after a 5xx or network error, because
the API cannot de-duplicate them; a 429 is always safe to repeat.

## Errors

Non-2xx answers return `*ravasta.APIError` with `Status`, `Code`, `Message`,
`RequestID`, `Details` (field errors) and `RetryAfter`:

```go
var apiErr *ravasta.APIError
if errors.As(err, &apiErr) && apiErr.IsValidation() {
    for _, d := range apiErr.Details { fmt.Println(d.Field, d.Message) }
}
```

Helpers: `IsBadRequest`, `IsAuthentication`, `IsPermission`, `IsNotFound`,
`IsConflict`, `IsValidation`, `IsRateLimit`, `IsServer`. Transport failures are
`*ravasta.ConnectionError`. The API key never appears in errors.

## Pagination

```go
it := c.Events.Iter(ctx, &ravasta.ListEventsParams{EmailID: id})
for it.Next() { fmt.Println(it.Event().Type) }
if err := it.Err(); err != nil { ... }
```

`Events.List` returns one page (`Data`, `HasMore`, `NextCursor`).

## Verifying webhooks

Use the raw request body, not re-encoded JSON:

```go
body, _ := io.ReadAll(r.Body)
err := ravasta.VerifyWebhook(secret, r.Header.Get(ravasta.HeaderWebhookTimestamp),
    r.Header.Get(ravasta.HeaderWebhookSignature), body, time.Time{})
// ErrWebhookSignature or ErrWebhookStale (more than 5 minutes off)
```

## Tests and smoke run

`go test ./...`. Live smoke: set `RAVASTA_API_KEY` (and `RAVASTA_BASE_URL`), then
`go run ./examples/smoke`.
