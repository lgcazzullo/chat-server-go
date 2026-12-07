package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// client bounds every request so a hung handler fails the test instead of
// stalling the whole suite.
var client = &http.Client{Timeout: 10 * time.Second}

// Response is a captured HTTP response with assertion helpers.
type Response struct {
	t      *testing.T
	Status int
	Header http.Header
	Body   []byte
}

// Get issues a raw GET against the server. Feature tests should prefer the
// typed driver actions; raw access is for contract tests.
func (h *H) Get(path string) *Response {
	h.t.Helper()
	return h.GetWithAuthorization(path, "")
}

// GetWithAuthorization issues a raw GET with authorization as the verbatim
// Authorization header; empty sends none.
func (h *H) GetWithAuthorization(path, authorization string) *Response {
	h.t.Helper()
	return h.request(http.MethodGet, path, authorization, nil)
}

// Post issues a raw POST with body encoded as JSON.
func (h *H) Post(path string, body any) *Response {
	h.t.Helper()
	return h.PostJSONWithAuthorization(path, "", body)
}

// PostJSONWithAuthorization issues a raw POST with body encoded as JSON and
// authorization as the verbatim Authorization header; empty sends none.
func (h *H) PostJSONWithAuthorization(path, authorization string, body any) *Response {
	h.t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		h.t.Fatalf("POST %s: encode body: %v", path, err)
	}
	return h.postRaw(path, authorization, payload)
}

// PostForwardedFor issues a raw POST with body encoded as JSON, as if a
// proxy forwarded it for forwardedFor (the X-Forwarded-For header).
func (h *H) PostForwardedFor(path, forwardedFor string, body any) *Response {
	h.t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		h.t.Fatalf("POST %s: encode body: %v", path, err)
	}
	req, err := http.NewRequest(http.MethodPost, h.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		h.t.Fatalf("POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", forwardedFor)
	return h.do(req)
}

// PostRaw issues a POST with body sent verbatim as JSON, for contract tests
// that need malformed payloads.
func (h *H) PostRaw(path string, body []byte) *Response {
	h.t.Helper()
	return h.postRaw(path, "", body)
}

// PostWithAuthorization issues a raw POST with no body and authorization as
// the verbatim Authorization header; empty sends none.
func (h *H) PostWithAuthorization(path, authorization string) *Response {
	h.t.Helper()
	return h.request(http.MethodPost, path, authorization, nil)
}

// DeleteWithAuthorization issues a raw DELETE with no body and
// authorization as the verbatim Authorization header; empty sends none.
func (h *H) DeleteWithAuthorization(path, authorization string) *Response {
	h.t.Helper()
	return h.request(http.MethodDelete, path, authorization, nil)
}

func (h *H) postRaw(path, authorization string, body []byte) *Response {
	h.t.Helper()
	return h.request(http.MethodPost, path, authorization, body)
}

// request issues a request with authorization as the verbatim Authorization
// header (empty sends none) and body, if not nil, sent as JSON.
func (h *H) request(method, path, authorization string, body []byte) *Response {
	h.t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, h.baseURL+path, reader)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	return h.do(req)
}

func (h *H) do(req *http.Request) *Response {
	h.t.Helper()
	res, err := client.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		h.t.Fatalf("%s %s: read body: %v", req.Method, req.URL.Path, err)
	}
	return &Response{t: h.t, Status: res.StatusCode, Header: res.Header, Body: body}
}

func (r *Response) ExpectStatus(want int) {
	r.t.Helper()
	if r.Status != want {
		r.t.Fatalf("status = %d, want %d; body: %s", r.Status, want, r.Body)
	}
}

// ExpectErrorCode asserts the body is the standard error envelope with code.
// Tests match on code only; message is free text.
func (r *Response) ExpectErrorCode(code string) {
	r.t.Helper()
	var env struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body, &env); err != nil || env.Error == nil {
		r.t.Fatalf("body is not an error envelope: %s", r.Body)
	}
	if env.Error.Code != code {
		r.t.Fatalf("error.code = %q, want %q; body: %s", env.Error.Code, code, r.Body)
	}
}

// ExpectErrorDetail asserts the error envelope explains why field was rejected.
func (r *Response) ExpectErrorDetail(field string) {
	r.t.Helper()
	var env struct {
		Error struct {
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body, &env); err != nil {
		r.t.Fatalf("body is not an error envelope: %s", r.Body)
	}
	if env.Error.Details[field] == "" {
		r.t.Fatalf("error.details has no entry for %q; body: %s", field, r.Body)
	}
}

// ExpectJSONField asserts a top-level string field of a JSON object body.
func (r *Response) ExpectJSONField(key, want string) {
	r.t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(r.Body, &obj); err != nil {
		r.t.Fatalf("body is not a JSON object: %v; body: %s", err, r.Body)
	}
	if got, _ := obj[key].(string); got != want {
		r.t.Fatalf("%s = %q, want %q; body: %s", key, got, want, r.Body)
	}
}

// ExpectSameAs asserts r has exactly other's status and body, as the
// anti-enumeration rules require (ADR-0005).
func (r *Response) ExpectSameAs(other *Response) {
	r.t.Helper()
	if r.Status != other.Status || !bytes.Equal(r.Body, other.Body) {
		r.t.Fatalf("responses differ:\n  got  %d %s\n  want %d %s", r.Status, r.Body, other.Status, other.Body)
	}
}
