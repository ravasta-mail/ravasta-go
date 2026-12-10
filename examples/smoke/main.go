// Command smoke sends one email against a running API.
//
//	RAVASTA_API_KEY=... RAVASTA_BASE_URL=http://localhost:8090 \
//	RAVASTA_FROM=orders@shop.test RAVASTA_TO=ann@example.org go run ./examples/smoke
package main

import (
	"context"
	"fmt"
	"os"

	ravasta "github.com/ravasta-mail/ravasta-go"
)

func main() {
	key := os.Getenv("RAVASTA_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "set RAVASTA_API_KEY")
		os.Exit(2)
	}
	opts := []ravasta.Option{}
	if u := os.Getenv("RAVASTA_BASE_URL"); u != "" {
		opts = append(opts, ravasta.WithBaseURL(u))
	}
	c := ravasta.New(key, opts...)
	ctx := context.Background()

	r, err := c.Emails.Send(ctx, &ravasta.SendEmailRequest{
		From:    envOr("RAVASTA_FROM", "orders@shop.test"),
		To:      []string{envOr("RAVASTA_TO", "ann@example.org")},
		Subject: "Ravasta Go SDK smoke test",
		Text:    "It works.",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "send failed:", err)
		os.Exit(1)
	}
	fmt.Println("queued", r.ID)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
