// Package decision turns player input into typed, calibrated decisions using
// the Jev decision model (TypeSafe AI). See decision-engine-jev.md.
package decision

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

const (
	DefaultModel   = "jev-1.16.0"
	DefaultBaseURL = "https://api.typesafe.ai"
	ProviderName   = "typesafe"
	UseCase        = "decision"
)

// Question types supported by Jev's System One endpoint.
const (
	TypeChoice = "choice"
	TypeNoul   = "noul"
	TypeScore  = "score"
)

// Option is one choice in a Choice question. Order is significant: Jev leans
// toward earlier options, so callers must build Options in a canonical order.
type Option struct {
	Name        string
	Description string
}

// Options marshals as a JSON object whose keys keep slice order. A Go map
// would be re-sorted alphabetically by encoding/json.
type Options []Option

func (o Options) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, opt := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, err := json.Marshal(opt.Name)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(opt.Description)
		if err != nil {
			return nil, err
		}
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// UnmarshalJSON preserves key order so recorded requests round-trip exactly.
func (o *Options) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("options: expected object")
	}
	var out Options
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return err
		}
		var desc string
		if err := dec.Decode(&desc); err != nil {
			return err
		}
		out = append(out, Option{Name: kt.(string), Description: desc})
	}
	*o = out
	return nil
}

// Question is one entry in a Jev request. Exactly one of Options (choice),
// NoulCriteria (noul, optional) or Levels (score) is set, matching Type.
type Question struct {
	Type         string        `json:"type"`
	Instructions string        `json:"instructions,omitempty"`
	Options      Options       `json:"-"`
	NoulCriteria *NoulCriteria `json:"-"`
	Levels       []string      `json:"-"`
}

type NoulCriteria struct {
	True  string `json:"true"`
	False string `json:"false"`
}

func (q Question) MarshalJSON() ([]byte, error) {
	type wire struct {
		Type         string `json:"type"`
		Instructions string `json:"instructions,omitempty"`
		Criteria     any    `json:"criteria,omitempty"`
	}
	w := wire{Type: q.Type, Instructions: q.Instructions}
	switch q.Type {
	case TypeChoice:
		if len(q.Options) == 0 {
			return nil, fmt.Errorf("choice question needs options")
		}
		if len(q.Options) > 255 {
			return nil, fmt.Errorf("choice question has %d options, max 255", len(q.Options))
		}
		w.Criteria = q.Options
	case TypeNoul:
		if q.NoulCriteria != nil {
			w.Criteria = q.NoulCriteria
		}
	case TypeScore:
		if len(q.Levels) == 0 || len(q.Levels) > 10 {
			return nil, fmt.Errorf("score question needs 1-10 levels, got %d", len(q.Levels))
		}
		w.Criteria = q.Levels
	default:
		return nil, fmt.Errorf("unsupported question type %q", q.Type)
	}
	return json.Marshal(w)
}

func (q *Question) UnmarshalJSON(data []byte) error {
	var w struct {
		Type         string          `json:"type"`
		Instructions string          `json:"instructions"`
		Criteria     json.RawMessage `json:"criteria"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*q = Question{Type: w.Type, Instructions: w.Instructions}
	if len(w.Criteria) == 0 {
		return nil
	}
	switch w.Type {
	case TypeChoice:
		return json.Unmarshal(w.Criteria, &q.Options)
	case TypeNoul:
		q.NoulCriteria = &NoulCriteria{}
		return json.Unmarshal(w.Criteria, q.NoulCriteria)
	case TypeScore:
		return json.Unmarshal(w.Criteria, &q.Levels)
	}
	return nil
}

type Request struct {
	Model     string              `json:"model"`
	State     string              `json:"state"`
	Questions map[string]Question `json:"questions"`
}

// Answer is one entry of a Jev response. Fields are populated per Type.
type Answer struct {
	Type          string             `json:"type"`
	Choice        string             `json:"choice,omitempty"`
	Noul          *float64           `json:"noul,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type Response struct {
	Model   string            `json:"model"`
	Answers map[string]Answer `json:"answers"`
	Usage   Usage             `json:"usage"`
}

// Exchange is one recorded request/response pair. The orchestrator appends
// these to the turn's event log; ReplayClient feeds them back.
type Exchange struct {
	Request   Request   `json:"request"`
	Response  *Response `json:"response,omitempty"`
	LatencyMS int       `json:"latencyMs"`
	Error     string    `json:"error,omitempty"`
}

// Client asks Jev a batch of questions.
type Client interface {
	Ask(ctx context.Context, req Request) (*Response, error)
}

// CostRecorder matches repository.CostEventRepo.Record.
type CostRecorder interface {
	Record(ctx context.Context, e *domain.ModelCostEvent) error
}

// APIError is a non-2xx response from Jev.
type APIError struct {
	Status    int
	ErrorType string
	Message   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jev: HTTP %d %s: %s", e.Status, e.ErrorType, e.Message)
}

// Retryable reports whether Jev documents the status as safe to retry.
func (e *APIError) Retryable() bool { return e.Status == 429 || e.Status == 529 || e.Status >= 500 }

type JevClient struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTP       *http.Client
	MaxRetries int
	// Budget bounds one Ask including retries, so an outage reaches the
	// fallback while the player is still waiting.
	Budget time.Duration
	Costs  CostRecorder
	Now    func() time.Time
	Sleep  func(context.Context, time.Duration) error
}

