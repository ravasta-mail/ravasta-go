package ravasta

import (
	"context"
	"encoding/json"
)

// EventsService covers /v1/events.
type EventsService struct{ c *Client }

// EventPage is one page of events, newest first.
type EventPage struct {
	Data       []Event
	HasMore    bool
	NextCursor string
}

// List fetches one page.
func (s *EventsService) List(ctx context.Context, p *ListEventsParams) (*EventPage, error) {
	var env struct {
		Data       []Event `json:"data"`
		Pagination struct {
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
		} `json:"pagination"`
	}
	_, raw, err := s.c.send(ctx, getCall("/events", p.query()))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	return &EventPage{Data: env.Data, HasMore: env.Pagination.HasMore, NextCursor: env.Pagination.NextCursor}, nil
}

// EventIterator walks every event across pages, fetching lazily:
//
//	it := c.Events.Iter(ctx, nil)
//	for it.Next() { use(it.Event()) }
//	if err := it.Err(); err != nil { ... }
type EventIterator struct {
	ctx    context.Context
	svc    *EventsService
	params ListEventsParams
	buf    []Event
	cur    Event
	more   bool
	err    error
	begun  bool
}

// Iter returns an iterator that starts at p.Cursor (or the newest event).
func (s *EventsService) Iter(ctx context.Context, p *ListEventsParams) *EventIterator {
	it := &EventIterator{ctx: ctx, svc: s, more: true}
	if p != nil {
		it.params = *p
	}
	return it
}

// Next advances; it returns false at the end or on error (see Err).
func (it *EventIterator) Next() bool {
	for len(it.buf) == 0 {
		if it.err != nil || (it.begun && !it.more) {
			return false
		}
		page, err := it.svc.List(it.ctx, &it.params)
		if err != nil {
			it.err = err
			return false
		}
		it.begun, it.buf, it.more, it.params.Cursor = true, page.Data, page.HasMore, page.NextCursor
	}
	it.cur, it.buf = it.buf[0], it.buf[1:]
	return true
}

// Event is the current event after Next returned true.
func (it *EventIterator) Event() Event { return it.cur }

// Err is the error that stopped the iteration, if any.
func (it *EventIterator) Err() error { return it.err }
