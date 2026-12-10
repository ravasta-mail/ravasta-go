package ravasta

import (
	"context"
	"testing"
)

// pageStep answers with one page of events and a pagination member.
func pageStep(ids []string, next string) step {
	events := []any{}
	for _, id := range ids {
		events = append(events, map[string]any{"id": id, "email_id": "e1", "type": "delivered", "occurred_at": "2026-01-01T00:00:00Z"})
	}
	p := map[string]any{"has_more": next != ""}
	if next != "" {
		p["next_cursor"] = next
	}
	return step{status: 200, body: mustJSON(map[string]any{"data": events, "pagination": p})}
}

func TestEventsListQueryAndPage(t *testing.T) {
	m := newMock(t, pageStep([]string{"a", "b"}, "cur2"))
	c, _ := m.client()
	pg, err := c.Events.List(context.Background(), &ListEventsParams{EmailID: "e1", Limit: 2})
	if err != nil || len(pg.Data) != 2 || !pg.HasMore || pg.NextCursor != "cur2" {
		t.Fatalf("%+v %v", pg, err)
	}
	q := m.Reqs[0].URL.Query()
	if q.Get("email_id") != "e1" || q.Get("limit") != "2" || q.Has("cursor") {
		t.Fatalf("query %v", q)
	}
}

func TestEventsIterFollowsCursors(t *testing.T) {
	m := newMock(t, pageStep([]string{"a", "b"}, "c2"), pageStep([]string{"c"}, ""))
	c, _ := m.client()
	var ids []string
	it := c.Events.Iter(context.Background(), &ListEventsParams{Limit: 2})
	for it.Next() {
		ids = append(ids, it.Event().ID)
	}
	if it.Err() != nil || len(ids) != 3 || ids[2] != "c" || len(m.Reqs) != 2 {
		t.Fatalf("%v %v %d", ids, it.Err(), len(m.Reqs))
	}
	if m.Reqs[1].URL.Query().Get("cursor") != "c2" {
		t.Fatal("second page must carry the cursor")
	}
}

func TestEventsIterStopsOnError(t *testing.T) {
	m := newMock(t, apiErr(403, "insufficient_scope", "no"))
	c, _ := m.client()
	it := c.Events.Iter(context.Background(), nil)
	if it.Next() || it.Err() == nil {
		t.Fatal("expected error")
	}
}

func TestTemplateSendBody(t *testing.T) {
	m := newMock(t, ok(202, receipt))
	c, _ := m.client()
	_, err := c.Emails.Send(context.Background(), &SendEmailRequest{
		From: "a@x.test", To: []string{"b@y.test"}, TemplateID: "t1",
		TemplateData: &TemplateData{FirstName: "Asha", Fields: map[string]any{"seats": 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The API refuses a subject beside template_id, so an empty one must not be sent.
	want := `{"from":"a@x.test","to":["b@y.test"],"template_id":"t1","template_data":{"first_name":"Asha","fields":{"seats":3}}}`
	if m.Bodies[0] != want {
		t.Fatalf("body %s", m.Bodies[0])
	}
}

func TestUsageDomainsWebhooks(t *testing.T) {
	m := newMock(t, ok(200, map[string]any{"period_start": "2026-01-01T00:00:00Z", "monthly_quota": 1000, "remaining": 990, "credit_balance": 40}))
	c, _ := m.client()
	u, err := c.Usage.Get(context.Background())
	if err != nil || u.Remaining != 990 || u.CreditBalance != 40 || u.PeriodStart.Year() != 2026 {
		t.Fatalf("%+v %v", u, err)
	}

	rec := map[string]any{"purpose": "spf", "type": "TXT", "name": "a.test", "value": "v=spf1", "status": "pending", "last_checked_at": nil, "problem_code": "not_found"}
	m = newMock(t, ok(200, []any{rec}), ok(200, map[string]any{"id": "d1", "name": "a.test", "status": "pending", "dns_records": []any{rec}}), ok(201, map[string]any{"id": "d2"}))
	c, _ = m.client()
	recs, err := c.Domains.DNS(context.Background(), "d1")
	if err != nil || recs[0].ProblemCode != "not_found" || recs[0].LastCheckedAt != nil || m.Reqs[0].URL.Path != "/v1/domains/d1/dns" {
		t.Fatalf("%+v %v", recs, err)
	}
	d, err := c.Domains.Get(context.Background(), "d1")
	if err != nil || len(d.DNSRecords) != 1 {
		t.Fatalf("%+v %v", d, err)
	}
	if _, err := c.Domains.Create(context.Background(), "b.test"); err != nil || m.Bodies[2] != `{"name":"b.test"}` {
		t.Fatalf("%v %s", err, m.Bodies[2])
	}

	m = newMock(t, ok(201, map[string]any{"id": "w1", "signing_secret": "whsec_x", "created_at": "2026-01-01T00:00:00Z"}))
	c, _ = m.client()
	w, err := c.Webhooks.Create(context.Background(), &CreateWebhookRequest{URL: "https://h.test/hook"})
	if err != nil || w.SigningSecret != "whsec_x" || m.Bodies[0] != `{"url":"https://h.test/hook"}` {
		t.Fatalf("%+v %v %s", w, err, m.Bodies[0])
	}
}
