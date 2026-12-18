package decision

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type costSink struct{ events []*domain.ModelCostEvent }

func (c *costSink) Record(_ context.Context, e *domain.ModelCostEvent) error {
	c.events = append(c.events, e)
	return nil
}

func noSleep(context.Context, time.Duration) error { return nil }

func TestOptionsMarshalPreservesOrder(t *testing.T) {
	q := Question{Type: TypeChoice, Options: Options{{"zeta", "z"}, {"alpha", ""}, {"none", "n"}}}
	b, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"choice","criteria":{"zeta":"z","alpha":"","none":"n"}}`
	if string(b) != want {
		t.Fatalf("got %s\nwant %s", b, want)
	}

	var back Question
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Options) != 3 || back.Options[0].Name != "zeta" || back.Options[2].Name != "none" {
		t.Fatalf("round trip lost order: %+v", back.Options)
	}
}

func TestQuestionValidation(t *testing.T) {
	if _, err := json.Marshal(Question{Type: TypeChoice}); err == nil {
		t.Error("choice without options should fail")
	}
	if _, err := json.Marshal(Question{Type: TypeScore, Levels: make([]string, 11)}); err == nil {
		t.Error("score with 11 levels should fail")
	}
	b, err := json.Marshal(Question{Type: TypeNoul, Instructions: "moving?"})
	if err != nil || string(b) != `{"type":"noul","instructions":"moving?"}` {
		t.Errorf("noul: %s %v", b, err)
	}
}

func TestJevClientRequestAndResponse(t *testing.T) {
	var gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/systemone" {
			t.Errorf("path %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		io.WriteString(w, `{"model":"jev-1.16.0","answers":{"action":{"type":"choice","choice":"shove","confidence":0.97,"probabilities":{"attack":0.03,"shove":0.97}},"moving":{"type":"noul","noul":0.1}},"usage":{"input_tokens":1000000,"output_tokens":48}}`)
	}))
	defer srv.Close()

	costs := &costSink{}
	c := NewJevClient("k123", "", srv.URL, costs)
	c.Now = func() time.Time { return time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC) }
	resp, err := c.Ask(context.Background(), Request{
		State: "I shove the kobold",
		Questions: map[string]Question{
			"action": {Type: TypeChoice, Options: Options{{"attack", ""}, {"shove", ""}}},
			"moving": {Type: TypeNoul},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer k123" {
		t.Errorf("auth header %q", gotAuth)
	}
	if !strings.Contains(gotBody, `"model":"jev-1.16.0"`) || !strings.Contains(gotBody, `"criteria":{"attack":"","shove":""}`) {
		t.Errorf("body %s", gotBody)
	}
	a := resp.Answers["action"]
	if a.Choice != "shove" || a.Confidence == nil || *a.Confidence != 0.97 {
		t.Errorf("choice answer %+v", a)
	}
	if m := resp.Answers["moving"]; m.Noul == nil || *m.Noul != 0.1 {
		t.Errorf("noul answer %+v", m)
	}
	if len(costs.events) != 1 {
		t.Fatalf("want 1 cost event, got %d", len(costs.events))
	}
	ev := costs.events[0]
	if ev.Provider != "typesafe" || ev.UseCase != "decision" || !ev.Success || ev.InputTokens != 1000000 {
		t.Errorf("cost event %+v", ev)
	}
	if ev.CostUSD != 0.021 {
		t.Errorf("intro price: want 0.021, got %v", ev.CostUSD)
	}
}

func TestJevClientRetriesOverloadThenSucceeds(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(529)
			io.WriteString(w, `{"detail":{"error_type":"overloaded_error","message":"busy"}}`)
			return
		}
		io.WriteString(w, `{"model":"jev-1.16.0","answers":{},"usage":{"input_tokens":1,"output_tokens":0}}`)
	}))
	defer srv.Close()

	c := NewJevClient("k", "", srv.URL, nil)
	c.Sleep = noSleep
	if _, err := c.Ask(context.Background(), Request{Questions: map[string]Question{"q": {Type: TypeNoul}}}); err != nil {
		t.Fatalf("expected success after retries: %v", err)
	}
	if calls != 3 {
		t.Errorf("want 3 calls, got %d", calls)
	}
}

func TestJevClientDoesNotRetryClientErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(400)
		io.WriteString(w, `{"detail":{"error_type":"api_usage_error","message":"Unknown model: jev-1.26.0"}}`)
	}))
	defer srv.Close()

	costs := &costSink{}
	c := NewJevClient("k", "jev-1.26.0", srv.URL, costs)
	c.Sleep = noSleep
	_, err := c.Ask(context.Background(), Request{Questions: map[string]Question{"q": {Type: TypeNoul}}})
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Status != 400 || apiErr.Message != "Unknown model: jev-1.26.0" {
		t.Fatalf("want APIError 400, got %v", err)
	}
	if calls != 1 {
		t.Errorf("400 must not be retried, got %d calls", calls)
	}
	if len(costs.events) != 1 || costs.events[0].Success {
		t.Errorf("failed call should record unsuccessful cost event: %+v", costs.events)
	}
}

func TestEstimateCostUSDIntroWindow(t *testing.T) {
	dec := time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC)
	jan := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := EstimateCostUSD("jev-1.16.0", 1_000_000, dec); got != 0.021 {
		t.Errorf("dec: %v", got)
	}
	if got := EstimateCostUSD("jev-1.16.0", 1_000_000, jan); got != 0.042 {
		t.Errorf("jan: %v", got)
	}
	if got := EstimateCostUSD("jev-1.14.0", 1_000_000, dec); got != 0.042 {
		t.Errorf("1.14: %v", got)
	}
}

type stubClient struct{ resp *Response }

func (s stubClient) Ask(context.Context, Request) (*Response, error) { return s.resp, nil }

func TestRecordThenReplay(t *testing.T) {
	want := &Response{Model: "jev-1.16.0", Answers: map[string]Answer{"q": {Type: TypeChoice, Choice: "b"}}}
	rec := NewRecordingClient(stubClient{want})
	req := Request{State: "s", Questions: map[string]Question{"q": {Type: TypeChoice, Options: Options{{"a", ""}, {"b", ""}}}}}
	if _, err := rec.Ask(context.Background(), req); err != nil {
		t.Fatal(err)
	}

	// Round-trip through JSON, as the event log would.
	b, err := json.Marshal(rec.Exchanges)
	if err != nil {
		t.Fatal(err)
	}
	var stored []Exchange
	if err := json.Unmarshal(b, &stored); err != nil {
		t.Fatal(err)
	}

	replay := &ReplayClient{Exchanges: stored}
	got, err := replay.Ask(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Answers["q"].Choice != "b" {
		t.Errorf("replayed %+v", got)
	}
	if _, err := replay.Ask(context.Background(), req); err == nil {
		t.Error("replay past end should fail")
	}

	other := &ReplayClient{Exchanges: stored}
	if _, err := other.Ask(context.Background(), Request{Questions: map[string]Question{"different": {Type: TypeNoul}}}); err == nil {
		t.Error("replay with mismatched questions should fail")
	}
}

func TestJevClientGivesUpWithinBudget(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"long retry-after": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(429)
		},
		"hang": func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		},
	} {
		srv := httptest.NewServer(h)
		c := NewJevClient("k", "", srv.URL, nil)
		c.Budget = 300 * time.Millisecond
		start := time.Now()
		_, err := c.Ask(context.Background(), Request{State: "s", Questions: Pass1Questions()})
		if err == nil || time.Since(start) > time.Second {
			t.Errorf("%s: err %v after %v", name, err, time.Since(start))
		}
		srv.Close()
	}
}