func NewJevClient(apiKey, model, baseURL string, costs CostRecorder) *JevClient {
	if model == "" {
		model = DefaultModel
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &JevClient{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		APIKey:     apiKey,
		Model:      model,
		HTTP:       &http.Client{Timeout: 3 * time.Second},
		MaxRetries: 3,
		Budget:     8 * time.Second,
		Costs:      costs,
		Now:        time.Now,
		Sleep:      sleepCtx,
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Ask sends the request, filling in Model if empty, retrying 429/529/5xx and
// transport errors with exponential backoff (honoring Retry-After) within
// Budget. A wait that would overrun the budget fails at once.
func (c *JevClient) Ask(ctx context.Context, req Request) (*Response, error) {
	if req.Model == "" {
		req.Model = c.Model
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("jev: encode request: %w", err)
	}

	start := c.Now()
	askCtx := ctx
	if c.Budget > 0 {
		var cancel context.CancelFunc
		askCtx, cancel = context.WithTimeout(ctx, c.Budget)
		defer cancel()
	}
	var resp *Response
	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		var retryAfter time.Duration
		resp, retryAfter, lastErr = c.do(askCtx, body)
		if lastErr == nil {
			break
		}
		var apiErr *APIError
		if errors.As(lastErr, &apiErr) && !apiErr.Retryable() {
			break
		}
		if askCtx.Err() != nil || attempt == c.MaxRetries {
			break
		}
		wait := max(time.Duration(250<<attempt)*time.Millisecond, retryAfter)
		if deadline, ok := askCtx.Deadline(); ok && time.Until(deadline) <= wait {
			break
		}
		if err := c.Sleep(askCtx, wait); err != nil {
			lastErr = err
			break
		}
	}
	c.recordCost(ctx, req.Model, resp, lastErr, c.Now().Sub(start))
	if lastErr != nil {
		return nil, lastErr
	}
	return resp, nil
}

func (c *JevClient) do(ctx context.Context, body []byte) (*Response, time.Duration, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/systemone", bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("jev: transport: %w", err)
	}
	defer httpResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(httpResp.Body, 4<<20))
	if err != nil {
		return nil, 0, fmt.Errorf("jev: read body: %w", err)
	}

	if httpResp.StatusCode/100 != 2 {
		apiErr := &APIError{Status: httpResp.StatusCode, Message: strings.TrimSpace(string(data))}
		var env struct {
			Detail struct {
				ErrorType string `json:"error_type"`
				Message   string `json:"message"`
			} `json:"detail"`
		}
		if json.Unmarshal(data, &env) == nil && env.Detail.Message != "" {
			apiErr.ErrorType = env.Detail.ErrorType
			apiErr.Message = env.Detail.Message
		}
		var retryAfter time.Duration
		if s, err := strconv.Atoi(httpResp.Header.Get("Retry-After")); err == nil {
			retryAfter = time.Duration(s) * time.Second
		}
		return nil, retryAfter, apiErr
	}

	var out Response
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, 0, fmt.Errorf("jev: decode response: %w", err)
	}
	return &out, 0, nil
}

func (c *JevClient) recordCost(ctx context.Context, model string, resp *Response, err error, latency time.Duration) {
	if c.Costs == nil {
		return
	}
	ev := &domain.ModelCostEvent{
		UseCase:   UseCase,
		Provider:  ProviderName,
		Model:     model,
		LatencyMS: int(latency.Milliseconds()),
		Success:   err == nil,
	}
	if resp != nil {
		ev.Model = resp.Model
		ev.InputTokens = resp.Usage.InputTokens
		ev.OutputTokens = resp.Usage.OutputTokens
		ev.CostUSD = EstimateCostUSD(resp.Model, resp.Usage.InputTokens, c.Now())
	}
	if err != nil {
		ev.ErrorType = err.Error()
		if len(ev.ErrorType) > 200 {
			ev.ErrorType = ev.ErrorType[:200]
		}
	}
	_ = c.Costs.Record(ctx, ev)
}

// introEnds is when jev-1.16.0's 50%-off introductory input rate ends.
var introEnds = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

// EstimateCostUSD prices a Jev call. Output tokens are free.
func EstimateCostUSD(model string, inputTokens int, at time.Time) float64 {
	perMTok := 0.042
	if model == "jev-1.16.0" && at.Before(introEnds) {
		perMTok = 0.021
	}
	return float64(inputTokens) / 1_000_000 * perMTok
}

// RecordingClient wraps a Client and keeps every exchange for the caller to
// persist. Not safe for concurrent use; create one per turn.
type RecordingClient struct {
	Inner     Client
	Now       func() time.Time
	Exchanges []Exchange
}

func NewRecordingClient(inner Client) *RecordingClient {
	return &RecordingClient{Inner: inner, Now: time.Now}
}

func (r *RecordingClient) Ask(ctx context.Context, req Request) (*Response, error) {
	start := r.Now()
	resp, err := r.Inner.Ask(ctx, req)
	ex := Exchange{Request: req, Response: resp, LatencyMS: int(r.Now().Sub(start).Milliseconds())}
	if err != nil {
		ex.Error = err.Error()
	}
	r.Exchanges = append(r.Exchanges, ex)
	return resp, err
}

// ReplayClient answers from recorded exchanges, in order, verifying that the
// questions asked match what was recorded.
type ReplayClient struct {
	Exchanges []Exchange
	next      int
}

func (r *ReplayClient) Ask(_ context.Context, req Request) (*Response, error) {
	if r.next >= len(r.Exchanges) {
		return nil, fmt.Errorf("replay: no recorded exchange #%d", r.next)
	}
	ex := r.Exchanges[r.next]
	r.next++
	for name := range req.Questions {
		if _, ok := ex.Request.Questions[name]; !ok {
			return nil, fmt.Errorf("replay: question %q was not in recorded exchange #%d", name, r.next-1)
		}
	}
	if ex.Error != "" {
		return nil, errors.New(ex.Error)
	}
	return ex.Response, nil
}
