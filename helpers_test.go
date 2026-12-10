package ravasta

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// step is one scripted answer of the mock server.
type step struct {
	status  int
	headers map[string]string
	body    string
	drop    bool // close the connection without answering
}

// mock replays steps in order (the last repeats) and records requests.
type mock struct {
	mu     sync.Mutex
	steps  []step
	Reqs   []*http.Request
	Bodies []string
	Server *httptest.Server
}

func newMock(t *testing.T, steps ...step) *mock {
	m := &mock{steps: steps}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		i := len(m.Reqs)
		if i >= len(m.steps) {
			i = len(m.steps) - 1
		}
		s := m.steps[i]
		body, _ := io.ReadAll(r.Body)
		m.Reqs = append(m.Reqs, r)
		m.Bodies = append(m.Bodies, string(body))
		m.mu.Unlock()
		if s.drop {
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
			return
		}
		for k, v := range s.headers {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		fmt.Fprint(w, s.body)
	}))
	t.Cleanup(m.Server.Close)
	return m
}

// client returns a client whose sleeps are recorded instead of waited.
func (m *mock) client(opts ...Option) (*Client, *[]time.Duration) {
	var slept []time.Duration
	c := New("ravasta_live_secretkey", append([]Option{WithBaseURL(m.Server.URL)}, opts...)...)
	c.sleep = func(d time.Duration) <-chan time.Time {
		slept = append(slept, d)
		ch := make(chan time.Time, 1)
		ch <- time.Now()
		return ch
	}
	return c, &slept
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func ok(status int, data any) step {
	return step{status: status, body: mustJSON(map[string]any{"data": data})}
}

func apiErr(status int, code, msg string) step {
	return step{status: status, body: fmt.Sprintf(`{"error":{"code":%q,"message":%q,"request_id":"req_1"}}`, code, msg)}
}

var receipt = map[string]any{"id": "e1", "status": "queued", "stream": "transactional", "test_mode": false}
