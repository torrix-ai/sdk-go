// Package torrix is the official Go SDK for Torrix LLM observability.
//
// Quick start:
//
//	torrix.Init("trxk_your_api_key")
//
//	latency, err := torrix.Measure(func() error {
//	    resp, err = openaiClient.CreateChatCompletion(ctx, req)
//	    return err
//	})
//
//	torrix.Ingest(torrix.IngestPayload{
//	    Model:        &resp.Model,
//	    LatencyMs:    ptr(latency.Milliseconds()),
//	    InputTokens:  &resp.Usage.PromptTokens,
//	    OutputTokens: &resp.Usage.CompletionTokens,
//	    Prompt:       &lastUserMessage,
//	    Response:     &resp.Choices[0].Message.Content,
//	})
package torrix

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const defaultBaseURL = "http://localhost:8088"
const maxContentLen = 800

// IngestPayload mirrors the /api/ingest request body. All fields are optional.
type IngestPayload struct {
	RunID         *string  `json:"run_id,omitempty"`
	Name          *string  `json:"name,omitempty"`
	ProjectID     *string  `json:"project_id,omitempty"`
	Provider      *string  `json:"provider,omitempty"`
	Model         *string  `json:"model,omitempty"`
	InputTokens   *int     `json:"input_tokens,omitempty"`
	OutputTokens  *int     `json:"output_tokens,omitempty"`
	ThinkingTokens *int    `json:"thinking_tokens,omitempty"`
	CostUSD       *float64 `json:"cost_usd,omitempty"`
	LatencyMs     *int64   `json:"latency_ms,omitempty"`
	Status        *int     `json:"status,omitempty"`
	FinishReason  *string  `json:"finish_reason,omitempty"`
	RequestBytes  *int     `json:"request_bytes,omitempty"`
	ResponseBytes *int     `json:"response_bytes,omitempty"`
	Prompt        *string  `json:"prompt,omitempty"`
	Response      *string  `json:"response,omitempty"`
	Error         *string  `json:"error,omitempty"`
	ErrorDetail   *string  `json:"error_detail,omitempty"`
	Thinking      *string  `json:"thinking,omitempty"`
	Summary       *string  `json:"summary,omitempty"`
	TraceID       *string  `json:"trace_id,omitempty"`
	SessionID     *string  `json:"session_id,omitempty"`
	AgentName     *string  `json:"agent_name,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Source        *string  `json:"source,omitempty"`
}

// Option configures the Torrix client.
type Option func(*torrixClient)

// WithBaseURL sets the Torrix server base URL (default: http://localhost:8088).
func WithBaseURL(url string) Option {
	return func(c *torrixClient) {
		c.baseURL = strings.TrimRight(url, "/")
	}
}

type torrixClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

var client *torrixClient

// Init initialises the global Torrix client. Call once at program startup.
func Init(apiKey string, opts ...Option) {
	c := &torrixClient{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	client = c
}

// Ingest sends a run payload to Torrix in a background goroutine.
// It never blocks and never panics — failures are silently discarded.
func Ingest(payload IngestPayload) {
	if client == nil {
		return
	}
	src := "sdk"
	if payload.Source == nil {
		payload.Source = &src
	}
	truncate(&payload.Prompt)
	truncate(&payload.Response)
	go client.send(payload)
}

// Measure times fn and returns the elapsed duration alongside fn's error.
// Use the returned duration to populate IngestPayload.LatencyMs.
func Measure(fn func() error) (time.Duration, error) {
	start := time.Now()
	err := fn()
	return time.Since(start), err
}

func (c *torrixClient) send(payload IngestPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/ingest", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

func truncate(s **string) {
	if s == nil || *s == nil {
		return
	}
	r := []rune(**s)
	if len(r) > maxContentLen {
		cut := string(r[:maxContentLen])
		*s = &cut
	}
}
